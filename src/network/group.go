package network

import (
	"fmt"
	"log"
	"slices"
	"strings"
	"tap/src/group"
	"tap/src/protocol"
	"encoding/json"
)

var lstCommand = []string{"CREATE", "INVITE", "JOIN", "LEAVE", "SHOW", "CANDIDATES", "INVITATIONS"}

func parseGroupArgs(argsText string) (string, string, error){
	subCommand, args, _ := strings.Cut(argsText, " ")
	argsFields := strings.Fields(args)
	subCommand = strings.ToUpper(subCommand)
	if len(argsFields) > 1 && subCommand != "INVITE"{
		return "", "", protocol.ErrTooArguments
	}
	if !slices.Contains(lstCommand, subCommand){
		return "", "", protocol.ErrInvalidCommand
	}
	if (subCommand == "CREATE" || subCommand == "LEAVE" || subCommand == "SHOW" || subCommand == "CANDIDATES" || subCommand == "INVITATIONS") && strings.TrimSpace(args) != ""{
		return "", "", protocol.ErrInvalidArguments
	}
	if (subCommand == "INVITE" || subCommand == "JOIN") && strings.TrimSpace(args) == "" {
		return "", "", protocol.ErrInvalidArguments
	}
	return subCommand, strings.TrimSpace(args), nil
}

func handleGroup(argsText string, manager *group.Manager, session *Session, registry *NameRegistry) string {
	subCommand, args, err := parseGroupArgs(argsText)
	if err != nil {return err.Error()}
	fmt.Printf("GROUP command :\n   sub-command : %s \n   args : %s\n", subCommand, args)
	switch subCommand{
	case "CREATE":
		val, err := manager.CreateGroup(session.id)
		if err != nil {return err.Error()}
		return val
	case "INVITE":
		val, err := inviteGroup(args, manager, session, registry)
		if err != nil {return err.Error()}
		return val
	case "JOIN":
		val, err := joinGroup(args, manager, registry, session)
		if err != nil {return err.Error()}
		return val
	case "SHOW":
		val, err := showGroup(manager, registry, session)
		if err != nil {return err.Error()}
		return val
	case "LEAVE":
		val, err := leaveGroup(manager, registry, session)
		if err != nil {return err.Error()}
		return val
	case "CANDIDATES":
		val, err := showCandidate(manager, registry, session)
		if err != nil {return err.Error()}
		return val
	case "INVITATIONS":
		val, err := showInvitations(manager, registry, session)
		if err != nil {return err.Error()}
		return val
	default:
		return protocol.ErrUnknownCommand.Error()
	}
}

func inviteGroup(args string, manager *group.Manager, leaderSession *Session, registry *NameRegistry) (string, error){
	names := strings.Fields(args)
	var invited []string
	var failed []string
	failedProcess := func(name string, err error){
		log.Printf("%v with %s", err, name)
		failed = append(failed, name)
	}
	for _, name := range names{
		destSession , exists := registry.Find(name)
		if !exists {
			err := protocol.ErrPlayerNotFound
			failedProcess(name, err)
			continue
		}
		invitation, err := manager.InviteGroup(leaderSession.id, destSession.id)
		if err != nil {
			failedProcess(name, err)
			continue
		}
		err = destSession.Send(fmt.Sprintf("EVT GROUP INVITE %s", leaderSession.name))
		if err != nil {
			manager.CancelInvitation(destSession.id, invitation)
			failedProcess(name, err)
			continue
		}
		invited = append(invited, name)
	}
	str := fmt.Sprintf("OK invited=%v failed=%v", invited, failed)
	return str, nil
}

func joinGroup(leaderName string, manager *group.Manager, registry *NameRegistry, session *Session) (string, error){
	//recupere la session du leader du groupe via le nom
	leadSession, exists := registry.Find(leaderName)
	if !exists{
		return "", protocol.ErrGroupNotFound
	}

	groupId, err := manager.AddPlayer(session.id, leadSession.id)
	if err != nil {return "", err}
	membersIDs, err := manager.MemberIDs(session.id)
	if err != nil {return "", err}
	_, err = sendGroup(fmt.Sprintf("EVT GROUP JOIN %s", session.name), membersIDs, registry)
	return fmt.Sprintf("OK group=%d", groupId), err
}

func leaveGroup(manager *group.Manager, registry *NameRegistry, session *Session) (string, error){
	receiverIDs, err := manager.RemovePlayer(session.id)
	if err != nil {return "", err}
	str := fmt.Sprintf("EVT GROUP LEAVE %s", session.name)
	sendGroup(str, receiverIDs, registry)
	return "OK", err
}

func showGroup(manager *group.Manager, registry *NameRegistry, session *Session) (string, error){
	// Copier les noms sous le verrou, sans lire les noms mutables des sessions.
	registry.mu.Lock()
	names := make(map[uint64]string, len(registry.names))
	for name, member := range registry.names {
		names[member.id] = name
	}
	registry.mu.Unlock()

	return manager.ShowGroup(session.id, names)
}

func showCandidate(manager *group.Manager, registry *NameRegistry, session *Session) (string, error){
	registry.mu.Lock()
	names := make(map[uint64]string, len(registry.names))
	for name, member := range registry.names {
		names[member.id] = name
	}
	registry.mu.Unlock()
	str, err := manager.ShowCandidate(session.id, names)
	return str, err
}

func showInvitations(manager *group.Manager, registry *NameRegistry, session *Session) (string, error){
	registry.mu.Lock()
	names := make(map[uint64]string, len(registry.names))
	for name, member := range registry.names {
		names[member.id] = name
	}
	registry.mu.Unlock()
	leaderIDs := manager.ShowInvitation(session.id, names)
	leaderName := []string{}
	for _, id := range leaderIDs{
		s, exist := registry.FindWithID(id)
		if !exist {continue}
		leaderName = append(leaderName, s.name)
	}
	leaderNameJson, err := json.Marshal(leaderName)
	if err != nil {return "", protocol.ErrInternalError}

	return fmt.Sprintf("OK players=%s", string(leaderNameJson)), nil
}
