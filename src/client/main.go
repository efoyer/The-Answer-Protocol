package main

import (
	"fmt"
	"log"
	"image/color"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/canvas"
)

func TextAlign(title string) fyne.CanvasObject {
	textTitle := canvas.NewText(title, color.White)
	textTitle.Alignment = fyne.TextAlignCenter
	textTitle.TextStyle = fyne.TextStyle{Bold: true}

	return container.NewMax(
		canvas.NewRectangle(color.RGBA{R: 45, G: 55, B: 75, A: 255}),
		container.NewPadded(textTitle),
	)
}
func bar() fyne.CanvasObject {
	playerLabel := widget.NewLabel("Player: unidentified")
	topBar := container.NewHBox(
		widget.NewLabel("TAPPPPP"),
		widget.NewLabel("HP:100"),
		widget.NewLabel("Room: unknown"),
		playerLabel,
	)
	return topBar
}

func roomdetails() fyne.CanvasObject {
	roomHeader := TextAlign("Room Details")

	roomContent := widget.NewLabel("ROOM DETAILS\nDescription:\nExits:\nItems:\nPCs:")

	return container.NewBorder(
		roomHeader,
		nil,
		nil,
		nil,
		roomContent,
	)
}

func inventory() fyne.CanvasObject {
	inventHeader := TextAlign("Inventory")

	inventory := widget.NewLabel("INVENTORY\n Your items:")

	return container.NewBorder(
		inventHeader,
		nil,
		nil,
		nil,
		inventory,
	)
}

func event() (fyne.CanvasObject, *widget.Label, *container.Scroll) {
	eventHeader := TextAlign("Event Log")

	eventLog := widget.NewLabel("EVENT LOG\nNo events yet.")
	scrollPanel := container.NewVScroll(eventLog)
	return container.NewBorder(
		eventHeader,
		nil,
		nil,
		nil,
		scrollPanel,
	), eventLog, scrollPanel
}


func chatroom() fyne.CanvasObject {
	chatTitle := TextAlign("Chat")

	chat := widget.NewMultiLineEntry()
	chat.SetText("Bienvenue dans le chat !")
	chat.Disable()

	messageInput := widget.NewEntry()
	messageInput.SetPlaceHolder("Écrire un message...")

	sendButton := widget.NewButton("Envoyer", nil)

	inputArea := container.NewBorder(
		nil,
		nil,
		nil,
		sendButton,
		messageInput,
	)

	return container.NewBorder(
		chatTitle,
		inputArea,
		nil,
		nil,
		chat,
	)
}

func explorationMenu(w fyne.Window) fyne.CanvasObject {
	var explorationBtn *widget.Button

	explorationMenu := fyne.NewMenu(
		"Exploration",
		fyne.NewMenuItem("LOOK", nil),
		fyne.NewMenuItem("MOVE", nil),
	)

	explorationBtn = widget.NewButton("Exploration", func() {
		widget.ShowPopUpMenuAtRelativePosition(
			explorationMenu,
			w.Canvas(),
			fyne.NewPos(0, explorationBtn.Size().Height),
			explorationBtn,
		)
	})
	return explorationBtn
}

func inventoryMenu(w fyne.Window) fyne.CanvasObject {
	var inventoryBtn *widget.Button
	inventoryMenu := fyne.NewMenu(
		"Inventory",
		fyne.NewMenuItem("INVENTORY", nil),
		fyne.NewMenuItem("TAKE", nil),
		fyne.NewMenuItem("DROP", nil),
	)

	inventoryBtn = widget.NewButton("Inventory", func() {
		widget.ShowPopUpMenuAtRelativePosition(
			inventoryMenu,
			w.Canvas(),
			fyne.NewPos(0, inventoryBtn.Size().Height),
			inventoryBtn,
		)
	})
	return inventoryBtn
}

func socialMenu(w fyne.Window) fyne.CanvasObject {
	var socialBtn *widget.Button
	socialMenu := fyne.NewMenu(
		"Social",
		fyne.NewMenuItem("TALK", nil),
		fyne.NewMenuItem("WHO", nil),
		fyne.NewMenuItem("GROUP", nil),
	)

	socialBtn = widget.NewButton("Social", func() {
		widget.ShowPopUpMenuAtRelativePosition(
			socialMenu,
			w.Canvas(),
			fyne.NewPos(0, socialBtn.Size().Height),
			socialBtn,
		)
	})
	return socialBtn
}

