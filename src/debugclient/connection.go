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

// Le réseau transmet ses résultats au GUI sans modifier les widgets lui-même.
type connectionCallbacks struct {
	logLine    func(string)
	identified func()
	loggedOut  func()
	rejected   func(error)
	response   func(string)
	event      func(string)
}

// observeConnection lit l'accueil, identifie le joueur puis affiche les messages.
// Elle est le seul lecteur de cette connexion. Ses callbacks ne touchent pas
// directement les widgets : main les transmet à Fyne avec fyne.Do.
func observeConnection(conn net.Conn, name string, callbacks connectionCallbacks) error {
	// Cette limite concerne seulement l'accueil et la réponse à CONNECT.
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return err
	}
	scanner := bufio.NewScanner(conn)
	readLine := func() (string, error) {
		if scanner.Scan() {
			line := scanner.Text()
			callbacks.logLine("< " + line)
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
	if err := writeCommand(conn, "CONNECT "+name, callbacks.logLine); err != nil {
		return err
	}

	for {
		line, err := readLine()
		if err != nil {
			return err
		}
		if strings.HasPrefix(line, "EVT ") {
			if callbacks.event != nil {
				callbacks.event(line)
			}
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
	callbacks.identified()
	for scanner.Scan() {
		line := scanner.Text()
		callbacks.logLine("< " + line)
		if strings.HasPrefix(line, "EVT ") {
			if callbacks.event != nil {
				callbacks.event(line)
			}
			continue
		}
		conn.SetReadDeadline(time.Time{})
		switch {
		case line == "OK connected":
			callbacks.identified()
		case line == "OK logged out":
			callbacks.loggedOut()
		case line == "OK bye":
			return nil
		case strings.HasPrefix(line, "ERR "):
			callbacks.rejected(errors.New(line))
		default:
			if callbacks.response != nil {
				callbacks.response(line)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return io.EOF
}

// Les boutons envoient les commandes ; observeConnection reste le seul lecteur.
func writeCommand(conn net.Conn, command string, logLine func(string)) error {
	if err := conn.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
		return err
	}
	if logLine != nil {
		logLine("> " + command)
	}
	_, err := fmt.Fprintln(conn, command)
	return err
}
