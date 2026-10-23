//go:build !windows

package uia

import (
	"errors"
	"testing"
)

func TestUnsupportedPlatform(t *testing.T) {
	if _, err := New(); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("New: %v", err)
	}
	if _, err := FindWindows(WindowFilter{}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("FindWindows: %v", err)
	}
	if _, err := ChildWindows(1); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("ChildWindows: %v", err)
	}
	if _, err := DescribeWindow(1); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("DescribeWindow: %v", err)
	}
	if _, _, err := InteractiveSession(); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("InteractiveSession: %v", err)
	}
	PrepareConsole()
	c, err := New()
	if err == nil || c != nil {
		t.Fatal("New returned a client")
	}
	var client Client
	if err := client.Close(); err != nil {
		t.Fatal(err)
	}
	var el Element
	if _, err := el.Name(); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Name: %v", err)
	}
	if err := el.Invoke(); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("Invoke: %v", err)
	}
	if err := el.SetValue("x"); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("SetValue: %v", err)
	}
}
