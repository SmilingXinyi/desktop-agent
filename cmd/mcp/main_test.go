package main

import (
	"reflect"
	"testing"
)

func TestNormalizeArgs(t *testing.T) {
	got := normalizeArgs([]string{"--remote http://10.0.0.2:8080", "--token secret"})
	want := []string{"--remote", "http://10.0.0.2:8080", "--token", "secret"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v want %#v", got, want)
	}
	got = normalizeArgs([]string{"--remote", "http://10.0.0.2:8080", "--token", "secret"})
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("passthrough got %#v", got)
	}
}
