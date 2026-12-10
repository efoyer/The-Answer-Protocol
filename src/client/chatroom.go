package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/container"
)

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
