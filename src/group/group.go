package group

import (
	"slices"
	"strings"
	"fmt"
	"tap/src/protocol"
)

type Group struct {
	id uint64
	leaderID uint64
	members map[uint64]bool
}


var lstCommand = []string{"CREATE", "INVITE", "JOIN", "LEAVE"}

func parseGroupArgs(argsText string) (string, string, error){
	subCommand, args, _ := strings.Cut(argsText, " ")
	argsFields := strings.Fields(args)
	if len(argsFields) > 1{
		return "", "", protocol.ErrTooArguments
	}
	subCommand = strings.ToUpper(subCommand)
	if !slices.Contains(lstCommand, subCommand){
		return "", "", protocol.ErrInvalidCommand
	}
	if (subCommand == "CREATE" || subCommand == "LEAVE") && strings.TrimSpace(args) != ""{
		return "", "", protocol.ErrInvalidArguments
	}
	if (subCommand == "INVITE" || subCommand == "JOIN") && strings.TrimSpace(args) == "" {
		return "", "", protocol.ErrInvalidArguments
	}
	return subCommand, strings.TrimSpace(args), nil
}

func HandleGroup(argsText string, id uint64, manager *Manager) string {
	subCommand, args, err := parseGroupArgs(argsText)
	if err != nil {return err.Error()}
	fmt.Printf("GROUP command :\n   sub-command : %s \n   args : %s\n", subCommand, args)
	switch subCommand{
	case "CREATE":
		val, err := createGroup(id, manager)
		if err != nil {return err.Error()}
		return val
	default:
		return protocol.ErrNotImplemented.Error()
	}
}


func createGroup(leaderID uint64, manager *Manager) (string, error){
	manager.mu.Lock()
	defer manager.mu.Unlock()
	if hasInGroup(leaderID, manager) {return "", protocol.ErrAlreadyInGroup}
	
	group := &Group{
		id: manager.i,
		leaderID: leaderID,
		members: map[uint64]bool{leaderID: true},
	}
	manager.groups[manager.i] = group
	manager.i = manager.i + 1
	return fmt.Sprintf("OK group=%d", group.id), nil
}

func hasInGroup(id uint64, manager *Manager)  bool {
	for _, group := range manager.groups{
		if group.members[id] {return true}
	}
	return false
}