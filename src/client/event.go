package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/container"
)

func event() (fyne.CanvasObject, *widget.Label, *container.Scroll) {
	eventHeader := TextAlign("Event Log")

	eventLog := widget.NewLabel("EVENT LOG\nNo events yet.")
	scrollPanel := container.NewVScroll(eventLog)
	return container.NewBorder(
		eventHeader,
		nil,
		nil,
		nil,
		scrollPanel,
	), eventLog, scrollPanel
}