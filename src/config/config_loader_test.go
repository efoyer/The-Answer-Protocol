package config

import (
	"fmt"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	test, err := LoadConfig("../../config.yaml")
	if err != nil {
		t.Fatalf("LoadConfig(''): FAIL -> %s", err)
	}
	parse, err := ParseConfig(test)
	if err != nil {
		t.Fatalf("ParseConfig('%v'): FAIL -> %s", parse, err)
	}
	fmt.Printf("Valid test: %v", *test)
}

func TestNoPathLoadConfig(t *testing.T) {
	_, err := LoadConfig("")
	if err == nil {
		t.Fatalf("LoadConfig(''): FAIL -> Empty path should return an Error")
	}
	fmt.Printf("Valid test: %v", err)
}

func TestInvalidPathLoadConfig(t *testing.T) {
	_, err := LoadConfig("././config.yaml")
	if err == nil {
		t.Fatalf("LoadConfig(''): FAIL -> Wrong path should return an Error")
	}
	fmt.Printf("Valid test: %v", err)
}
