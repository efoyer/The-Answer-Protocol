package main

import (
	"bufio"
	"bytes"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
	"unicode/utf8"
)

//execute le programme avec `go run ./network`

type Session struct {
	name string
	conn net.Conn
	writeMu sync.Mutex
}


func main(){ // Point d’entrée du programme.
	ln, err := net.Listen("tcp", ":8080") // Ouvre l’écoute TCP sur le port 8080.
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close() // Ferme l’écoute quand main se termine.
	//on envoie l'adresse car contient un mutex
	nameRegistry := &NameRegistry{
		names: make(map[string]*Session),
	}
	for { // Répète sans limite pour accepter de nouveaux clients.
		// Attend un client et récupère sa connexion.
		conn, err := ln.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go handleConnection(conn, nameRegistry)
	}
}

func handleConnection(c net.Conn, registry *NameRegistry) {
	defer c.Close()
	scan := bufio.NewScanner(c)
	scan.Buffer(make([]byte, 512), 2048)
	scan.Split(splitTAPLines)
	
	session := &Session{conn: c}
	err := session.Send("OK hello proto=1")
	if err != nil {
		log.Print(err)
		return
	}
	
	// Assure le netoyage du registre a la fin du traitement du client
	defer func(){
		if session.name != ""{
			registry.Release(session.name)
		}
	}()

	for scan.Scan(){
		ln := scan.Text()
		if len(ln) > 1024{
			log.Print(&ProtocolError{
				code: 2,
				message: "MESSAGE_TOO_LONG",
			})
			return
		}
		if !utf8.ValidString(ln){
			log.Print(&ProtocolError{
				code: 3,
				message: "INVALID_UTF8",
			})
			return
		}
		if hasControlCharacters(ln){
			log.Print(&ProtocolError{
				code: 4,
				message: "CONTROL_CHARACTERS_NOT_ALLOWED",
			})
			return
		}
		if strings.TrimSpace(ln) == ""{continue}
		command, argsText := parseCommand(ln)

		response, leave := handleCommand(session, registry, command, argsText)

		err = session.Send(response)
		if err != nil {
			fmt.Println("Erreur: ", err)
			return
		}
		fmt.Printf("key=%q | value=%q | name=%q\n", command, argsText, session.name)
		if leave {return}
	}
	err = scan.Err()
	if err != nil {
		fmt.Println("Erreur: ", err)
		return
	}
}

func splitTAPLines(data []byte, atEOF bool) (int, []byte, error) {
	if atEOF && len(data) > 0 && bytes.IndexByte(data, '\n') == -1{
		return 0, nil, fmt.Errorf("(splitTAPLines error) missing end of line")
	}else{
		return bufio.ScanLines(data, atEOF)
	}
}