package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadDefaultsWhenMissing(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), "missing.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.HTTPAddr != ":8080" {
		t.Fatalf("http addr = %s", cfg.Server.HTTPAddr)
	}
	if cfg.Capture.StreamInterval != 200*time.Millisecond {
		t.Fatalf("interval = %s", cfg.Capture.StreamInterval)
	}
}

func TestLoadYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cfg.yaml")
	content := []byte("server:\n  http_addr: \":18080\"\nsecurity:\n  token: secret\n")
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.HTTPAddr != ":18080" {
		t.Fatalf("http addr = %s", cfg.Server.HTTPAddr)
	}
	if cfg.Security.Token != "secret" {
		t.Fatalf("token = %s", cfg.Security.Token)
	}
}
