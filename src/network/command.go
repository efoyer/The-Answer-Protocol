package network

import (
	"fmt"
	"log"
	"slices"
	"strings"
	"tap/src/engine"
	"tap/src/group"
	"tap/src/protocol"
	"unicode"
)

func parseCommand(line string) (string, string) {
	command, other, _ := strings.Cut(line, " ")
	command = strings.ToUpper(command)
	return command, other
}

func connectCommand(name string) (string, error) {
	word := strings.Fields(name)
	if len(word) > 1 {
		return "", protocol.ErrTooArguments
	} else if len(word) == 0 {
		return "", protocol.ErrEmptyValue
	} else {
		return word[0], nil
	}
}

func Connect(argsText string, session *Session, registry *NameRegistry, engine *engine.Engine) string {
	n, err := connectCommand(argsText)
	val := ""
	if err != nil {
		val = err.Error()
		return val
	}
	err = registry.Replace(session.name, n, session)
	if err != nil {
		val = err.Error()
		return val
	}
	session.name = n

	if err := engine.Join(session.id, n); err != nil {
		return err.Error()
	}

	val = "OK connected"
	return val
}

func validCommandName(command string) bool {
	if command == "" {
		return false
	}
	for _, char := range command {
		if char < 'A' || char > 'Z' {
			return false
		}
	}
	return true
}

func hasControlCharacters(message string) bool {
	for _, char := range message {
		if unicode.IsControl(char) {
			return true
		}
	}
	return false
}

func logout(engine *engine.Engine, session *Session, manager *group.Manager, registry *NameRegistry) (string, error) {
	receiverID, err := manager.Disconnect(session.id)
	if err != nil {
		return "", err
	}
	str := fmt.Sprintf("EVT GROUP LEAVE %s", session.name)
	sendGroup(str, receiverID, registry)
	registry.Release(session.name)
	if err := engine.Leave(session.id); err != nil {
		log.Print(err.Error())
	}
	session.name = ""
	return "OK logged out", nil
}

func handleCommand(engine *engine.Engine, session *Session, registry *NameRegistry, command string, argsText string, manager *group.Manager) (string, bool) {
	if !validCommandName(command) {
		return protocol.ErrInvalidCommand.Error(), false
	}
	knownCommand := []string{"QUIT", "CONNECT", "LOOK", "MOVE", "CHAT", "WHO", "GROUP", "TAKE", "DROP",
		"INVENTORY", "TALK", "ATTACK", "STATUS", "QUEST", "QUESTS", "LOGOUT"}

	arguments := strings.Fields(argsText)

	val := ""
	leave := false

	if session.name == "" && command != "CONNECT" && command != "QUIT" && command != "" {
		if slices.Contains(knownCommand, command) {
			log.Printf("The %s command is only accessible when you are logged in.", command)
			val = protocol.ErrNotAuthenticated.Error()
		} else {
			val = protocol.ErrUnknownCommand.Error()
		}
	} else {
		switch command {
		case "QUIT":
			if len(arguments) == 0 {
				val = "OK bye"
				leave = true
			} else {
				val = protocol.ErrInvalidArguments.Error()
			}
		case "CONNECT":
			val = Connect(argsText, session, registry, engine)
		case "LOGOUT":
			if len(arguments) != 0 {
				val = protocol.ErrInvalidArguments.Error()
				break
			}
			res, err := logout(engine, session, manager, registry)
			if err != nil {
				val = err.Error()
				break
			}
			val = res
		case "LOOK":
			res, err := engine.Look(session.id)
			if err != nil {
				val = err.Error()
				break
			}
			val = fmt.Sprintf("OK %v", res)
		case "MOVE":
			val = protocol.ErrNotImplemented.Error()
		case "CHAT":
			val = handleChat(argsText, session, registry, manager)
		case "WHO":
			if len(arguments) == 0 {
				val = fmt.Sprintf("OK players=%d", registry.Count())
			} else {
				val = protocol.ErrInvalidArguments.Error()
			}
		case "GROUP":
			val = handleGroup(argsText, manager, session, registry)
		case "TAKE":
			err := engine.Take(session.id, argsText)
			if err != nil {
				val = err.Error()
			} else {
				val = fmt.Sprintf("OK taken=%v - %v", session.name, argsText)
			}
		case "DROP":
			err := engine.Drop(session.id, argsText)
			if err != nil {
				val = err.Error()
			} else {
				val = fmt.Sprintf("OK dropped=%v", argsText)
			}
		case "INVENTORY":
			res, err := engine.Inventory(session.id)
			if err != nil {
				val = err.Error()
			} else {
				val = fmt.Sprintf("OK %v", res)
			}
		case "TALK":
			val = "OK <dialogue>"
		case "ATTACK":
			val = "OK <combat-result>"
		case "STATUS":
			res, err := engine.Status(session.id)
			if err != nil {
				val = err.Error()
			} else {
				log.Print(val)
				val = fmt.Sprintf("OK %v", res)
			}
		case "QUEST":
			val = "OK <quest-data>"
		case "QUESTS":
			val = "OK <quest-list>"
		default:
			val = protocol.ErrUnknownCommand.Error()

		}
	}
	return val, leave
}
