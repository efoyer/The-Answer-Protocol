package network

// pas besoin de dire que c'est pas moi qu'il l'a fait mais au moins c'est precis

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"tap/src/config"
	"tap/src/engine"
	"tap/src/group"
	"tap/src/protocol"
)

// Depuis la racine : go test -race ./... -count=1
// Les réponses sont retournées par handleCommand ; les événements sont écrits
// sur ces connexions en mémoire, sans serveur TCP ni programme externe.
type recordingConn struct {
	mu       sync.Mutex
	lines    []string
	writeErr error
}

func (c *recordingConn) Read([]byte) (int, error) { return 0, io.EOF }
func (c *recordingConn) Write(data []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.writeErr != nil {
		return 0, c.writeErr
	}
	c.lines = append(c.lines, string(data))
	return len(data), nil
}
func (c *recordingConn) Close() error                     { return nil }
func (c *recordingConn) LocalAddr() net.Addr              { return nil }
func (c *recordingConn) RemoteAddr() net.Addr             { return nil }
func (c *recordingConn) SetDeadline(time.Time) error      { return nil }
func (c *recordingConn) SetReadDeadline(time.Time) error  { return nil }
func (c *recordingConn) SetWriteDeadline(time.Time) error { return nil }
func (c *recordingConn) messages() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.lines)
}
func (c *recordingConn) reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lines = nil
}

type groupChatFixture struct {
	engine   *engine.Engine
	manager  *group.Manager
	registry *NameRegistry
	players  map[string]*Session
	conns    map[string]*recordingConn
}

func newTestEngine(t *testing.T) *engine.Engine {
	t.Helper()
	cfg, err := config.LoadConfig("../../config.yaml")
	if err != nil {
		t.Fatalf("LoadConfig Error: %v", err)
	}
	cfg, err = config.ParseConfig(cfg)
	if err != nil {
		t.Fatalf("ParseConfig Error: %v", err)
	}
	return engine.NewEngine(cfg)
}

func newGroupChatFixture(t *testing.T, engine *engine.Engine, names ...string) *groupChatFixture {
	t.Helper()
	f := &groupChatFixture{
		engine:   engine,
		manager:  group.NewManager(engine, 1),
		registry: &NameRegistry{names: make(map[string]*Session)},
		players:  make(map[string]*Session),
		conns:    make(map[string]*recordingConn),
	}
	for i, name := range names {
		conn := &recordingConn{}
		session := &Session{id: uint64(i + 10), name: name, conn: conn}
		if err := f.registry.Replace("", name, session); err != nil {
			t.Fatal(err)
		}
		f.players[name], f.conns[name] = session, conn
	}
	return f
}

func (f *groupChatFixture) command(t *testing.T, name, line string) string {
	t.Helper()
	session, found := f.players[name]
	if !found {
		t.Fatalf("Unknown test player %q", name)
	}
	command, args := parseCommand(line)
	response, closeConnection := handleCommand(f.engine, session, f.registry, command, args, f.manager)
	if closeConnection {
		t.Fatalf("Command %q unexpectedly closes the connection", line)
	}
	return response
}

func (f *groupChatFixture) expect(t *testing.T, name, line, want string) {
	t.Helper()
	if got := f.command(t, name, line); got != want {
		t.Fatalf("%s sent %q: got %q, want %q", name, line, got, want)
	}
}

func (f *groupChatFixture) expectMessages(t *testing.T, name string, want ...string) {
	t.Helper()
	if got := f.conns[name].messages(); !slices.Equal(got, want) {
		t.Fatalf("Messages for %s: got %q, want %q", name, got, want)
	}
}

func (f *groupChatFixture) resetMessages() {
	for _, conn := range f.conns {
		conn.reset()
	}
}

func (f *groupChatFixture) create(t *testing.T, leader string) string {
	t.Helper()
	response := f.command(t, leader, "GROUP CREATE")
	idText, found := strings.CutPrefix(response, "OK group=")
	if !found {
		t.Fatalf("Cannot create group for %s: %q", leader, response)
	}
	if id, err := strconv.ParseUint(idText, 10, 64); err != nil || id == 0 {
		t.Fatalf("Invalid group ID in %q", response)
	}
	return response
}

