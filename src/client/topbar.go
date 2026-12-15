package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/container"
)

func bar() (fyne.CanvasObject, *widget.Label) {
	playerLabel := widget.NewLabel("Player: unidentified")
	topBar := container.NewHBox(
		widget.NewLabel("TAPPPPP"),
		widget.NewLabel("HP:100"),
		widget.NewLabel("Room: unknown"),
		playerLabel,
	)
	return topBar, playerLabel
}
