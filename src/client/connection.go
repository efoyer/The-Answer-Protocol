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

func connectionForm(cui *ClientUI, connectionWindow fyne.Window) fyne.CanvasObject {
	nameInput := widget.NewEntry()
	titleConnexion := canvas.NewText("Enter your name:", color.White)
	titleConnexion.Alignment = fyne.TextAlignCenter
	titleConnexion.TextStyle = fyne.TextStyle{Bold: true}

	errorLabel := widget.NewLabel("")
	errorLabel.Importance = widget.DangerImportance

	connect := func() {
		err := pressConnexion(cui.network, nameInput.Text)
		if err != nil {
			errorLabel.SetText(err.Error())
		}else {
			errorLabel.SetText("Connexion reussi !")
			cui.network.connected = true
			cui.actionButton()
			cui.infoBar.playerNameLabel.SetText("Player: " + nameInput.Text)
			cui.onLook()
			connectionWindow.Close()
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

func connectSceen(cui *ClientUI) {
	csw := cui.app.NewWindow("Connection")
	csw.Resize(fyne.NewSize(600, 400))
	conneform := connectionForm(cui, csw)
	csw.SetContent(conneform)
	csw.Show()
}
