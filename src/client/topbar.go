package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/container"
)

type InfoBar struct {
	playerNameLabel widget.Label
	HPLabel widget.Label
	roomNameLabel widget.Label
}

func bar() (fyne.CanvasObject, *InfoBar) {
	infoBar := &InfoBar{
		playerNameLabel: *widget.NewLabel("Player: unidentified"),
		HPLabel: *widget.NewLabel("HP:100"),
		roomNameLabel: *widget.NewLabel("Room: unknown"),
	}

	topBar := container.NewHBox(
		widget.NewLabel("TAPPPPP"),
		&infoBar.HPLabel,
		&infoBar.roomNameLabel,
		&infoBar.playerNameLabel,
	)
	return topBar, infoBar
}
