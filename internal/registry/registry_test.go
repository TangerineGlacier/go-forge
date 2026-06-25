package registry

import (
	"errors"
	"testing"
)

func TestList(t *testing.T) {
	list := List()
	if len(list) < 2 {
		t.Fatalf("List() = %d blueprints, want at least 2", len(list))
	}
}

func TestGet(t *testing.T) {
	bp, err := Get("go-tui")
	if err != nil {
		t.Fatalf("Get(go-tui) error: %v", err)
	}
	if bp.ID != "go-tui" {
		t.Fatalf("Get(go-tui).ID = %q, want go-tui", bp.ID)
	}
	if bp.Name != "Go TUI App" {
		t.Fatalf("Get(go-tui).Name = %q, want Go TUI App", bp.Name)
	}
}

func TestGetUnknownID(t *testing.T) {
	_, err := Get("does-not-exist")
	if err == nil {
		t.Fatal("Get(unknown) expected error, got nil")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get(unknown) error = %v, want ErrNotFound", err)
	}
}
