package main

import "testing"

func TestOptionsHTTPDefaults(t *testing.T) {
	stdio := options{}
	if stdio.httpEnabled() {
		t.Fatal("stdio should stay default")
	}

	httpDefault := options{httpMode: true}
	if !httpDefault.httpEnabled() || httpDefault.listenPort() != 8765 {
		t.Fatalf("default HTTP port = %d", httpDefault.listenPort())
	}

	custom := options{port: 9000}
	if !custom.httpEnabled() || custom.listenPort() != 9000 {
		t.Fatalf("custom port = %d", custom.listenPort())
	}

	daemon := options{daemon: true}
	if !daemon.httpEnabled() || daemon.listenPort() != 8765 {
		t.Fatal("daemon should start HTTP on the default port")
	}

	child := options{daemonChild: true}
	if !child.httpEnabled() || child.listenPort() != 8765 {
		t.Fatal("daemon child should keep HTTP on the default port")
	}
}

func TestStripDaemonFlags(t *testing.T) {
	got := stripDaemonFlags([]string{"--http", "--daemon", "--port", "9000"})
	if len(got) != 3 || got[0] != "--http" || got[1] != "--port" || got[2] != "9000" {
		t.Fatalf("args=%v", got)
	}
}