func (f *groupChatFixture) addMember(t *testing.T, leader, member string) {
	t.Helper()
	f.expect(t, leader, "GROUP INVITE "+member, "OK invited=["+member+"] failed=[]")
	if response := f.command(t, member, "GROUP JOIN "+leader); !strings.HasPrefix(response, "OK group=") {
		t.Fatalf("Cannot join group: %q", response)
	}
}

func expectMemberIDs(t *testing.T, manager *group.Manager, playerID uint64, want ...uint64) {
	t.Helper()
	got, err := manager.MemberIDs(playerID)
	if err != nil {
		t.Fatal(err)
	}
	// L'ordre de parcours d'une map ne doit pas influencer le résultat du test.
	slices.Sort(got)
	want = slices.Clone(want)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("Member IDs: got %v, want %v", got, want)
	}
}

func TestParseGroupArgs(t *testing.T) {
	cases := []struct {
		input, command, args string
		wantErr              error
	}{
		{"CREATE", "CREATE", "", nil},
		{"create   ", "CREATE", "", nil},
		{"LEAVE", "LEAVE", "", nil},
		{"SHOW", "SHOW", "", nil},
		{"INVITE Alice", "INVITE", "Alice", nil},
		{"invite Alice Bob", "INVITE", "Alice Bob", nil},
		{"JOIN   Élodie  ", "JOIN", "Élodie", nil},
		{"", "", "", protocol.ErrInvalidCommand},
		{"UNKNOWN", "", "", protocol.ErrInvalidCommand},
		{"CREATE extra", "", "", protocol.ErrInvalidArguments},
		{"LEAVE extra", "", "", protocol.ErrInvalidArguments},
		{"SHOW extra", "", "", protocol.ErrInvalidArguments},
		{"INVITE", "", "", protocol.ErrInvalidArguments},
		{"INVITE   ", "", "", protocol.ErrInvalidArguments},
		{"JOIN", "", "", protocol.ErrInvalidArguments},
		{"JOIN Alice Bob", "", "", protocol.ErrTooArguments},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			command, args, err := parseGroupArgs(tc.input)
			if err != tc.wantErr {
				t.Fatalf("Error: got %v, want %v", err, tc.wantErr)
			}
			if err == nil && (command != tc.command || args != tc.args) {
				t.Fatalf("Got (%q, %q), want (%q, %q)", command, args, tc.command, tc.args)
			}
		})
	}
}

func TestParseChatArgs(t *testing.T) {
	cases := []struct {
		input, scope, message string
		wantErr               error
	}{
		{"GLOBAL Hello everyone", "GLOBAL", "Hello everyone", nil},
		{"group Bonjour à tous 👋", "GROUP", "Bonjour à tous 👋", nil},
		{"ROOM Hello", "ROOM", "Hello", nil},
		{"GLOBAL   Alice and Bob  ", "GLOBAL", "  Alice and Bob  ", nil},
		{"", "", "", protocol.ErrEmptyValue},
		{"GLOBAL", "", "", protocol.ErrMessageMissing},
		{"GLOBAL   ", "", "", protocol.ErrMessageMissing},
		{"OTHER Hello", "", "", protocol.ErrInvalidScope},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			scope, message, err := parseChatArgs(tc.input)
			if err != tc.wantErr {
				t.Fatalf("Error: got %v, want %v", err, tc.wantErr)
			}
			if err == nil && (scope != tc.scope || message != tc.message) {
				t.Fatalf("Got (%q, %q), want (%q, %q)", scope, message, tc.scope, tc.message)
			}
		})
	}
}

func TestGroupCreate(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob")
	f.expect(t, "Alice", "GROUP CREATE", "OK group=1")
	f.expect(t, "Alice", "GROUP CREATE", protocol.ErrAlreadyInGroup.Error())
	f.expect(t, "Bob", "GROUP CREATE", "OK group=2")
	expectMemberIDs(t, f.manager, f.players["Alice"].id, f.players["Alice"].id)
	expectMemberIDs(t, f.manager, f.players["Bob"].id, f.players["Bob"].id)
}