func questMenu(w fyne.Window) fyne.CanvasObject {
	var questBtn *widget.Button
	questMenu := fyne.NewMenu(
		"Quest",
		fyne.NewMenuItem("QUEST", nil),
		fyne.NewMenuItem("QUESTS", nil),
	)

	questBtn = widget.NewButton("Quest", func() {
		widget.ShowPopUpMenuAtRelativePosition(
			questMenu,
			w.Canvas(),
			fyne.NewPos(0, questBtn.Size().Height),
			questBtn,
		)
	})
	return questBtn
}

func playerMenu(w fyne.Window, network *Network, a fyne.App, actions *fyne.Container) fyne.CanvasObject {
	var playerBtn *widget.Button
	playerMenu := fyne.NewMenu(
		"Player",
		fyne.NewMenuItem(
			"QUIT", func() {
			network.Disconnect()
			a.Quit()
		}),
		fyne.NewMenuItem(
			"CONNECT", func() {
			connectSceen(a, w, network, actions)
		}),
		fyne.NewMenuItem("LOGOUT", func() {
			network.Disconnect()
			network.connected = true
			actionButton(a, w, network, actions)
		}),
	)

	playerBtn = widget.NewButton("Player", func() {
		widget.ShowPopUpMenuAtRelativePosition(
			playerMenu,
			w.Canvas(),
			fyne.NewPos(0, playerBtn.Size().Height),
			playerBtn,
		)
	})
	return playerBtn
}

func actionButton(a fyne.App, w fyne.Window, network *Network, actions *fyne.Container) fyne.CanvasObject {
	actions.Objects = nil

	explorationBtn := explorationMenu(w)
	inventoryBtn := inventoryMenu(w)
	socialBtn := socialMenu(w)
	questBtn := questMenu(w)
	playerBtn := playerMenu(w, network, a, actions)

	actions.Add(playerBtn)
	actions.Add(explorationBtn)
	actions.Add(inventoryBtn)
	actions.Add(socialBtn)
	actions.Add(questBtn)
	actions.Add(playerBtn)
	if network.connected == true {
		actions.Add(widget.NewButton("LOGOUT", nil))
	}
	actions.Refresh()
	return actions
}

func main() {
	conn, err := connectToServer()
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	network := newNetwork(conn)
	message, err := network.readMessage()
	if err != nil {
		panic(err)
	}
	println("Serveur :", message)
	if err != nil {
		panic(err)
	}
		//Lancement d'une goroutine qui va lire en boucle sur le serveur 
	// et recuperer les EVT et les resultats de commandes
	go func(){
		err := network.readServer()
		if err != nil {
			log.Print(err)
		}
	}()

	a := app.New()
	w := a.NewWindow("TAP answer proto")

	w.Resize(fyne.NewSize(1800, 850))

	infoTop := bar()
	topBar := container.NewVBox(
		infoTop,
	)

	roomDetails := roomdetails()
	inventory := inventory()
	eventLog, eventLabel, scrollPanel := event()
	chat := chatroom()

	leftArea := container.NewVSplit(roomDetails, eventLog)
	leftArea.SetOffset(0.65)

	rightArea := container.NewVSplit(inventory, chat)
	rightArea.SetOffset(0.5)

	mainArea := container.NewHSplit(leftArea, rightArea)
	mainArea.SetOffset(0.7)

	actions := container.NewHBox()
	actionButton(a, w, network, actions)
	actions.Refresh()
	top := container.NewHBox(topBar, actions)
	content := container.NewBorder(
		top,
		nil,
		nil,
		nil,
		mainArea,
	)
	//Goroutine qui lit les evenements en continue
	go func(){
		events := network.GetEvent()
		for event := range events{
			// network.ParseEvent(event)
			fyne.Do(func() {
				eventLabel.SetText(eventLabel.Text + "\n" + event)
				scrollPanel.ScrollToBottom()
			})
		}
		fmt.Println("Event channel closed")
	}()
	w.SetContent(content)
	w.ShowAndRun()
}
