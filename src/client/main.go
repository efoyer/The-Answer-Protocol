package main

import (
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

func event() fyne.CanvasObject {
	eventHeader := TextAlign("Event Log")

	eventLog := widget.NewLabel("EVENT LOG\nNo events yet.")
	return container.NewBorder(
		eventHeader,
		nil,
		nil,
		nil,
		eventLog,
	)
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


func actionButton() fyne.CanvasObject {
	actions := container.NewHBox(
		widget.NewButton("LOOK", nil),
		widget.NewButton("MOVE", nil),
		widget.NewButton("TAKE", nil),
		widget.NewButton("DROP", nil),
		widget.NewButton("TALK", nil),
		widget.NewButton("ATTACK", nil),
		widget.NewButton("STATUS", nil),
		widget.NewButton("QUEST", nil),
		widget.NewButton("QUESTS", nil),
		widget.NewButton("WHO", nil),
		widget.NewButton("GROUP", nil),
		widget.NewButton("QUIT", nil),
	)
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
	err = network.SendCommand("CONNECT tommy")
	err = network.SendCommand("CHAT GLOBAL Bonjour tout le monde !")
	if err != nil {
		panic(err)
	}

	a := app.New()
	w := a.NewWindow("TAP answer proto")

	w.Resize(fyne.NewSize(1800, 850))
	topBar := bar()
	roomDetails := roomdetails()
	inventory := inventory()
	eventLog := event()
	chat := chatroom()

	leftArea := container.NewVSplit(roomDetails, eventLog)
	leftArea.SetOffset(0.65)

	rightArea := container.NewVSplit(inventory, chat)
	rightArea.SetOffset(0.5)

	mainArea := container.NewHSplit(leftArea, rightArea)
	mainArea.SetOffset(0.7)

	actions := actionButton()
	content := container.NewBorder(
		topBar,
		actions,
		nil,
		nil,
		mainArea,
	)
	w.SetContent(content)
	w.ShowAndRun()
}
