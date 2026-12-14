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
	if err != nil {
		t.Fatalf("Something went wrong loading the config: %v", err)
	}

	e := NewEngine(cfg)
	e.actions <- func() {
		n, err := Print_test(cfg.World.Locations)
		reply <- result{n, err}
	}
	res := <-reply
	if res.err != nil {
		t.Fatalf("Error while trying to print: %v\n", res.err)
	}
	fmt.Printf("Response from the go routine:\n\t-written bytes: %v\n\t-errors: %v\n", res.n, res.err)
}

func Print_test(s any) (n int, err error) {
	n, err = fmt.Printf("GoRoutine test : %v\n", s)
	return n, err
}
