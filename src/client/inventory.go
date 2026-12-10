package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/container"
)

func inventory() fyne.CanvasObject {
	inventHeader := TextAlign("Inventory")

	inventory := widget.NewLabel("INVENTORY\n Your items:")

	return container.NewBorder(
		inventHeader,
		nil,
		nil,
		nil,
		inventory,
	)
}
