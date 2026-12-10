package main

import (
	"fmt"
	"log"
	"image/color"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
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
