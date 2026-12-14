package main

import (
	"strconv"
	"strings"
	"tap/src/protocol"
)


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