package main

import (
	"net"
	"bufio"
	"fmt"
)

type Network struct {
	conn	net.Conn
	scanner	*bufio.Scanner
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

    return "", n.scanner.Err()
}

func (n *Network) SendCommand(command string) error {
	_, err := fmt.Fprintln(n.conn, command)
	return err
}
