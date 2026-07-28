package driver

import (
	"errors"
	"testing"
)

func TestParseShortcut(t *testing.T) {
	tests := []struct {
		in      string
		key     string
		mods    []string
		wantErr bool
	}{
		{in: "ctrl+c", key: "c", mods: []string{"ctrl"}},
		{in: "CTRL+Shift+S", key: "s", mods: []string{"ctrl", "shift"}},
		{in: "cmd+shift+s", key: "s", mods: []string{"cmd", "shift"}},
		{in: "win+r", key: "r", mods: []string{"cmd"}},
		{in: "control+alt+delete", key: "delete", mods: []string{"ctrl", "alt"}},
		{in: "enter", key: "enter"},
		{in: "ctrl shift s", key: "s", mods: []string{"ctrl", "shift"}},
		{in: "shift", key: "shift"},
		{in: "", wantErr: true},
		{in: "ctrl+alt", wantErr: true},
		{in: "foo+bar+c", wantErr: true},
	}
	for _, tc := range tests {
		key, mods, err := ParseShortcut(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("%q: want error", tc.in)
			}
			if !errors.Is(err, ErrInvalidArgument) {
				t.Fatalf("%q: err=%v", tc.in, err)
			}
			continue
		}
		if err != nil {
			t.Fatalf("%q: %v", tc.in, err)
		}
		if key != tc.key {
			t.Fatalf("%q: key=%q want %q", tc.in, key, tc.key)
		}
		if len(mods) != len(tc.mods) {
			t.Fatalf("%q: mods=%v want %v", tc.in, mods, tc.mods)
		}
		for i := range mods {
			if mods[i] != tc.mods[i] {
				t.Fatalf("%q: mods=%v want %v", tc.in, mods, tc.mods)
			}
		}
	}
}
