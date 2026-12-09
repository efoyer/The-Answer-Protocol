package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/container"
)

func connectionForm() fyne.CanvasObject{
	nameInput := widget.NewEntry()

	errorLabel := widget.NewLabel("")
	errorLabel.Importance = widget.DangerImportance

	connexionBtn := widget.NewButton("Connexion", nil)

	container := container.NewVBox(
		nameInput,
		errorLabel,
		connexionBtn,
	)
	return container
}