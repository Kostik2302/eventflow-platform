package api

import (
	"strings"
	"testing"
)

func TestNewID(t *testing.T) {
	first, err := newID()
	if err != nil {
		t.Fatal(err)
	}
	second, err := newID()
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 36 || len(strings.Split(first, "-")) != 5 {
		t.Fatalf("invalid UUID format: %s", first)
	}
	if first == second {
		t.Fatal("generated IDs must be unique")
	}
}