func TestGroupInviteAndJoin(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob", "Charlie")
	f.create(t, "Alice")
	f.expect(t, "Alice", "GROUP INVITE Bob", "OK invited=[Bob] failed=[]")
	f.expectMessages(t, "Bob", "EVT GROUP INVITE Alice\n")
	f.expectMessages(t, "Alice")
	f.expectMessages(t, "Charlie")
	f.resetMessages()
	f.expect(t, "Bob", "GROUP JOIN Alice", "OK group=1")
	f.expectMessages(t, "Alice", "EVT GROUP JOIN Bob\n")
	f.expectMessages(t, "Bob", "EVT GROUP JOIN Bob\n")
	f.expectMessages(t, "Charlie")
	expectMemberIDs(t, f.manager, f.players["Bob"].id, f.players["Alice"].id, f.players["Bob"].id)
	f.expect(t, "Bob", "GROUP JOIN Alice", protocol.ErrAlreadyInGroup.Error())
}

func TestGroupJoinRefusals(t *testing.T) {
	e := newTestEngine(t)
	for _, tc := range []struct {
		name, leader string
		createGroup  bool
		want         string
	}{
		{"missing_player", "Unknown", false, protocol.ErrGroupNotFound.Error()},
		{"leader_without_group", "Alice", false, protocol.ErrGroupNotFound.Error()},
		{"not_invited", "Alice", true, protocol.ErrNotInvited.Error()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newGroupChatFixture(t, e, "Alice", "Bob")
			if tc.createGroup {
				f.create(t, "Alice")
			}
			f.expect(t, "Bob", "GROUP JOIN "+tc.leader, tc.want)
			if _, err := f.manager.MemberIDs(f.players["Bob"].id); err != protocol.ErrNotInGroup {
				t.Fatalf("Rejected player joined a group: %v", err)
			}
			f.expectMessages(t, "Alice")
		})
	}
}

func TestGroupMultipleInvitations(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob", "Charlie")
	f.create(t, "Alice")
	f.expect(t, "Alice", "GROUP invite Bob Unknown Charlie", "OK invited=[Bob Charlie] failed=[Unknown]")
	f.expectMessages(t, "Bob", "EVT GROUP INVITE Alice\n")
	f.expectMessages(t, "Charlie", "EVT GROUP INVITE Alice\n")
	// Un seul bilan retourné, pas de réponses intermédiaires envoyées au chef.
	f.expectMessages(t, "Alice")
	f.expect(t, "Charlie", "GROUP INVITE Unknown", "OK invited=[] failed=[Unknown]")
}

func TestGroupInviteRefusals(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob", "Charlie")
	f.expect(t, "Alice", "GROUP INVITE Bob", "OK invited=[] failed=[Bob]")
	f.create(t, "Alice")
	f.expect(t, "Alice", "GROUP INVITE Alice", "OK invited=[] failed=[Alice]")
	f.addMember(t, "Alice", "Bob")
	f.resetMessages()
	f.expect(t, "Alice", "GROUP INVITE Bob", "OK invited=[] failed=[Bob]")
	f.expect(t, "Bob", "GROUP INVITE Charlie", "OK invited=[] failed=[Charlie]")
	f.expectMessages(t, "Bob")
	f.expectMessages(t, "Charlie")
}

func TestGroupFailedInviteDelivery(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob", "Charlie")
	f.create(t, "Alice")
	f.conns["Bob"].writeErr = io.ErrClosedPipe
	f.expect(t, "Alice", "GROUP INVITE Bob Charlie", "OK invited=[Charlie] failed=[Bob]")
	f.expectMessages(t, "Charlie", "EVT GROUP INVITE Alice\n")
	// Bob ne doit pas pouvoir accepter une invitation dont la notification a échoué.
	f.expect(t, "Bob", "GROUP JOIN Alice", protocol.ErrNotInvited.Error())
	// Le nettoyage de Bob ne doit pas supprimer l'invitation envoyée à Charlie.
	f.expect(t, "Charlie", "GROUP JOIN Alice", "OK group=1")
}

func TestGroupCancelCurrentInvitation(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob")
	f.create(t, "Alice")
	id := f.players["Bob"].id
	invitation, err := f.manager.InviteGroup(f.players["Alice"].id, id)
	if err != nil {
		t.Fatal(err)
	}
	f.manager.CancelInvitation(id, invitation)
	// Une deuxième annulation doit rester sans effet et ne pas provoquer de panic.
	f.manager.CancelInvitation(id, invitation)
	f.expect(t, "Bob", "GROUP JOIN Alice", protocol.ErrNotInvited.Error())
}

