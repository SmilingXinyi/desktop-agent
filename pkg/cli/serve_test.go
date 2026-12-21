package cli

import "testing"

func TestListenAddrIsLoopback(t *testing.T) {
	cases := []struct {
		addr string
		want bool
	}{
		{":8080", false},
		{"0.0.0.0:8080", false},
		{"[::]:9090", false},
		{"192.168.1.10:8080", false},
		{"127.0.0.1:8080", true},
		{"localhost:8080", true},
		{"[::1]:9090", true},
		{"not-an-address", false},
	}
	for _, tc := range cases {
		if got := listenAddrIsLoopback(tc.addr); got != tc.want {
			t.Errorf("listenAddrIsLoopback(%q)=%v want %v", tc.addr, got, tc.want)
		}
	}
}

func TestUnauthenticatedListenWarning(t *testing.T) {
	if msg := unauthenticatedListenWarning("secret", ":8080", ":9090"); msg != "" {
		t.Fatalf("token set should not warn: %s", msg)
	}
	if msg := unauthenticatedListenWarning("", "127.0.0.1:8080", "127.0.0.1:9090"); msg != "" {
		t.Fatalf("loopback without token should not warn: %s", msg)
	}
	if msg := unauthenticatedListenWarning("", ":8080", ":9090"); msg == "" {
		t.Fatal("default all-interfaces listen without token should warn")
	}
	if msg := unauthenticatedListenWarning("", "127.0.0.1:8080", ":9090"); msg == "" {
		t.Fatal("non-loopback gRPC without token should warn")
	}
}
