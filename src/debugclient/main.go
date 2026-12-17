// Client Fyne autonome pour tester les commandes TAP.
package main

import (
	"fmt"
	"net"
	"strings"
	"tap/src/engine"
	"time"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

const commandTimeout = 5 * time.Second

// L'état du client et les widgets sont manipulés sur la goroutine de Fyne.
type debugClient struct {
	conn     net.Conn
	player   string
	pending  string
	followUp string
	closed   bool

	address   *widget.Entry
	name      *widget.Entry
	status    *widget.Label
	problem   *widget.Label
	connect   *widget.Button
	logout    *widget.Button
	quit      *widget.Button
	terminal  *textLog
	chat      *chatView
	roomName  *widget.Label
	roomItems *itemPanel
	inventory *itemPanel
}

func main() {
	application := app.New()
	window := application.NewWindow("TAP — Debug")
	window.SetMaster()
	window.Resize(fyne.NewSize(1040, 720))

	client := newDebugClient()
	window.SetContent(client.content())
	window.SetOnClosed(func() {
		client.closed = true
		if client.conn != nil {
			client.conn.Close()
		}
	})
	window.ShowAndRun()
}

func newDebugClient() *debugClient {
	client := &debugClient{
		address:  widget.NewEntry(),
		name:     widget.NewEntry(),
		status:   widget.NewLabel("TCP fermée"),
		problem:  widget.NewLabel(""),
		terminal: newTextLog(),
		roomName: widget.NewLabel("Salle inconnue"),
	}
	client.address.SetText("localhost:8080")
	client.name.SetPlaceHolder("Nom du joueur")
	client.problem.Importance = widget.DangerImportance
	client.problem.Wrapping = fyne.TextWrapWord
	client.roomName.Wrapping = fyne.TextWrapWord
	client.connect = widget.NewButton("CONNECT", client.connectPlayer)
	client.name.OnSubmitted = func(string) {
		if !client.connect.Disabled() {
			client.connectPlayer()
		}
	}
	client.logout = widget.NewButton("LOGOUT", func() { client.send("LOGOUT") })
	client.quit = widget.NewButton("QUIT", func() { client.send("QUIT") })
	client.chat = newChatView(client.send)
	client.roomItems = newItemPanel("TAKE", client.send)
	client.inventory = newItemPanel("DROP", client.send)
	client.updateSession()
	return client
}

func (client *debugClient) content() fyne.CanvasObject {
	sessionButtons := container.NewHBox(client.connect, client.logout, client.quit)
	connection := container.NewVBox(
		container.NewGridWithColumns(2,
			container.NewBorder(nil, nil, widget.NewLabel("Serveur"), nil, client.address),
			container.NewBorder(nil, nil, widget.NewLabel("Joueur"), nil, client.name),
		),
		sessionButtons, client.status, client.problem,
	)

	inventory := container.NewBorder(widget.NewButton("INVENTORY", func() { client.send("INVENTORY") }),
		nil, nil, nil, client.inventory.content)
	tabs := container.NewAppTabs(
		container.NewTabItem("Commandes", commandPanel(client.send)),
		container.NewTabItem("Chat", client.chat.content),
		container.NewTabItem("Inventaire", inventory),
	)
	terminal := container.NewBorder(widget.NewLabel("Échanges TCP  ·  > envoyé  ·  < reçu"),
		nil, nil, nil, client.terminal.content)
	roomHeader := container.NewVBox(
		widget.NewLabelWithStyle("Objets au sol", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		client.roomName,
	)
	roomItems := container.NewBorder(roomHeader, nil, nil, nil, client.roomItems.content)
	left := container.NewVSplit(roomItems, terminal)
	left.SetOffset(0.72)
	panels := container.NewHSplit(left, tabs)
	panels.SetOffset(0.43)
	return container.NewBorder(connection, nil, nil, nil, panels)
}

func (client *debugClient) connectPlayer() {
	address := strings.TrimSpace(client.address.Text)
	name := strings.TrimSpace(client.name.Text)
	if address == "" || name == "" || strings.IndexFunc(name, unicode.IsSpace) >= 0 ||
		strings.IndexFunc(name, unicode.IsControl) >= 0 {
		client.problem.SetText("Saisis une adresse et un nom de joueur sans espace.")
		return
	}
	if client.conn != nil {
		client.send("CONNECT " + name)
		return
	}

	client.problem.SetText("")
	client.pending = "CONNECT " + name
	client.updateSession()
	client.terminal.append("Connexion à " + address)

	post := func(update func()) {
		fyne.Do(func() {
			if !client.closed {
				update()
			}
		})
	}
	postResponse := func(line string) { post(func() { client.receiveResponse(line) }) }
	go func() {
		conn, err := net.DialTimeout("tcp", address, commandTimeout)
		if err == nil {
			post(func() { client.conn = conn })
			err = observeConnection(conn, name, connectionCallbacks{
				logLine: func(line string) {
					fmt.Println(line)
					post(func() { client.terminal.append(line) })
				},
				identified: func() { postResponse("OK connected") },
				loggedOut:  func() { postResponse("OK logged out") },
				rejected:   func(err error) { postResponse(err.Error()) },
				response:   postResponse,
				event:      func(line string) { post(func() { client.chat.addEvent(line) }) },
			})
			conn.Close()
		}
		post(func() {
			client.conn, client.player, client.pending, client.followUp = nil, "", "", ""
			client.clearItems()
			client.updateSession()
			if err != nil {
				client.showError(err)
			} else {
				client.terminal.append("Connexion fermée")
			}
		})
	}()
}

func (client *debugClient) send(command string) {
	command = strings.TrimSpace(command)
	switch {
	case command == "":
		return
	case strings.ContainsAny(command, "\r\n"):
		client.problem.SetText("Envoie une seule commande à la fois.")
		return
	case client.conn == nil:
		client.problem.SetText("Ouvre d’abord une connexion TCP.")
		return
	case client.pending != "":
		client.problem.SetText("Une commande est déjà en cours.")
		return
	}

	conn := client.conn
	client.problem.SetText("")
	client.pending = command
	client.updateSession()
	client.terminal.append("> " + command)
	fmt.Println("> " + command)
	go func() {
		// Un seul lecteur traite les réponses et les événements de la connexion.
		err := conn.SetReadDeadline(time.Now().Add(commandTimeout))
		if err == nil {
			err = writeCommand(conn, command, nil)
		}
		if err != nil {
			fyne.Do(func() {
				if !client.closed && client.conn == conn {
					client.showError(err)
				}
			})
			conn.Close()
		}
	}()
}

func (client *debugClient) receiveResponse(line string) {
	command, followUp := client.pending, client.followUp
	client.pending, client.followUp = "", ""
	client.updateSession()

	if err := client.applyResponse(command, line); err != nil {
		client.showError(err)
		return
	}
	if followUp != "" {
		client.send(followUp)
	}
}

func (client *debugClient) applyResponse(command, line string) error {
	if line != "OK" && !strings.HasPrefix(line, "OK ") {
		return fmt.Errorf("%s", line)
	}
	verb, args, _ := strings.Cut(command, " ")
	switch strings.ToUpper(verb) {
	case "CONNECT":
		if line != "OK connected" {
			return fmt.Errorf("réponse CONNECT inattendue : %s", line)
		}
		client.player = args
		client.updateSession()
		client.refreshItems()
	case "LOGOUT":
		if line != "OK logged out" {
			return fmt.Errorf("réponse LOGOUT inattendue : %s", line)
		}
		client.player = ""
		client.clearItems()
		client.updateSession()
	case "LOOK":
		var room engine.LookView
		if err := decodeOK(line, &room); err != nil {
			return fmt.Errorf("LOOK : %w", err)
		}
		if room.Room == "" {
			return fmt.Errorf("LOOK : nom de salle absent")
		}
		client.roomName.SetText(room.Room)
		client.roomItems.update(room.Items)
	case "INVENTORY":
		var items map[string]uint64
		if err := decodeOK(line, &items); err != nil {
			return fmt.Errorf("INVENTORY : %w", err)
		}
		client.inventory.update(items)
	case "TAKE", "DROP":
		client.refreshItems()
	case "CHAT":
		client.chat.messageSent(args)
	}
	return nil
}

func (client *debugClient) refreshItems() {
	client.send("LOOK")
	if client.pending == "LOOK" {
		client.followUp = "INVENTORY"
	}
}

func (client *debugClient) clearItems() {
	client.roomName.SetText("Salle inconnue")
	client.roomItems.update(nil)
	client.inventory.update(nil)
}

func (client *debugClient) updateSession() {
	client.connect.Disable()
	client.logout.Disable()
	client.quit.Disable()
	client.address.Disable()
	client.name.Disable()

	switch {
	case client.pending != "":
		client.status.SetText("En cours · " + client.pending)
	case client.conn == nil:
		client.status.SetText("TCP fermée")
		client.address.Enable()
		client.name.Enable()
		client.connect.Enable()
	case client.player == "":
		client.status.SetText("TCP ouverte · aucun joueur identifié")
		client.name.Enable()
		client.connect.Enable()
		client.quit.Enable()
	default:
		client.status.SetText("Joueur · " + client.player)
		client.logout.Enable()
		client.quit.Enable()
	}
}

func (client *debugClient) showError(err error) {
	client.problem.SetText(err.Error())
	client.terminal.append("Erreur : " + err.Error())
}
