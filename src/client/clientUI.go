package main

import "fyne.io/fyne/v2"

type ClientUI struct {
	app     fyne.App
	window  fyne.Window
	network *Network
	actions *fyne.Container
	infoBar *InfoBar
	onLook  func()
}

func (cUI *ClientUI) actionButton() fyne.CanvasObject {
	cUI.actions.Objects = nil

	explorationBtn := explorationMenu(cUI)
	// inventoryBtn := inventoryMenu(w)
	socialBtn := socialMenu(cUI.window, cUI.app, cUI.network)
	questBtn := questMenu(cUI.window)
	playerBtn := playerMenu(cUI)

	cUI.actions.Add(explorationBtn)
	// cUI.actions.Add(inventoryBtn)
	cUI.actions.Add(socialBtn)
	cUI.actions.Add(questBtn)
	cUI.actions.Add(playerBtn)
	cUI.actions.Refresh()
	return cUI.actions
}