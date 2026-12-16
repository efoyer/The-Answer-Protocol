package main

import (
	"fmt"
	"strings"
	"tap/src/engine"
	"log"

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

func UpdateInfoRoom(infoBar *InfoBar, roomContent *widget.Label, lookView *engine.LookView){
	infoBar.roomNameLabel.SetText("Room : " + lookView.Room)
	content := fmt.Sprintf("ROOM DETAILS\n\tDescription: \n\tPlayers: %v\n\tItems: \n\tPCs:", strings.Join(lookView.Players, ", "))
	roomContent.SetText(content)
}

func makeLookAction(n *Network, infoBar *InfoBar, roomContent *widget.Label) func(){
	f := func(){
		go func() {
			lookView, err := n.Look()
			if err != nil {
				log.Print(err)
				return
			}
			fyne.Do(func() {
				UpdateInfoRoom(infoBar, roomContent, lookView)
			})
		}()
	}
	return f
}