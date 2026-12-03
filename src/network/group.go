package main

import (
	"slices"
	"strings"
	"fmt"
)

var lstCommand = []string{"CREATE", "INVITE", "JOIN", "LEAVE"}

func parseGroupArgs(argsText string) (string, string, error){
	subCommand, args, _ := strings.Cut(argsText, " ")
	argsFields := strings.Fields(args)
	if len(argsFields) > 1{
		return "", "", ErrTooArguments
	}
	subCommand = strings.ToUpper(subCommand)
	if !slices.Contains(lstCommand, subCommand){
		return "", "", ErrInvalidCommand
	}
	if (subCommand == "CREATE" || subCommand == "LEAVE") && strings.TrimSpace(args) != ""{
		return "", "", ErrInvalidArguments
	}
	if (subCommand == "INVITE" || subCommand == "JOIN") && strings.TrimSpace(args) == "" {
		return "", "", ErrInvalidArguments
	}
	return subCommand, strings.TrimSpace(args), nil
}

func handleGroup(argsText string) string {
	subCommand, args, err := parseGroupArgs(argsText)
	if err != nil {return err.Error()}
	fmt.Printf("GROUP command :\n   sub-command : %s \n   args : %s\n", subCommand, args)
	return ErrNotImplemented.Error()
}