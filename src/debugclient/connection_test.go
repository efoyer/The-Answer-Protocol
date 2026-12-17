package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestObserveConnection(t *testing.T) {
	for _, accepted := range []bool{false, true} {
		t.Run(fmt.Sprintf("accepted=%t", accepted), func(t *testing.T) {
			server, client := net.Pipe()
			defer client.Close()
			serverResult := make(chan error, 1)
			identifiedDone := make(chan struct{})
			go func() {
				defer server.Close()
				if _, err := fmt.Fprintln(server, "OK hello proto=1"); err != nil {
					serverResult <- err
					return
				}
				command, err := bufio.NewReader(server).ReadString('\n')
				if err != nil || command != "CONNECT Alice\n" {
					serverResult <- fmt.Errorf("command=%q error=%v", command, err)
					return
				}
				if !accepted {
					_, err = fmt.Fprintln(server, "ERR 201 NAME_IN_USE")
				} else {
					_, err = fmt.Fprint(server, "EVT STATS players=2\nOK connected\n")
					if err == nil {
						select {
						case <-identifiedDone:
							_, err = fmt.Fprintln(server, "EVT GLOBAL CHAT Bob Bonjour")
						case <-time.After(5 * time.Second):
							err = fmt.Errorf("client did not finish identification")
						}
					}
				}
				serverResult <- err
			}()

			var lines []string
			isIdentified := false
			err := observeConnection(client, "Alice", connectionCallbacks{
				logLine: func(line string) { lines = append(lines, line) },
				identified: func() {
					isIdentified = true
					close(identifiedDone)
				},
			})
			if serverErr := <-serverResult; serverErr != nil {
				t.Fatal(serverErr)
			}
			if isIdentified != accepted {
				t.Fatalf("identified=%t, want %t", isIdentified, accepted)
			}
			want := []string{"< OK hello proto=1", "> CONNECT Alice"}
			if accepted {
				if err != io.EOF {
					t.Fatalf("expected end of stream, got %v", err)
				}
				want = append(want, "< EVT STATS players=2", "< OK connected", "< EVT GLOBAL CHAT Bob Bonjour")
			} else {
				if err == nil || !strings.Contains(err.Error(), "NAME_IN_USE") {
					t.Fatalf("expected name-in-use error, got %v", err)
				}
				want = append(want, "< ERR 201 NAME_IN_USE")
			}
			if !slices.Equal(lines, want) {
				t.Fatalf("got %q, want %q", lines, want)
			}
		})
	}
}

func TestObserveConnectionRejectsUnexpectedGreeting(t *testing.T) {
	server, client := net.Pipe()
	defer client.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer server.Close()
		fmt.Fprintln(server, "NOT TAP")
	}()
	err := observeConnection(client, "Alice", connectionCallbacks{
		logLine:    func(string) {},
		identified: func() { t.Error("Unexpected greeting must not identify the player") },
	})
	<-done
	if err == nil || !strings.Contains(err.Error(), "accueil inattendu") {
		t.Fatalf("expected invalid-greeting error, got %v", err)
	}
}

func TestCommandsAcrossLogoutAndReconnect(t *testing.T) {
	server, client := net.Pipe()
	defer client.Close()
	server.SetDeadline(time.Now().Add(5 * time.Second))
	serverResult := make(chan error, 1)
	go func() {
		defer server.Close()
		if _, err := fmt.Fprintln(server, "OK hello proto=1"); err != nil {
			serverResult <- err
			return
		}
		reader := bufio.NewReader(server)
		for _, step := range []struct{ command, reply string }{
			{"CONNECT Alice", "OK connected\n"},
			{"LOGOUT", "EVT GLOBAL CHAT Bob Bonjour\nOK logged out\n"},
			{"CONNECT Taken", "ERR 201 NAME_IN_USE\n"},
			{"CONNECT Bob", "EVT STATS players=2\nOK connected\n"},
			{"LOOK", "EVT GLOBAL CHAT Alice Salut\nOK {\"Room\":\"Village Square\",\"items\":{\"Frothy Ale\":1}}\n"},
			{"TAKE Frothy Ale", "OK taken=Bob - Frothy Ale\n"},
			{"INVENTORY", "OK {\"Frothy Ale\":1}\n"},
			{"DROP Frothy Ale", "OK dropped=Frothy Ale\n"},
			{"QUIT", "OK bye\n"},
		} {
			line, err := reader.ReadString('\n')
			if err != nil || line != step.command+"\n" {
				serverResult <- fmt.Errorf("command=%q error=%v, want %q", line, err, step.command)
				return
			}
			if _, err := fmt.Fprint(server, step.reply); err != nil {
				serverResult <- err
				return
			}
		}
		serverResult <- nil
	}()

	var logMu sync.Mutex
	var lines []string
	logLine := func(line string) {
		logMu.Lock()
		defer logMu.Unlock()
		lines = append(lines, line)
	}
	events := make(chan string, 4)
	chatEvents := make(chan string, 3)
	result := make(chan error, 1)
	go func() {
		result <- observeConnection(client, "Alice", connectionCallbacks{
			logLine:    logLine,
			identified: func() { events <- "identified" },
			loggedOut:  func() { events <- "logged out" },
			rejected:   func(err error) { events <- err.Error() },
			response:   func(line string) { events <- line },
			event:      func(line string) { chatEvents <- line },
		})
	}()
	waitEvent := func(want string) {
		t.Helper()
		select {
		case got := <-events:
			if got != want {
				t.Fatalf("event=%q, want %q", got, want)
			}
		case err := <-result:
			t.Fatalf("connection stopped before %q: %v", want, err)
		case <-time.After(5 * time.Second):
			t.Fatalf("waiting for %q timed out", want)
		}
	}
	waitEvent("identified")
	for _, step := range []struct{ command, event string }{
		{"LOGOUT", "logged out"},
		{"CONNECT Taken", "ERR 201 NAME_IN_USE"},
		{"CONNECT Bob", "identified"},
		{"LOOK", `OK {"Room":"Village Square","items":{"Frothy Ale":1}}`},
		{"TAKE Frothy Ale", "OK taken=Bob - Frothy Ale"},
		{"INVENTORY", `OK {"Frothy Ale":1}`},
		{"DROP Frothy Ale", "OK dropped=Frothy Ale"},
	} {
		if err := writeCommand(client, step.command, logLine); err != nil {
			t.Fatal(err)
		}
		waitEvent(step.event)
	}
	if err := writeCommand(client, "QUIT", logLine); err != nil {
		t.Fatal(err)
	}
	if err := <-result; err != nil {
		t.Fatalf("QUIT failed: %v", err)
	}
	if err := <-serverResult; err != nil {
		t.Fatal(err)
	}
	close(chatEvents)
	wantEvents := []string{"EVT GLOBAL CHAT Bob Bonjour", "EVT STATS players=2", "EVT GLOBAL CHAT Alice Salut"}
	var gotEvents []string
	for event := range chatEvents {
		gotEvents = append(gotEvents, event)
	}
	if !slices.Equal(gotEvents, wantEvents) {
		t.Errorf("events=%q, want %q", gotEvents, wantEvents)
	}
	logMu.Lock()
	defer logMu.Unlock()
	for _, want := range []string{
		"> LOGOUT", "< OK logged out", "> CONNECT Bob", "> QUIT", "< OK bye",
		"< EVT GLOBAL CHAT Bob Bonjour", "< EVT STATS players=2",
	} {
		if !slices.Contains(lines, want) {
			t.Errorf("missing log line %q in %q", want, lines)
		}
	}
}
