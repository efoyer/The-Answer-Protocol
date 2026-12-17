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
	itemList := []string{}
	npcNameList := []string{}

	for item, quantity := range lookView.Items{
		str := fmt.Sprintf("%s x%d", item, quantity)
		itemList = append(itemList, str)
	}

	for _, npc := range lookView.NPCs{
		npcNameList = append(npcNameList, npc.Type)
	}

	playerStr := strings.Join(lookView.Players, ", ")
	itemStr := strings.Join(itemList, ", ")
	npcStr := strings.Join(npcNameList, ", ")

	content := fmt.Sprintf("ROOM DETAILS\n\tDescription: \n\tPlayers: %s\n\tItems: %s\n\tNPCs: %s", playerStr, itemStr, npcStr)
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