package engine

import (
	"fmt"
	"testing"
)

func TestGoroutine(t *testing.T) {
	type result struct {
		n   int
		err error
	}

	reply := make(chan result, 1)

	e := NewEngine()
	e.actions <- func() {
		n, err := Print_test("This is a test\n")
		reply <- result{n, err}
	}
	res := <-reply
	if res.err != nil {
		t.Fatalf("Error while trying to print: %v\n", res.err)
	}
	fmt.Printf("Response from the go routine: %v\n", res)
}

func Print_test(s any) (n int, err error) {
	n, err = fmt.Printf("GoRoutine test : %v", s)
	return n, err
}
