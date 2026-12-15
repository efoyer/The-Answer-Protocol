package network

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
	"tap/src/engine"
	"tap/src/group"
	"tap/src/protocol"
	"unicode/utf8"
)

//execute le programme avec `go run ./network`

// ajout d'un id pour fiabiliser les groups car une session peut changer de nom
// uint64 permet de mettre un nombre forcement positif ou nul et a une taille de 64bits
type Session struct {
	name    string
	conn    net.Conn
	writeMu sync.Mutex
	id      uint64
}

func Run(engine *engine.Engine) { // Point d’entrée du programme.
	var i uint64 = 0
	ln, err := net.Listen("tcp", ":8080") // Ouvre l’écoute TCP sur le port 8080.
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close() // Ferme l’écoute quand main se termine.
	//on envoie l'adresse car contient un mutex
	nameRegistry := &NameRegistry{
		names: make(map[string]*Session),
	}
	manager := group.NewManager(engine, 1)
	for { // Répète sans limite pour accepter de nouveaux clients.
		// Attend un client et récupère sa connexion.
		conn, err := ln.Accept()
		if err != nil {
			log.Fatal(protocol.ErrConnectionFailed.Error())
		}
		i += 1
		go handleConnection(engine, conn, nameRegistry, i, manager)
	}
}

func handleConnection(engine *engine.Engine, c net.Conn, registry *NameRegistry, i uint64, manager *group.Manager) {
	defer c.Close()
	scan := bufio.NewScanner(c)
	scan.Buffer(make([]byte, 512), 2048)
	scan.Split(splitTAPLines)

	session := &Session{conn: c, id: i}
	err := session.Send("OK hello proto=1")
	if err != nil {
		log.Print(err)
		return
	}

	defer func() {
		if session.name != "" {
			registry.Release(session.name)
			engine.Leave(session.id)
		}
		receiverID, err := manager.Disconnect(session.id)
		if err != nil {
			log.Print(err.Error())
		}
		str := fmt.Sprintf("EVT GROUP LEAVE %s", session.name)
		_, err = sendGroup(str, receiverID, registry)

		if err != nil {
			log.Print(err.Error())
			return
		}
	}()

	for scan.Scan() {
		ln := scan.Text()
		if len(ln) > 1024 {
			log.Print(protocol.ErrMessageTooLong.Error())
			return
		}
		if !utf8.ValidString(ln) {
			log.Print(protocol.ErrInvalidUTF8.Error())
			return
		}
		if hasControlCharacters(ln) {
			log.Print(protocol.ErrControlCharactersNotAllowed.Error())
			return
		}
		if strings.TrimSpace(ln) == "" {
			continue
		}
		command, argsText := parseCommand(ln)

		response, leave := handleCommand(engine, session, registry, command, argsText, manager)

		err = session.Send(response)
		if err != nil {
			fmt.Println("Erreur: ", err)
			return
		}
		fmt.Printf("key=%q | value=%q | name=%q\n", command, argsText, session.name)
		if leave {
			return
		}
	}
	err = scan.Err()
	if err != nil {
		fmt.Println("Erreur: ", err)
		return
	}
}

func splitTAPLines(data []byte, atEOF bool) (int, []byte, error) {
	if atEOF && len(data) > 0 && bytes.IndexByte(data, '\n') == -1 {
		return 0, nil, fmt.Errorf("(splitTAPLines error) missing end of line")
	} else {
		return bufio.ScanLines(data, atEOF)
	}
}
