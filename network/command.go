package main

import (
	"strings"
	"fmt"
)

func parseCommand(line string) (string, string){
	command, other, _ := strings.Cut(line, " ")
	command = strings.ToUpper(command)
	return command, other
}


func connectCommand(name string) (string, error) {
	word := strings.Fields(name)
	if len(word) > 1 {
		return "", fmt.Errorf("There are too many arguments")
	} else if len(word) == 0{
		return "", fmt.Errorf("Empty name")
	} else {
		return word[0], nil
	}
}