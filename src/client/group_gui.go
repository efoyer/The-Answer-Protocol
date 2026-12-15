package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"tap/src/protocol"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

//LOGIQUE

func CreateGroup(n *Network) (uint64, error){
	n.mu.Lock()
	defer n.mu.Unlock()
	command := "GROUP CREATE"
	err := n.SendCommand(command)
	if err != nil {return 0, err}
	response, err := n.waitResponse()
	if err != nil {return 0, err}
	if !strings.HasPrefix(response, "OK group=") {return 0, protocol.ErrInvalidResponse}
	numString := strings.TrimPrefix(response, "OK group=")
	num, err := strconv.ParseUint(numString, 10, 64)
	if err != nil {return 0, protocol.ErrInvalidResponse}
	return num, nil
}

func LeaveGroup(n *Network) error{
	n.mu.Lock()
	defer n.mu.Unlock()
	err := n.SendCommand("GROUP LEAVE")
	if err != nil {return err}
	response, err := n.waitResponse()
	if err != nil {return err}
	if response != "OK" {return protocol.ErrInvalidResponse}
	return nil
}

func InviteGroup(n *Network, playerName string) error{
	n.mu.Lock()
	defer n.mu.Unlock()
	command := "GROUP INVITE " + playerName
	err := n.SendCommand(command)
	if err != nil {return err}
	response, err := n.waitResponse()
	if err != nil {return err}
	if response != fmt.Sprintf("OK invited=[%s] failed=[]", playerName) {return protocol.ErrInvalidResponse}
	return nil
}

func JoinGroup(n *Network, playerName string) (uint64, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	
	command := "GROUP JOIN " + playerName
	err := n.SendCommand(command)
	if err != nil {return 0, err}
	response, err := n.waitResponse()
	if err != nil {return 0, err}
	
	if !strings.HasPrefix(response, "OK group=") {return 0, protocol.ErrInvalidResponse}
	numString := strings.TrimPrefix(response, "OK group=")
	num, err := strconv.ParseUint(numString, 10, 64)
	if err != nil {return 0, protocol.ErrInvalidResponse}
	return num, nil
}


func GetCandidates(n *Network) ([]string, error){
	n.mu.Lock()
	defer n.mu.Unlock()

	playerList := []string{}
	err := n.SendCommand("GROUP CANDIDATES")
	if err != nil {return nil, err}

	response, err := n.waitResponse()
	if err != nil {return nil, err}

	if !strings.HasPrefix(response, "OK players=") {return nil, protocol.ErrInvalidResponse}
	response = strings.TrimPrefix(response, "OK players=")

	err = json.Unmarshal([]byte(response), &playerList)
	if err != nil {return nil, protocol.ErrInvalidResponse}
	return playerList, nil
}

func GetInvitations(n *Network) ([]string, error){
	n.mu.Lock()
	defer n.mu.Unlock()

	playerList := []string{}
	err := n.SendCommand("GROUP INVITATIONS")
	if err != nil {return nil, err}

	response, err := n.waitResponse()
	if err != nil {return nil, err}

	if !strings.HasPrefix(response, "OK players=") {return nil, protocol.ErrInvalidResponse}
	response = strings.TrimPrefix(response, "OK players=")

	err = json.Unmarshal([]byte(response), &playerList)
	if err != nil {return nil, protocol.ErrInvalidResponse}
	return playerList, nil
}

func GetList(n *Network, arg string) ([]string, error){
	n.mu.Lock()
	defer n.mu.Unlock()

	if arg != "INVITATIONS" && arg != "CANDIDATES" {return nil, protocol.ErrInvalidArguments}

	playerList := []string{}
	err := n.SendCommand("GROUP " + arg)
	if err != nil {return nil, err}

	response, err := n.waitResponse()
	if err != nil {return nil, err}

	if !strings.HasPrefix(response, "OK players=") {return nil, protocol.ErrInvalidResponse}
	response = strings.TrimPrefix(response, "OK players=")

	err = json.Unmarshal([]byte(response), &playerList)
	if err != nil {return nil, protocol.ErrInvalidResponse}
	return playerList, nil
}

//GUI

func showInviteWindow(w fyne.Window, n *Network) {
	status := widget.NewLabel("Loading...")
	status.Wrapping = fyne.TextWrapWord
	playerListContainer := container.NewVBox()
	w.SetContent(container.NewBorder(
		status,
		nil,
		nil,
		nil,
		container.NewVScroll(playerListContainer),
	))
	w.Show()

	sending := false
	sendInvite := func(name string) {
		if sending {
			return
		}
		sending = true
		status.SetText("Sending invitation to " + name + "...")

		go func() {
			err := InviteGroup(n, name)
			fyne.Do(func() {
				sending = false
				if err != nil {
					status.SetText("Could not invite " + name + ": " + err.Error())
					return
				}
				status.SetText("Invitation sent to " + name)
			})
		}()
	}

	go func() {
		candidatesList, err := GetList(n, "CANDIDATES")
		fyne.Do(func() {
			if err != nil {
				status.SetText("Could not load players: " + err.Error())
				return
			}
			if len(candidatesList) == 0 {
				status.SetText("No players available.")
				return
			}
			for _, name := range candidatesList {
				playerListContainer.Add(widget.NewButton(name, func() {
					sendInvite(name)
				}))
			}
			status.SetText("Choose a player to invite.")
		})
	}()
}

func showJoinWindow(w fyne.Window, n *Network) {
	status := widget.NewLabel("Loading...")
	status.Wrapping = fyne.TextWrapWord
	playerListContainer := container.NewVBox()
	w.SetContent(container.NewBorder(
		status,
		nil,
		nil,
		nil,
		container.NewVScroll(playerListContainer),
	))
	w.Show()

	sending := false
	sendJoin := func(name string) {
		if sending {
			return
		}
		sending = true
		status.SetText("Join " + name + "...")

		go func() {
			_, err := JoinGroup(n, name)
			fyne.Do(func() {
				sending = false
				if err != nil {
					status.SetText("Could not join " + name + ": " + err.Error())
					return
				}
				status.SetText("Join " + name)
			})
		}()
	}

	go func() {
		invitationList, err := GetList(n, "INVITATIONS")
		fyne.Do(func() {
			if err != nil {
				status.SetText("Could not load players: " + err.Error())
				return
			}
			if len(invitationList) == 0 {
				status.SetText("No invitation received.")
				return
			}
			for _, name := range invitationList {
				playerListContainer.Add(widget.NewButton(name, func() {
					sendJoin(name)
				}))
			}
			status.SetText("Choose a player to join.")
		})
	}()
}