func TestGroupCancelOldInvitationPreservesReplacement(t *testing.T) {
	e := newTestEngine(t)
	for _, leader := range []string{"Alice", "Charlie"} {
		t.Run("replacement_from_"+leader, func(t *testing.T) {
			f := newGroupChatFixture(t, e, "Alice", "Bob", "Charlie")
			f.create(t, "Alice")
			f.create(t, "Charlie")
			id := f.players["Bob"].id
			oldInvitation, err := f.manager.InviteGroup(f.players["Alice"].id, id)
			if err != nil {
				t.Fatal(err)
			}
			newInvitation, err := f.manager.InviteGroup(f.players[leader].id, id)
			if err != nil {
				t.Fatal(err)
			}
			if oldInvitation == nil || newInvitation == nil || oldInvitation == newInvitation {
				t.Fatal("Successive invitations must have distinct non-nil references")
			}
			// Simule l'échec tardif de l'ancien envoi, après son remplacement.
			// Le cas Alice vérifie notamment deux invitations vers le même groupe.
			f.manager.CancelInvitation(id, oldInvitation)
			want := "OK group=1"
			if leader == "Charlie" {
				want = "OK group=2"
			}
			f.expect(t, "Bob", "GROUP JOIN "+leader, want)
		})
	}
}

func TestGroupCancelInvitationForWrongRecipient(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob", "Charlie")
	f.create(t, "Alice")
	invitation, err := f.manager.InviteGroup(f.players["Alice"].id, f.players["Bob"].id)
	if err != nil {
		t.Fatal(err)
	}
	f.manager.CancelInvitation(f.players["Charlie"].id, invitation)
	f.manager.CancelInvitation(f.players["Bob"].id, nil)
	f.expect(t, "Bob", "GROUP JOIN Alice", "OK group=1")
}

func TestGroupMultiplePendingInvitationsFromDifferentLeaders(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob", "Charlie")
	f.create(t, "Alice")
	f.create(t, "Charlie")
	f.expect(t, "Alice", "GROUP INVITE Bob", "OK invited=[Bob] failed=[]")
	f.expect(t, "Charlie", "GROUP INVITE Bob", "OK invited=[Bob] failed=[]")
	// Les deux invitations restent actives jusqu'à ce que Bob rejoigne un groupe.
	f.expect(t, "Bob", "GROUP JOIN Alice", "OK group=1")
	f.expect(t, "Bob", "GROUP JOIN Charlie", protocol.ErrAlreadyInGroup.Error())
	f.expect(t, "Bob", "GROUP LEAVE", "OK")
	// Rejoindre Alice a consommé toutes les invitations en attente de Bob.
	f.expect(t, "Bob", "GROUP JOIN Charlie", protocol.ErrNotInvited.Error())
}

func TestGroupInvitationSurvivesRename(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob")
	f.create(t, "Alice")
	f.expect(t, "Alice", "GROUP INVITE Bob", "OK invited=[Bob] failed=[]")
	f.expect(t, "Alice", "CONNECT Élodie", "OK connected")
	f.expect(t, "Bob", "CONNECT Robert", "OK connected")
	// Les clés du fixture restent Alice et Bob ; les vrais noms ont changé.
	f.expect(t, "Bob", "GROUP JOIN Élodie", "OK group=1")
	shown := f.command(t, "Alice", "GROUP SHOW")
	if !strings.Contains(shown, `leader="Élodie"`) || !strings.Contains(shown, `"Robert"`) {
		t.Fatalf("Renamed players missing from SHOW: %q", shown)
	}
}

func TestGroupShow(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob", "Charlie")
	f.expect(t, "Alice", "GROUP SHOW", protocol.ErrNotInGroup.Error())
	f.create(t, "Alice")
	f.addMember(t, "Alice", "Bob")
	f.create(t, "Charlie")
	shown := f.command(t, "Bob", "GROUP SHOW")
	for _, part := range []string{"OK group=1", `leader="Alice"`, "count=2", `"Alice"`, `"Bob"`} {
		if !strings.Contains(shown, part) {
			t.Fatalf("SHOW is missing %q: %q", part, shown)
		}
	}
	if strings.ContainsAny(shown, "\n\r") || strings.Contains(shown, "Charlie") {
		t.Fatalf("SHOW contains an extra line or an unrelated member: %q", shown)
	}
	f.expect(t, "Alice", "GROUP SHOW extra", protocol.ErrInvalidArguments.Error())
}

