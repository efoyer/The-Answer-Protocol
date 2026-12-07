package network

import (
	"fmt"
	"log"
	"slices"
	"strings"
	"tap/src/group"
	"tap/src/protocol"
)

var scopes = []string{"ROOM", "GLOBAL", "GROUP"}

func (session *Session) Send(message string) error{
	session.writeMu.Lock()
	defer session.writeMu.Unlock()
	_, err := fmt.Fprintln(session.conn, message)
	return err
}


func handleChat (argsText string, sessionSender *Session, registry *NameRegistry, manager *group.Manager) string{
	scope, message, err := parseChatArgs(argsText)
	if err != nil {return err.Error()}
	fmt.Printf("CHAT command :\n   scope : %s \n   message : %s\n", scope, message)
	switch scope {
	case "GLOBAL":
		sendGlobal(message, sessionSender, registry)
		return "OK"
	case "GROUP":
		val, err := sendGroup(message, sessionSender, registry, manager)
		if err != nil {return err.Error()}
		return val
		
	case "ROOM":
		return protocol.ErrNotImplemented.Error()
	default:
		return protocol.ErrInvalidScope.Error()
	}
}

func sendGlobal (message string, sessionSender *Session, registry *NameRegistry) {
	str := fmt.Sprintf("EVT GLOBAL CHAT %s %s", sessionSender.name, message)
	for _, session := range registry.Sessions(){
		err := session.Send(str)
		if err != nil {
			log.Printf("error while sending a message to GLOBAL : %v", err.Error())
			fmt.Print(protocol.ErrSendFailed.Error())
			continue
		}
	}
}

func sendGroup (message string, sessionSender *Session, registry *NameRegistry, manager *group.Manager) (string, error){
	str := fmt.Sprintf("EVT GROUP CHAT %s %s", sessionSender.name, message)
	group := manager.GetGroup(sessionSender.id)
	if group == nil {return "", protocol.ErrNotInGroup}
	members := manager.GetMemberIDGroupList(group)
	for id := range members{
		session, exists := registry.FindWithID(id)
		if !exists {return "", protocol.ErrPlayerNotFound}
		err := session.Send(str)
				if err != nil {
			log.Printf("error while sending a message to GROUP : %v", err.Error())
			fmt.Print(protocol.ErrSendFailed.Error())
			continue
		}
	}
	return "OK", nil
}


func parseChatArgs (args string) (string, string, error){
	if args == ""{
		return "", "", protocol.ErrEmptyValue
	}
	scope, message, _ := strings.Cut(args, " ")
	if strings.TrimSpace(message) == "" {
		return "", "", protocol.ErrMessageMissing
	}
	scope = strings.ToUpper(scope)
	if !slices.Contains(scopes, scope){
		return "", "", protocol.ErrInvalidScope
	   }
	return scope, message, nil
}