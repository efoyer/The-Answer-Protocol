package main

import (
	"image/color"
	"log"
	"tap/src/protocol"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

//LOGIQUE
type ChatMessage struct{
	scope string
	senderName string
	message string
}


//GUI
func chatroom(network *Network, showJournal func(string)) (fyne.CanvasObject, *widget.Label) {
	chatTitle := TextAlign("Chat")

	chat := widget.NewLabel("Bienvenue dans le chat !")
	chat.Wrapping = fyne.TextWrapWord

	background := canvas.NewRectangle(color.NRGBA{R: 24, G: 24, B: 24, A: 255})
	chatArea := container.NewVScroll(chat)
	

	display := container.NewThemeOverride(
		container.NewStack(background, chatArea),
		theme.DarkTheme(),
	)

	messageInput := widget.NewEntry()
	messageInput.SetPlaceHolder("Écrire un message...")

	send := func (){
		message := messageInput.Text
		go func(message string) {
			defer fyne.Do(func() {messageInput.SetText("")})
			err := network.SendChat(message)
			if err == protocol.ErrMessageTooLong{
				showJournal(err.Error())
				return
			} else if err != nil {
				log.Print(err)
				return
			}
		}(message)
	}
	messageInput.OnSubmitted = func(_ string) {send()}
	sendButton := widget.NewButton("Envoyer", send)
	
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
		display,
	), chat
}