func TestGroupLeave(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob", "Charlie")
	f.create(t, "Alice")
	f.addMember(t, "Alice", "Bob")
	f.resetMessages()
	f.expect(t, "Bob", "GROUP LEAVE extra", protocol.ErrInvalidArguments.Error())
	f.expect(t, "Bob", "GROUP LEAVE", "OK")
	f.expectMessages(t, "Alice", "EVT GROUP LEAVE Bob\n")
	f.expectMessages(t, "Bob")
	f.expectMessages(t, "Charlie")
	expectMemberIDs(t, f.manager, f.players["Alice"].id, f.players["Alice"].id)
	f.expect(t, "Bob", "GROUP LEAVE", protocol.ErrNotInGroup.Error())
	// L'invitation consommée ne permet pas de revenir sans nouvelle invitation.
	f.expect(t, "Bob", "GROUP JOIN Alice", protocol.ErrNotInvited.Error())
}

func TestGroupLeaderLeaves(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob", "Charlie")
	f.create(t, "Alice")
	f.addMember(t, "Alice", "Bob")
	f.resetMessages()
	f.expect(t, "Alice", "GROUP LEAVE", "OK")
	f.expectMessages(t, "Bob", "EVT GROUP LEAVE Alice\n")
	if shown := f.command(t, "Bob", "GROUP SHOW"); !strings.Contains(shown, `leader="Bob"`) {
		t.Fatalf("Leadership not transferred: %q", shown)
	}
	f.expect(t, "Bob", "GROUP INVITE Charlie", "OK invited=[Charlie] failed=[]")
	f.expect(t, "Charlie", "GROUP JOIN Bob", "OK group=1")
}

func TestGroupLastMemberLeaves(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob", "Charlie", "David")
	f.create(t, "Alice")
	f.create(t, "Bob")
	f.expect(t, "Alice", "GROUP INVITE Charlie", "OK invited=[Charlie] failed=[]")
	f.expect(t, "Bob", "GROUP INVITE David", "OK invited=[David] failed=[]")
	// Inspection séquentielle des invitations, sans accès concurrent au manager.
	oldGroup := f.manager.GetGroup(f.players["Alice"].id)
	otherGroup := f.manager.GetGroup(f.players["Bob"].id)
	f.resetMessages()
	f.expect(t, "Alice", "GROUP LEAVE", "OK")
	f.expectMessages(t, "Bob")
	f.expectMessages(t, "Charlie")
	if err := f.manager.HasInvited(f.players["Charlie"].id, oldGroup); err != protocol.ErrNotInvited {
		t.Fatalf("Invitation to deleted group remains: %v", err)
	}
	if err := f.manager.HasInvited(f.players["David"].id, otherGroup); err != nil {
		t.Fatalf("Invitation to another group was removed: %v", err)
	}
	f.expect(t, "Charlie", "GROUP JOIN Alice", protocol.ErrGroupNotFound.Error())
	f.expect(t, "Alice", "GROUP CREATE", "OK group=3")
}

func TestGroupMemberIDsAreACopy(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob")
	f.create(t, "Alice")
	f.addMember(t, "Alice", "Bob")
	ids, err := f.manager.MemberIDs(f.players["Alice"].id)
	if err != nil {
		t.Fatal(err)
	}
	ids[0] = 999
	expectMemberIDs(t, f.manager, f.players["Bob"].id, f.players["Alice"].id, f.players["Bob"].id)
}

func TestChatGlobal(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob", "Charlie")
	f.expect(t, "Alice", "CHAT global Bonjour à tous 👋", "OK")
	for _, name := range []string{"Alice", "Bob", "Charlie"} {
		f.expectMessages(t, name, "EVT GLOBAL CHAT Alice Bonjour à tous 👋\n")
	}
}

func TestChatGroup(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob", "Charlie")
	f.create(t, "Alice")
	f.addMember(t, "Alice", "Bob")
	f.resetMessages()
	f.expect(t, "Alice", "CHAT GROUP Bonjour Bob", "OK")
	f.expectMessages(t, "Alice", "EVT GROUP CHAT Alice Bonjour Bob\n")
	f.expectMessages(t, "Bob", "EVT GROUP CHAT Alice Bonjour Bob\n")
	f.expectMessages(t, "Charlie")
	f.resetMessages()
	f.expect(t, "Charlie", "CHAT GROUP Hello", protocol.ErrNotInGroup.Error())
	f.expectMessages(t, "Alice")
	f.expectMessages(t, "Bob")
}

