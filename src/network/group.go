package network

import (
	"fmt"
	"slices"
	"strings"
	"tap/src/group"
	"tap/src/protocol"
)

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

func handleGroup(argsText string, manager *group.Manager, session *Session, registry *NameRegistry) string {
	subCommand, args, err := parseGroupArgs(argsText)
	if err != nil {return err.Error()}
	fmt.Printf("GROUP command :\n   sub-command : %s \n   args : %s\n", subCommand, args)
	switch subCommand{
	case "CREATE":
		val, err := manager.CreateGroup(session.id)
		if err != nil {return err.Error()}
		return val
	case "INVITE":
		val, err := inviteGroup(args, manager, session, registry)
		if err != nil {return err.Error()}
		return val
	default:
		return protocol.ErrNotImplemented.Error()
	}
}

func inviteGroup(name string, manager *group.Manager, LeadSession *Session, registry *NameRegistry) (string, error){
	destSession , exists := registry.Find(name)
	if !exists {return "", protocol.ErrPlayerNotFound}
	err := manager.InviteGroup(LeadSession.id, destSession.id)
	if err != nil {return "", err}
	err = destSession.Send(fmt.Sprintf("EVT GROUP INVITE %s", LeadSession.name))
	if err != nil {return "", protocol.ErrSendFailed}
	return "OK", nil
}