package main

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func actionInventory(lst []string, cUI *ClientUI) fyne.CanvasObject {
	box := container.NewVBox()
	for _, item := range lst {

		var itemBtn *widget.Button
		itemBtn = widget.NewButton(item, func() {
			menuInv := fyne.NewMenu(
				item,
				fyne.NewMenuItem("TAKE", nil),
				fyne.NewMenuItem("DROP", func() {
					err := cUI.network.Drop(item)
					if err != nil {
						log.Print(err)
						return
					}
					cUI.onLook()
				}),
			)

			widget.ShowPopUpMenuAtRelativePosition(
				menuInv,
				cUI.window.Canvas(),
				fyne.NewPos(itemBtn.Size().Width, 1),
				itemBtn,
			)})
		box.Add(itemBtn)
	}
	return box
}

func inventory(cUI *ClientUI) fyne.CanvasObject {
	inventHeader := TextAlign("Inventory")
	lst := []string{"pizza", "tacos", "kebab", "miammiam", "abcd", "qqqq"}
	actionBtn := actionInventory(lst, cUI)

	return container.NewBorder(
		inventHeader,
		nil,
		actionBtn,
		nil,
		nil,
	)
}