func TestChatRefusals(t *testing.T) {
	e := newTestEngine(t)
	for _, tc := range []struct{ input, want string }{
		{"CHAT", protocol.ErrEmptyValue.Error()},
		{"CHAT GLOBAL", protocol.ErrMessageMissing.Error()},
		{"CHAT OTHER Hello", protocol.ErrInvalidScope.Error()},
		{"CHAT ROOM Hello", protocol.ErrNotImplemented.Error()},
	} {
		t.Run(tc.input, func(t *testing.T) {
			f := newGroupChatFixture(t, e, "Alice", "Bob")
			f.expect(t, "Alice", tc.input, tc.want)
			f.expectMessages(t, "Alice")
			f.expectMessages(t, "Bob")
		})
	}
}

func TestGroupAndChatRequireConnect(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice")
	guestConn := &recordingConn{}
	guest := &Session{id: 99, conn: guestConn}
	for _, input := range []string{"GROUP CREATE", "GROUP INVITE Alice", "GROUP JOIN Alice", "GROUP LEAVE", "GROUP SHOW", "CHAT GLOBAL Hello", "CHAT GROUP Hello"} {
		command, args := parseCommand(input)
		response, _ := handleCommand(f.engine, guest, f.registry, command, args, f.manager)
		if response != protocol.ErrNotAuthenticated.Error() {
			t.Fatalf("Unauthenticated %q: got %q", input, response)
		}
	}
	f.expect(t, "Alice", "CHAT GLOBAL Hello", "OK")
	if len(guestConn.messages()) != 0 {
		t.Fatal("Unauthenticated connection received a global event")
	}
}

func TestGroupBroadcastSkipsMissingAndFailedRecipients(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob", "Charlie")
	f.conns["Bob"].writeErr = io.ErrClosedPipe
	message := "EVT GROUP LEAVE David"
	_, err := sendGroup(message, []uint64{999, f.players["Bob"].id, f.players["Alice"].id, f.players["Charlie"].id}, f.registry)
	if err != nil {
		t.Fatal(err)
	}
	f.expectMessages(t, "Alice", message+"\n")
	f.expectMessages(t, "Charlie", message+"\n")
}

func TestChatContinuesAfterWriteFailure(t *testing.T) {
	e := newTestEngine(t)
	for _, scope := range []string{"GLOBAL", "GROUP"} {
		t.Run(scope, func(t *testing.T) {
			f := newGroupChatFixture(t, e, "Alice", "Bob", "Charlie")
			if scope == "GROUP" {
				f.create(t, "Alice")
				f.addMember(t, "Alice", "Bob")
				f.addMember(t, "Alice", "Charlie")
			}
			f.resetMessages()
			f.conns["Bob"].writeErr = io.ErrClosedPipe
			f.expect(t, "Alice", "CHAT "+scope+" Hello", "OK")
			f.expectMessages(t, "Alice", "EVT "+scope+" CHAT Alice Hello\n")
			f.expectMessages(t, "Charlie", "EVT "+scope+" CHAT Alice Hello\n")
		})
	}
}

// Connexion complète en mémoire : vérifie aussi le defer de handleConnection.
func startGroupChatClient(t *testing.T, f *groupChatFixture, id uint64) (net.Conn, *bufio.Reader, <-chan struct{}) {
	t.Helper()
	server, client := net.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		handleConnection(f.engine, server, f.registry, id, f.manager)
	}()
	t.Cleanup(func() {
		client.Close()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Error("Connection cleanup timed out")
		}
	})
	client.SetDeadline(time.Now().Add(3 * time.Second))
	reader := bufio.NewReader(client)
	if greeting, err := reader.ReadString('\n'); err != nil || greeting != "OK hello proto=1\n" {
		t.Fatalf("Greeting: got %q, error %v", greeting, err)
	}
	return client, reader, done
}

func pipeCommand(t *testing.T, client net.Conn, reader *bufio.Reader, command, want string) {
	t.Helper()
	client.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := fmt.Fprintln(client, command); err != nil {
		t.Fatal(err)
	}
	if response, err := reader.ReadString('\n'); err != nil || response != want+"\n" {
		t.Fatalf("%q: got %q, error %v, want %q", command, response, err, want)
	}
}

