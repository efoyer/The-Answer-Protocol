package main

import (
	"strings"
	"fmt"
	"slices"
	"unicode"
)

func parseCommand(line string) (string, string){
	command, other, _ := strings.Cut(line, " ")
	command = strings.ToUpper(command)
	return command, other
}


func connectCommand(name string) (string, error) {
	word := strings.Fields(name)
	if len(word) > 1 {
		return "", fmt.Errorf("%s", ErrInvalidArguments.Error())
	} else if len(word) == 0{
		return "", fmt.Errorf("%s", ErrEmptyValue.Error())
	} else {
		return word[0], nil
	}
}

func validCommandName(command string) bool {
	if command == "" {return false}
	for _, char := range command {
		if char < 'A' || char > 'Z' {return false}
	}
	return true
}

func hasControlCharacters (message string) bool {
	for _, char := range message{
		if unicode.IsControl(char) {return true}
	}
	return false
}

func handleCommand(session *Session, registry *NameRegistry, command string, argsText string) (string, bool){
	if !validCommandName(command){
		return "Invalid command", false
	}
	knownCommand := []string {"QUIT", "CONNECT", "LOOK", "MOVE", "CHAT", "WHO", "GROUP", "TAKE", "DROP",
							 "INVENTORY", "TALK", "ATTACK", "STATUS", "QUEST", "QUESTS"}

	subcommand, _ := parseCommand(argsText)
	arguments := strings.Fields(argsText)

	val := ""
	leave := false

	if session.name == "" && command != "CONNECT" && command != "QUIT" && command != ""{
		if slices.Contains(knownCommand, command){
			val = fmt.Sprintf("The %s command is only accessible when you are logged in.\n%s", command, ErrNotAuthenticated.Error())
		} else {
			val = ErrUnknownCommand.Error()
		}
	}else{
	switch command{
		case "QUIT":
			if len(arguments) == 0{
				val = "OK bye"
				leave = true
			} else {
				val = "The 'QUIT' command takes no arguments"
			}
		case "CONNECT":
			n, err := connectCommand(argsText)
			if err != nil {
				val = err.Error()
				break
			}
			err = registry.Replace(session.name, n, session)
			if err != nil {
				val = err.Error()
				break
			}
			session.name = n
			val = "OK connected"
		case "LOOK":
			val = "OK <json-data> (a faire)"
			
		case "MOVE":
			switch argsText{
				case "north":
					val = "OK room=<room-id> (a faire)"
				default:
					val = "OK (or not) room <room-id>"
			}
		case "CHAT":
			val = handleChat(argsText, session, registry)
		case "WHO":
			if len(arguments) == 0{
				val = fmt.Sprintf("OK players=%d", registry.Count())	
			} else {
				val = "The 'WHO' command takes no arguments"
			}
		case "GROUP":
			switch subcommand{
				case "CREATE":
					val = "OK group=<group-id> (cmd= GROUP CREATE)"
				case "INVITE":
					val = "OK (cmd=GROUP INVITE)"
				case "JOIN":
					val = "OK group=<group-id> (cmd=GROUP JOIN)"
				case "LEAVE":
					val = "OK (cmd=GROUP LEAVE)"
				default:
					val = "Unknown GROUP prefix"
			}
		case "TAKE":
			val = "OK taken=<item-id>"
		case "DROP":
			val = "OK dropped=<item-id>"
		case "INVENTORY":
			val = "OK [<json-item-list>]"
		case "TALK":
			val = "OK <dialogue>"
		case "ATTACK":
			val = "OK <combat-result>"
		case "STATUS":
			val = "oK {hp, max_hp, status}"
		case "QUEST":
			val = "OK <quest-data>"
		case "QUESTS":
			val = "OK <quest-list>"
		default:
			val = "Unknown command"

		}
	}
	return val, leave
}