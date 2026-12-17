package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
	"tap/src/protocol"
	"tap/src/engine"
	"sync"
	"encoding/json"
)

type Network struct {
	conn	net.Conn
	scanner	*bufio.Scanner
	connected bool
	eventChannel  chan string
	responseChannel  chan string
	journalChannel chan string
	mu sync.Mutex
}

func newNetwork(conn net.Conn) *Network {
	return &Network{
		conn: conn,
		scanner: bufio.NewScanner(conn),
		eventChannel: make(chan string),
		responseChannel: make(chan string),
		journalChannel: make(chan string),
	}
}
		
func (network *Network) checkCommand(response string) error{
	line, err := network.waitResponse()
	if err != nil {return err}

	if line == response {return nil}
	return protocol.ErrInternalError
}

//retourne la ligne ou l'erreur
func (network *Network) waitResponse() (string, error){
	line, open := <- network.responseChannel
	if !open{return "", io.EOF}
	if strings.HasPrefix(line, "ERR "){
		protocolError, err := protocol.GetError(line)
		if err != nil {return line, err}
		return line, protocolError
	}
	return line, nil
}

func (network *Network) readServer() error{
	defer func(){
		close(network.eventChannel)
		close(network.responseChannel)
		close(network.journalChannel)
	}()
	for{
		line, err := network.readMessage()
		if err != nil {
			return err
		}
		network.journalChannel <- line
		if strings.HasPrefix(line, "OK ") || strings.HasPrefix(line, "ERR ") || line == "OK" {
			network.responseChannel <- line
		} else if strings.HasPrefix(line, "EVT "){
			network.eventChannel <- line
		} else {
			continue
		}
	}
}

func (network *Network) GetEvent() <-chan string {return network.eventChannel}
func (network *Network) GetJournal() <-chan string {return network.journalChannel}
func (network *Network) AddToJournal(err error)  {network.journalChannel <- err.Error()}


func (network *Network) SendChat(message string) error{
	scope := "GLOBAL"
	if strings.HasPrefix(message, "/group ") {
		scope = "GROUP"
		message = strings.TrimPrefix(message, "/group ")
	}
	if strings.TrimSpace(message) == "" {return protocol.ErrEmptyValue}
	command := fmt.Sprintf("CHAT %s %s", scope, message)
	if len(command) > 1024{return protocol.ErrMessageTooLong}
	network.mu.Lock()
	defer network.mu.Unlock()
	err := network.SendCommand(command)
	if err != nil {return err}
	err = network.checkCommand("OK")
	if err != nil {return err}
	return nil
}

func (network *Network) ConnectPlayer(name string) error {
	network.mu.Lock()
	defer network.mu.Unlock()
	nameField := strings.Fields(name)
	if len(nameField) > 1 {return protocol.ErrTooArguments}
	if len(nameField) < 1 {return protocol.ErrEmptyValue}
	command := fmt.Sprintf("CONNECT %s", nameField[0])
	err := network.SendCommand(command)
	if err != nil {return err}
	return network.checkCommand("OK connected")
}

func (network *Network) Disconnect() error {
	network.mu.Lock()
	defer network.mu.Unlock()
	defer network.conn.Close()
	command := "QUIT"
	err := network.SendCommand(command)
	if err != nil {return err}

	return network.checkCommand("OK bye")
}

func (network *Network) DisconnectPlayer() error {
	network.mu.Lock()
	defer network.mu.Unlock()
	command := "LOGOUT"
	err := network.SendCommand(command)
	if err != nil {return err}
	return network.checkCommand("OK logged out")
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

func (n *Network) Look() (*engine.LookView, error){
	n.mu.Lock()
	defer n.mu.Unlock()

	err := n.SendCommand("LOOK")
	if err != nil {return nil, err}

	response, err := n.waitResponse()
	if err != nil {return nil, err}

	if !strings.HasPrefix(response, "OK ") {return nil, protocol.ErrInvalidResponse}
	
	response = strings.TrimPrefix(response, "OK ")

	lookResult := &engine.LookView{}
	err = json.Unmarshal([]byte(response), lookResult)
	if err != nil {return nil, err}

	if lookResult.Room == ""{return nil, protocol.ErrInvalidResponse}
	return lookResult, nil

}

func (n *Network) Take(name string) error{
	n.mu.Lock()
	defer n.mu.Unlock()

	if name == "" {return protocol.ErrEmptyValue}

	err := n.SendCommand("TAKE " + name)
	if err != nil {return err}

	response, err := n.waitResponse()
	if err != nil {return err}

	if !strings.HasPrefix(response, "OK taken=") {return protocol.ErrInvalidResponse}
	return nil
}

func (n *Network) Drop(name string) error{
	n.mu.Lock()
	defer n.mu.Unlock()

	if name == "" {return protocol.ErrEmptyValue}

	err := n.SendCommand("DROP " + name)
	if err != nil {return err}

	response, err := n.waitResponse()
	if err != nil {return err}

	if !strings.HasPrefix(response, "OK dropped=") {return protocol.ErrInvalidResponse}
	return nil
}


func (n *Network) Inventory() (map[string]uint64, error){
	n.mu.Lock()
	defer n.mu.Unlock()

	err := n.SendCommand("INVENTORY")
	if err != nil {return nil, err}

	response, err := n.waitResponse()
	if err != nil {return nil, err}

	if !strings.HasPrefix(response, "OK ") {return nil, protocol.ErrInvalidResponse}
	
	response = strings.TrimPrefix(response, "OK ")

	inventoryResult := map[string]uint64{}
	err = json.Unmarshal([]byte(response), &inventoryResult)
	if err != nil {return nil, err}

	return inventoryResult, nil

}