func waitGroupChatDisconnect(t *testing.T, done <-chan struct{}) {
	t.Helper()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Disconnect timed out")
	}
}

func TestGroupDisconnectWithoutMembership(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e)
	client, _, done := startGroupChatClient(t, f, 50)
	client.Close()
	waitGroupChatDisconnect(t, done)
	if _, err := f.manager.MemberIDs(50); err != protocol.ErrNotInGroup {
		t.Fatalf("Unexpected group after disconnect: %v", err)
	}
}

func TestGroupDisconnectNotifiesMembers(t *testing.T) {
	e := newTestEngine(t)
	for _, quit := range []bool{false, true} {
		t.Run(fmt.Sprintf("QUIT=%t", quit), func(t *testing.T) {
			f := newGroupChatFixture(t, e, "Bob")
			// Alice utilisera l'identifiant 50 sur la vraie boucle de connexion.
			f.manager.CreateGroup(50)
			if _, err := f.manager.InviteGroup(50, f.players["Bob"].id); err != nil {
				t.Fatal(err)
			}
			if _, err := f.manager.AddPlayer(f.players["Bob"].id, 50); err != nil {
				t.Fatal(err)
			}
			client, reader, done := startGroupChatClient(t, f, 50)
			pipeCommand(t, client, reader, "CONNECT Alice", "OK connected")
			if quit {
				pipeCommand(t, client, reader, "QUIT", "OK bye")
			} else {
				client.Close()
			}
			waitGroupChatDisconnect(t, done)
			f.expectMessages(t, "Bob", "EVT GROUP LEAVE Alice\n")
			if _, found := f.registry.Find("Alice"); found {
				t.Fatal("Disconnected player's name remains reserved")
			}
			if shown := f.command(t, "Bob", "GROUP SHOW"); !strings.Contains(shown, `leader="Bob"`) {
				t.Fatalf("Disconnected leader was not replaced: %q", shown)
			}
		})
	}
}

func TestGroupDisconnectCancelsInvitation(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice")
	f.create(t, "Alice")
	if _, err := f.manager.InviteGroup(f.players["Alice"].id, 50); err != nil {
		t.Fatal(err)
	}
	client, reader, done := startGroupChatClient(t, f, 50)
	pipeCommand(t, client, reader, "CONNECT Bob", "OK connected")
	client.Close()
	waitGroupChatDisconnect(t, done)
	if _, err := f.manager.AddPlayer(50, f.players["Alice"].id); err != protocol.ErrNotInvited {
		t.Fatalf("Disconnected invitee kept its invitation: %v", err)
	}
}

func TestGroupLeaveThenDisconnectDoesNotNotifyTwice(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Bob")
	f.manager.CreateGroup(f.players["Bob"].id)
	if _, err := f.manager.InviteGroup(f.players["Bob"].id, 50); err != nil {
		t.Fatal(err)
	}
	f.manager.AddPlayer(50, f.players["Bob"].id)
	client, reader, done := startGroupChatClient(t, f, 50)
	pipeCommand(t, client, reader, "CONNECT Alice", "OK connected")
	pipeCommand(t, client, reader, "GROUP LEAVE", "OK")
	client.Close()
	waitGroupChatDisconnect(t, done)
	f.expectMessages(t, "Bob", "EVT GROUP LEAVE Alice\n")
}

func TestChatGroupDuringJoinAndLeave(t *testing.T) {
	e := newTestEngine(t)
	f := newGroupChatFixture(t, e, "Alice", "Bob")
	f.create(t, "Alice")
	a, b := f.players["Alice"], f.players["Bob"]
	start := make(chan struct{})
	errors := make(chan error, 1)
	go func() {
		<-start
		for i := 0; i < 50; i++ {
			if _, err := f.manager.InviteGroup(a.id, b.id); err != nil {
				errors <- err
				return
			}
			if _, err := f.manager.AddPlayer(b.id, a.id); err != nil {
				errors <- err
				return
			}
			if _, err := f.manager.RemovePlayer(b.id); err != nil {
				errors <- err
				return
			}
		}
		errors <- nil
	}()
	close(start)
	for i := 0; i < 50; i++ {
		if _, err := sendGroupChat("hello", a, f.registry, f.manager); err != nil {
			t.Error(err)
		}
	}
	if err := <-errors; err != nil {
		t.Fatal(err)
	}
	expectMemberIDs(t, f.manager, a.id, a.id)
}
