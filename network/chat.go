package main

import (
	"fmt"
	"slices"
	"strings"
)

var scopes = []string{"ROOM", "GLOBAL", "GROUP"}

func (session *Session) Send(message string) error{
	session.writeMu.Lock()
	defer session.writeMu.Unlock()
	_, err := fmt.Fprintln(session.conn, message)
	return err
}


func handleChat (argsText string) string{
	scope, message, err := parseChatArgs(argsText)
	if err != nil {return err.Error()}
	fmt.Printf("CHAT command :\n   scope : %s \n   message : %s\n", scope, message)
	return "Chat delivery not implemented"
}


func parseChatArgs (args string) (string, string, error){
	if args == ""{
		return "", "", fmt.Errorf("(parseChatArgs error): scope and message missing")
	}
	scope, message, _ := strings.Cut(args, " ")
	if strings.TrimSpace(message) == "" {
		return "", "", fmt.Errorf("(parseChatArgs error): message missing")
	}
	scope = strings.ToUpper(scope)
	if !slices.Contains(scopes, scope){
		return "", "", fmt.Errorf("(parseChatArgs error): Invalid scope")
	   }
	return scope, message, nil
}