package engine

import (
	"fmt"
	"tap/src/config"
	"testing"
)

func TestGoroutine(t *testing.T) {
	type result struct {
		n   int
		err error
	}

	reply := make(chan result, 1)

	cfg, err := config.LoadConfig("../../config.yaml")
	cfg, err = config.ParseConfig(cfg)
	if err != nil {
		t.Fatalf("Something went wrong loading the config: %v", err)
	}

	e := NewEngine(cfg)
	for loc := range cfg.World.Locations {
		e.actions <- func() {
			n, err := Print_test(loc)
			reply <- result{n, err}
		}
		res := <-reply
		if res.err != nil {
			t.Fatalf("Error while trying to print: %v\n", res.err)
		}
		fmt.Printf("Response from the go routine:\n\t-written bytes: %v\n\t-errors: %v\n", res.n, res.err)
	}
}

func TestAddPlayer(t *testing.T) {
	type result struct {
		n   int
		err error
	}

	reply := make(chan result, 1)

	cfg, err := config.LoadConfig("../../config.yaml")
	cfg, err = config.ParseConfig(cfg)
	if err != nil {
		t.Fatalf("Something went wrong loading the config: %v", err)
	}

	fmt.Print("Adding player `Alice` (uuid: 1):\n")

	e := NewEngine(cfg)
	e.actions <- func() {
		err := e.join(1, "Alice")
		reply <- result{0, err}
	}
	res := <-reply
	if res.err != nil {
		t.Fatalf("Join failed: %v", res.err)
	}
	for p_id, p := range e.players {
		fmt.Printf("uuid: %v\nName: %v\n", p_id, p.Name)
	}

	fmt.Print("Adding player `Renamed Alice` on the same uuid (uuid: 1):\n")
	e.actions <- func() {
		err := e.join(1, "Renamed Alice")
		reply <- result{0, err}
	}
	res = <-reply
	if res.err != nil {
		t.Fatalf("Join failed: %v", res.err)
	}
	for p_id, p := range e.players {
		fmt.Printf("uuid: %v\nName: %v\n", p_id, p.Name)
	}
}

func TestRemovePlayer(t *testing.T) {
	type result struct {
		n   int
		err error
	}

	reply := make(chan result, 1)

	cfg, err := config.LoadConfig("../../config.yaml")
	cfg, err = config.ParseConfig(cfg)

	if err != nil {
		t.Fatalf("Something went wrong loading the config: %v", err)
	}

	fmt.Print("Removing player `Alice` (uuid: 1):\n")

	e := NewEngine(cfg)
	e.actions <- func() {
		err := e.join(1, "Alice")
		reply <- result{0, err}
	}
	res := <-reply
	e.actions <- func() {
		err := e.leave(1)
		reply <- result{0, err}
	}
	res = <-reply
	if res.err != nil {
		t.Fatalf("Leave Failed: %v", res.err)
	}
	fmt.Print("Removing Nonexisting player:\n")
	e.actions <- func() {
		err := e.leave(1)
		reply <- result{0, err}
	}
	res = <-reply
	if res.err == nil {
		t.Fatalf("Leave Failed: %v", res.err)
	}
}

func Print_test(s any) (n int, err error) {
	n, err = fmt.Printf("GoRoutine test : %v\n", s)
	return n, err
}
