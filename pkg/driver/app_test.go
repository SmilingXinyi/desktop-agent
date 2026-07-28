package driver

import (
	"errors"
	"testing"
)

func TestOpenAppOptionsValidate(t *testing.T) {
	if err := (OpenAppOptions{}).Validate(); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("empty: %v", err)
	}
	if err := (OpenAppOptions{Name: "a", Path: "b"}).Validate(); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("multi: %v", err)
	}
	if err := (OpenAppOptions{Name: "notepad"}).Validate(); err != nil {
		t.Fatal(err)
	}
	if (OpenAppOptions{URI: "https://example.com"}).Target() != "https://example.com" {
		t.Fatal("target")
	}
}
