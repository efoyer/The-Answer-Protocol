package network

import (
	"fmt"
	"slices"
	"strings"
	"tap/src/group"
	"tap/src/protocol"
)

var lstCommand = []string{"CREATE", "INVITE", "JOIN", "LEAVE", "SHOW"}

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
	case "JOIN":
		val, err := joinGroup(args, manager, registry, session)
		if err != nil {return err.Error()}
		return val
	case "SHOW":
		val, err := showGroup(manager, registry, session)
		if err != nil {return err.Error()}
		return val
	case "LEAVE":
		val, err := leaveGroup(manager, registry, session)
		if err != nil {return err.Error()}
		return val
	default:
		return protocol.ErrUnknownCommand.Error()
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

func joinGroup(leaderName string, manager *group.Manager, registry *NameRegistry, session *Session) (string, error){
	//recupere la session du leader du groupe via le nom
	leadSession, exists := registry.Find(leaderName)
	if !exists{
		return "", protocol.ErrGroupNotFound
	}

	groupId, err := manager.AddPlayer(session.id, leadSession.id)
	if err != nil {return "", err}
	membersIDs, err := manager.MemberIDs(session.id)
	if err != nil {return "", err}
	_, err = sendGroup(fmt.Sprintf("EVT GROUP JOIN %s", session.name), membersIDs, session, registry, manager)
	return fmt.Sprintf("OK group=%d", groupId), err
}

func leaveGroup(manager *group.Manager, registry *NameRegistry, session *Session) (string, error){
	receiverIDs, err := manager.RemovePlayer(session.id)
	str := fmt.Sprintf("EVT GROUP LEAVE %s", session.name)
	sendGroup(str, receiverIDs, session, registry, manager)
	return "OK", err
}

func showGroup(manager *group.Manager, registry *NameRegistry, session *Session) (string, error){
	// Copier les noms sous le verrou, sans lire les noms mutables des sessions.
	registry.mu.Lock()
	names := make(map[uint64]string, len(registry.names))
	for name, member := range registry.names {
		names[member.id] = name
	}
	registry.mu.Unlock()

	return manager.ShowGroup(session.id, names)
}
