package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// chatPanel construit uniquement l'interface : aucun message réseau n'est envoyé.
func chatPanel() fyne.CanvasObject {
	chatMessages := widget.NewLabel("Aucun message pour le moment.")
	chatMessages.Wrapping = fyne.TextWrapWord
	chatScroll := container.NewVScroll(chatMessages)
	chatHistory := container.NewThemeOverride(container.NewStack(
		canvas.NewRectangle(color.NRGBA{R: 24, G: 24, B: 24, A: 255}), chatScroll,
	), theme.DarkTheme())

	messageInput := widget.NewEntry()
	messageInput.SetPlaceHolder("Écrire un message…")

	// À brancher : sendButton.OnTapped pour l'envoi au serveur.
	// messageInput.OnSubmitted permettra aussi d'envoyer avec la touche Entrée.
	sendButton := widget.NewButton("Envoyer", nil)
	inputRow := container.NewBorder(nil, nil, nil, sendButton, messageInput)

	return container.NewBorder(widget.NewLabel("Chat"), inputRow, nil, nil, chatHistory)
}
