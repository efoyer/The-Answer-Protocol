package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
	"tap/src/protocol"
)

type Network struct {
	conn	net.Conn
	scanner	*bufio.Scanner
	connected bool
}


func (network *Network) checkCommand(response string) error{
	for{
		line, err := network.readMessage()

		if err != nil {return err}
		if line == response {return nil}

		if strings.HasPrefix(line, "EVT "){
			fmt.Print(line)
			continue
		} else if strings.HasPrefix(line, "ERR "){
		if line == "OK connected" {
			network.connected = true
			fmt.Println("CONNECTED =", network.connected)
			return nil
		}else if strings.HasPrefix(line, "ERR "){
			protocolError, err := protocol.GetError(line)
			if err != nil {return err}
			return protocolError
		} else {
			return protocol.ErrInternalError
			}
		}
	}
}

func (network *Network) ConnectPlayer(name string) error {
	nameField := strings.Fields(name)
	if len(nameField) > 1 {return protocol.ErrTooArguments}
	if len(nameField) < 1 {return protocol.ErrEmptyValue}
	command := fmt.Sprintf("CONNECT %s", nameField[0])
	err := network.SendCommand(command)
	if err != nil {return err}
	return network.checkCommand("OK connected")
}

func (network *Network) Disconnect() error {
	defer network.conn.Close()

	command := "QUIT"
	err := network.SendCommand(command)
	if err != nil {return err}

	return network.checkCommand("OK bye")
}

func (network *Network) DisconnectPlayer() error {
	command := "LOGOUT"
	err := network.SendCommand(command)
	if err != nil {return err}
	return network.checkCommand("OK logged out")
}


func newNetwork(conn net.Conn) *Network {
	return &Network{
		conn: conn,
		scanner: bufio.NewScanner(conn),
	}
}

func connectToServer() (net.Conn, error) {
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		return nil, err
	}
	return conn, nil
}

func (n *Network) readMessage() (string, error) {
    if n.scanner.Scan() {
        return n.scanner.Text(), nil
    }
	if n.scanner.Err() != nil {return "", n.scanner.Err()}
    return "", io.EOF
}

func (n *Network) SendCommand(command string) error {
	_, err := fmt.Fprintln(n.conn, command)
	return err
}
