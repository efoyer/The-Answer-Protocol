package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/container"
)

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
