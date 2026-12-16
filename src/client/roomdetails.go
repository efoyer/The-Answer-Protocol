package main

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func roomdetails() (fyne.CanvasObject, *widget.Label) {
	roomHeader := TextAlign("Room Details")

	roomContent := widget.NewLabel("ROOM DETAILS\n\tDescription:\n\tExits:\n\tItems:\n\tPCs:")

	return container.NewBorder(
		roomHeader,
		nil,
		nil,
		nil,
		roomContent,
	), roomContent
}

func UpdateInfoRoom(infoBar *InfoBar, roomContent *widget.Label, name string, description string, exits []string){
	infoBar.roomNameLabel.SetText("Room : " + name)
	content := fmt.Sprintf("ROOM DETAILS\n\tDescription: %s\n\tExits: %v\n\tItems:\n\tPCs:", description, strings.Join(exits, ", "))
	roomContent.SetText(content)
}
