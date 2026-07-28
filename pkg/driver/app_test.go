package driver

import (
	"errors"
	"reflect"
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

func TestWindowsStartCmdline(t *testing.T) {
	got := windowsStartCmdline(`D:\Snow\snow_launcher.exe`, `D:\Snow`, nil)
	want := []string{"/C", "start", "", "/D", `D:\Snow`, `D:\Snow\snow_launcher.exe`}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("path+dir: got=%v want=%v", got, want)
	}
	got = windowsStartCmdline("notepad", "", []string{"a.txt"})
	want = []string{"/C", "start", "", "notepad", "a.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("name: got=%v want=%v", got, want)
	}
}
