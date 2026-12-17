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

	infoTop, infoBar := bar()
	topBar := container.NewVBox(
		infoTop,
	)

	//Test commande LOOK
	roomDetails, roomContent := roomdetails()
	makeLookAction(network, infoBar, roomContent)


	inventory := inventory(w)
	eventLog, eventLabel, scrollPanel := event()
	showJournal := func(message string){
		fyne.Do(func() {
				newEvent := GetStyleText(message)
				eventLabel.Segments = append(eventLabel.Segments, newEvent)
				eventLabel.Refresh()
				scrollPanel.ScrollToBottom() 
			})
	}
	chatGUI, messageChat := chatroom(network, showJournal)

	leftArea := container.NewVSplit(roomDetails, eventLog)
	leftArea.SetOffset(0.65)

	rightArea := container.NewVSplit(inventory, chatGUI)
	rightArea.SetOffset(0.5)

	mainArea := container.NewHSplit(leftArea, rightArea)
	mainArea.SetOffset(0.7)

	actions := container.NewHBox()
	clientUI := &ClientUI{
		network: network,
		app: a,
		window: w,
		actions: actions,
		infoBar: infoBar,
		onLook: makeLookAction(network, infoBar, roomContent),
	}
	clientUI.actionButton()
	actions.Refresh()
	top := container.NewHBox(topBar, actions)
	content := container.NewBorder(
		top,
		nil,
		nil,
		nil,
		mainArea,
	)
	//Goroutine qui lit le journal en continue
	go func(){
		journal := network.GetJournal()
		for event := range journal{
			// network.ParseEvent(event)
			showJournal(event)
		}
		fmt.Println("Journal channel closed")
	}()
	go func(){
	events := network.GetEvent()
	for event := range events{
		e, err := ParseEvent(event)
		if err != nil {
			network.AddToJournal(err)
			continue
		}
		if e.action == "CHAT" {
			cm, err := e.ParseChat()
			if err != nil {
				network.AddToJournal(err)
				continue
			}
			fmt.Println(cm.message)
			str := fmt.Sprintf("[%s] %s : %s", cm.scope, cm.senderName, cm.message)
			fyne.Do(func() {
				messageChat.SetText(messageChat.Text + "\n" + str)
			})
		}
		fmt.Println(event)
	}
	fmt.Println("Event channel closed")
	}()

	w.Canvas().SetOnTypedKey(func(event *fyne.KeyEvent) {
    if event.Name == fyne.Key0 {
        connectSceen(clientUI)
    }})
	w.SetContent(content)
	w.ShowAndRun()
}
