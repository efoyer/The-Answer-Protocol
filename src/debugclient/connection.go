package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

// observeConnection lit l'accueil, identifie le joueur puis affiche les messages.
// Elle est le seul lecteur de cette connexion. Ses callbacks ne touchent pas
// directement les widgets : main les transmet à Fyne avec fyne.Do.
func observeConnection(conn net.Conn, name string, logLine func(string), identified func()) error {
	// Cette limite concerne seulement l'accueil et la réponse à CONNECT.
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return err
	}
	scanner := bufio.NewScanner(conn)
	readLine := func() (string, error) {
		if scanner.Scan() {
			line := scanner.Text()
			logLine("< " + line)
			return line, nil
		}
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}

	greeting, err := readLine()
	if err != nil {
		return err
	}
	if greeting != "OK hello proto=1" {
		return fmt.Errorf("accueil inattendu : %s", greeting)
	}
	command := "CONNECT " + name
	logLine("> " + command)
	if _, err := fmt.Fprintln(conn, command); err != nil {
		return err
	}

	for {
		line, err := readLine()
		if err != nil {
			return err
		}
		if strings.HasPrefix(line, "EVT ") {
			continue
		}
		if strings.HasPrefix(line, "ERR ") {
			return errors.New(line)
		}
		if line != "OK connected" {
			return fmt.Errorf("réponse inattendue : %s", line)
		}
		break
	}

	if err := conn.SetDeadline(time.Time{}); err != nil {
		return err
	}
	identified()
	// Continuer à afficher les événements tant que la connexion reste ouverte.
	for scanner.Scan() {
		logLine("< " + scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return io.EOF
}
