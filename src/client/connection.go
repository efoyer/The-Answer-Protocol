package main

import (
	"image/color"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/container"
)

func pressConnexion(network *Network, nameInput string) error {
	err := network.ConnectPlayer(nameInput)
	if err != nil {
		return err
	}
	return nil
}

func connectionForm(network *Network, csw fyne.Window, actions *fyne.Container, a fyne.App, w fyne.Window, playerLabel *widget.Label) fyne.CanvasObject{
	nameInput := widget.NewEntry()
	titleConnexion := canvas.NewText("Enter your name:", color.White)
	titleConnexion.Alignment = fyne.TextAlignCenter
	titleConnexion.TextStyle = fyne.TextStyle{Bold: true}

	errorLabel := widget.NewLabel("")
	errorLabel.Importance = widget.DangerImportance

	connect := func() {
		err := pressConnexion(network, nameInput.Text)
		if err != nil {
			errorLabel.SetText(err.Error())
		}else {
			errorLabel.SetText("Connexion reussi !")
			network.connected = true
			actionButton(a, w, network, actions, playerLabel)
			playerLabel.SetText("Player: " + nameInput.Text)
			csw.Close()
		}
	}

	connexionBtn := widget.NewButton("Connexion", connect)
	nameInput.OnSubmitted = func(_ string) {
	connect()
	}
	splitTitle := container.NewVBox(titleConnexion, nameInput)
	contain := container.NewBorder(
		splitTitle,
		connexionBtn,
		errorLabel,
		nil,
		nil,
	)
	return contain
}

func connectSceen(a fyne.App, w fyne.Window, network *Network, actions *fyne.Container, playerLabel *widget.Label) {
	csw := a.NewWindow("Connection")
	csw.Resize(fyne.NewSize(600, 400))
	conneform := connectionForm(network, csw, actions, a, w, playerLabel)
	csw.SetContent(conneform)
	csw.Show()
}
