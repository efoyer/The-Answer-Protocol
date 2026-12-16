package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
	"log"
)

func explorationMenu(w fyne.Window) fyne.CanvasObject {
	var explorationBtn *widget.Button

	explorationMenu := fyne.NewMenu(
		"Exploration",
		fyne.NewMenuItem("LOOK", nil),
		fyne.NewMenuItem("MOVE", nil),
	)

	explorationBtn = widget.NewButton("Exploration", func() {
		widget.ShowPopUpMenuAtRelativePosition(
			explorationMenu,
			w.Canvas(),
			fyne.NewPos(0, explorationBtn.Size().Height),
			explorationBtn,
		)
	})
	return explorationBtn
}

// func inventoryMenu(w fyne.Window) fyne.CanvasObject {
// 	var inventoryBtn *widget.Button
// 	inventoryMenu := fyne.NewMenu(
// 		"Inventory",
// 		fyne.NewMenuItem("INVENTORY", nil),
// 		fyne.NewMenuItem("TAKE", nil),
// 		fyne.NewMenuItem("DROP", nil),
// 	)

// 	inventoryBtn = widget.NewButton("Inventory", func() {
// 		widget.ShowPopUpMenuAtRelativePosition(
// 			inventoryMenu,
// 			w.Canvas(),
// 			fyne.NewPos(0, inventoryBtn.Size().Height),
// 			inventoryBtn,
// 		)
// 	})
// 	return inventoryBtn
// }

func createMiniWindow(a fyne.App, s string) fyne.Window {
	wj := a.NewWindow(s)
	wj.Resize(fyne.NewSize(500, 300))
	return wj
}

func socialMenu(w fyne.Window, a fyne.App, n *Network) fyne.CanvasObject {
	var socialBtn *widget.Button
	groupMenu := fyne.NewMenu(
		"Group",
		fyne.NewMenuItem("CREATE", func(){
			go func(n *Network){
				_, err := CreateGroup(n)
				if err != nil {
					log.Print(err)
				}
			}(n)
		}),
		fyne.NewMenuItem("JOIN", func() {
			window := createMiniWindow(a, "JOIN")
			showJoinWindow(window, n)
		}),
		fyne.NewMenuItem("LEAVE", func() {
			go func(n *Network){
				err := LeaveGroup(n)
				if err != nil {log.Print(err)}
			}(n)
		}),
		fyne.NewMenuItem("INVITE", func() {
			window := createMiniWindow(a, "INVITE")
			showInviteWindow(window, n)
		}),
		fyne.NewMenuItem("SHOW", func() {
			window := createMiniWindow(a, "Informations du groupe")
			showInfoWindow(window, n)
		}),
	)

	socialMenu := fyne.NewMenu(
		"Social",
		fyne.NewMenuItem("TALK", nil),
		fyne.NewMenuItem("WHO", nil),
		&fyne.MenuItem{
			Label: "GROUP",
			ChildMenu: groupMenu,
		},
	)

	socialBtn = widget.NewButton("Social", func() {
		widget.ShowPopUpMenuAtRelativePosition(
			socialMenu,
			w.Canvas(),
			fyne.NewPos(0, socialBtn.Size().Height),
			socialBtn,
		)
	})
	return socialBtn
}

func questMenu(w fyne.Window) fyne.CanvasObject {
	var questBtn *widget.Button
	questMenu := fyne.NewMenu(
		"Quest",
		fyne.NewMenuItem("QUEST", nil),
		fyne.NewMenuItem("QUESTS", nil),
	)

	questBtn = widget.NewButton("Quest", func() {
		widget.ShowPopUpMenuAtRelativePosition(
			questMenu,
			w.Canvas(),
			fyne.NewPos(0, questBtn.Size().Height),
			questBtn,
		)
	})
	return questBtn
}

func playerMenu(w fyne.Window, network *Network, a fyne.App, actions *fyne.Container, nameLabel *widget.Label) fyne.CanvasObject {
	var playerBtn *widget.Button
	playerMenu := fyne.NewMenu(
		"Player",
		fyne.NewMenuItem(
			"CONNECT", func() {
			connectSceen(a, w, network, actions, nameLabel)
		}),
		fyne.NewMenuItem(
			"QUIT", func() {
			network.Disconnect()
			a.Quit()
		}),
	)
	if network.connected == true {
		playerMenu = fyne.NewMenu(
		"Player",
		fyne.NewMenuItem(
			"CONNECT", func() {
			connectSceen(a, w, network, actions, nameLabel)
		}),
		fyne.NewMenuItem("LOGOUT", func() {
			network.DisconnectPlayer()
			nameLabel.SetText("Player: unidentified")
			network.connected = false
			actionButton(a, w, network, actions, nameLabel)
		}),
		fyne.NewMenuItem(
			"QUIT", func() {
			network.Disconnect()
			a.Quit()
		}),
	)}
	playerBtn = widget.NewButton("Player", func() {
		widget.ShowPopUpMenuAtRelativePosition(
			playerMenu,
			w.Canvas(),
			fyne.NewPos(0, playerBtn.Size().Height),
			playerBtn,
		)
	})
	return playerBtn
}

func actionButton(a fyne.App, w fyne.Window, network *Network, actions *fyne.Container, playerLabel *widget.Label) fyne.CanvasObject {
	actions.Objects = nil

	explorationBtn := explorationMenu(w)
	// inventoryBtn := inventoryMenu(w)
	socialBtn := socialMenu(w, a, network)
	questBtn := questMenu(w)
	playerBtn := playerMenu(w, network, a, actions, playerLabel)

	actions.Add(explorationBtn)
	// actions.Add(inventoryBtn)
	actions.Add(socialBtn)
	actions.Add(questBtn)
	actions.Add(playerBtn)
	actions.Refresh()
	return actions
}
