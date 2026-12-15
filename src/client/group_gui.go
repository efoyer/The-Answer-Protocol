package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"tap/src/protocol"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/go-logfmt/logfmt"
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

type groupInfo struct {
	ID      uint64
	Leader  string
	Count   int
	Members []string
}

func GetGroupInfo(n *Network) (groupInfo, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	if err := n.SendCommand("GROUP SHOW"); err != nil {
		return groupInfo{}, err
	}

	response, err := n.waitResponse()
	if err != nil {
		return groupInfo{}, err
	}
	return parseGroupInfo(response)
}

func parseGroupInfo(response string) (groupInfo, error) {
	payload, ok := strings.CutPrefix(response, "OK ")
	if !ok {
		return groupInfo{}, protocol.ErrInvalidResponse
	}

	// La liste JSON peut contenir des espaces. Elle se décode séparément.
	metadata, memberJSON, ok := strings.Cut(payload, " members=")
	if !ok {
		return groupInfo{}, protocol.ErrInvalidResponse
	}

	fields := make(map[string]string)
	decoder := logfmt.NewDecoder(strings.NewReader(metadata))
	if !decoder.ScanRecord() {
		return groupInfo{}, protocol.ErrInvalidResponse
	}
	for decoder.ScanKeyval() {
		fields[string(decoder.Key())] = string(decoder.Value())
	}
	if decoder.Err() != nil || fields["leader"] == "" {
		return groupInfo{}, protocol.ErrInvalidResponse
	}

	id, err := strconv.ParseUint(fields["group"], 10, 64)
	if err != nil {
		return groupInfo{}, protocol.ErrInvalidResponse
	}
	count, err := strconv.Atoi(fields["count"])
	if err != nil {
		return groupInfo{}, protocol.ErrInvalidResponse
	}
	var members []string
	if err := json.Unmarshal([]byte(memberJSON), &members); err != nil || members == nil || len(members) != count {
		return groupInfo{}, protocol.ErrInvalidResponse
	}
	return groupInfo{ID: id, Leader: fields["leader"], Count: count, Members: members}, nil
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


func showInfoWindow(w fyne.Window, n *Network) {
	status := widget.NewLabel("Chargement…")
	status.Wrapping = fyne.TextWrapWord
	content := container.NewVBox(status)
	w.SetContent(container.NewVScroll(container.NewPadded(content)))
	w.Show()

	go func() {
		info, err := GetGroupInfo(n)
		slices.Sort(info.Members)
		fyne.Do(func() {
			if err != nil {
				if err.Error() == protocol.ErrNotInGroup.Error() {
					status.SetText("Tu ne fais partie d’aucun groupe.")
				} else {
					status.SetText("Impossible de charger le groupe : " + err.Error())
				}
				return
			}

			// Le formulaire place chaque libellé à gauche de sa valeur.
			details := container.New(layout.NewFormLayout())
			for _, row := range []struct{ label, value string }{
				{"Groupe", fmt.Sprintf("#%d", info.ID)},
				{"Chef", info.Leader},
				{"Effectif", strconv.Itoa(info.Count)},
			} {
				details.Add(widget.NewLabelWithStyle(row.label, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
				value := widget.NewLabel(row.value)
				value.Wrapping = fyne.TextWrapBreak
				details.Add(value)
			}

			members := container.NewVBox()
			for _, name := range info.Members {
				label := widget.NewLabel(name)
				label.Wrapping = fyne.TextWrapBreak
				members.Add(label)
			}
			membersTitle := widget.NewLabelWithStyle("Membres", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
			content.Add(container.NewVBox(details, widget.NewSeparator(), membersTitle, members))
			status.Hide()
		})
	}()
}
