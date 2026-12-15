package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/container"
)

func actionInventory(w fyne.Window, lst []string) fyne.CanvasObject {
	box := container.NewVBox()
	for _, item := range lst {

		var itemBtn *widget.Button
		itemBtn = widget.NewButton(item, func() {
			menuInv := fyne.NewMenu(
				item,
				fyne.NewMenuItem("TAKE", nil),
				fyne.NewMenuItem("DROP", nil),
			)

			widget.ShowPopUpMenuAtRelativePosition(
				menuInv,
				w.Canvas(),
				fyne.NewPos(itemBtn.Size().Width, 1),
				itemBtn,
			)})
		box.Add(itemBtn)
	}
	return box
}

func inventory(w fyne.Window) fyne.CanvasObject {
	inventHeader := TextAlign("Inventory")
	lst := []string{"pizza", "tacos", "kebab", "miammiam", "abcd", "qqqq"}
	actionBtn := actionInventory(w, lst)

	return container.NewBorder(
		inventHeader,
		nil,
		actionBtn,
		nil,
		nil,
	)
}
