package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"slices"
	"strings"
	"testing"
)

func TestObserveConnection(t *testing.T) {
	for _, accepted := range []bool{false, true} {
		t.Run(fmt.Sprintf("accepted=%t", accepted), func(t *testing.T) {
			server, client := net.Pipe()
			defer client.Close()
			serverResult := make(chan error, 1)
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
					_, err = fmt.Fprint(server, "EVT STATS players=2\nOK connected\nEVT GLOBAL CHAT Bob Bonjour\n")
				}
				serverResult <- err
			}()

			var lines []string
			isIdentified := false
			err := observeConnection(client, "Alice", func(line string) {
				lines = append(lines, line)
			}, func() { isIdentified = true })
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
	err := observeConnection(client, "Alice", func(string) {}, func() {
		t.Error("Unexpected greeting must not identify the player")
	})
	<-done
	if err == nil || !strings.Contains(err.Error(), "accueil inattendu") {
		t.Fatalf("expected invalid-greeting error, got %v", err)
	}
}
