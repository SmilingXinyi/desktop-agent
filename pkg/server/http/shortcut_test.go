package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SmilingXinyi/desktop-agent/config"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver/fake"
	httpserver "github.com/SmilingXinyi/desktop-agent/pkg/server/http"
)

func TestKeyboardShortcutAPI(t *testing.T) {
	drv := &fake.Driver{}
	srv := httpserver.New(config.Default(), drv)

	body, _ := json.Marshal(map[string]any{"keys": "ctrl+shift+s"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/keyboard/shortcut", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out struct {
		OK        bool     `json:"ok"`
		Key       string   `json:"key"`
		Modifiers []string `json:"modifiers"`
		Keys      string   `json:"keys"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if !out.OK || out.Key != "s" || out.Keys != "ctrl+shift+s" {
		t.Fatalf("out=%+v", out)
	}
	if len(out.Modifiers) != 2 || out.Modifiers[0] != "ctrl" || out.Modifiers[1] != "shift" {
		t.Fatalf("modifiers=%v", out.Modifiers)
	}
	if len(drv.Tapped) != 1 || drv.Tapped[0] != "s+ctrl+shift" {
		t.Fatalf("tapped=%v", drv.Tapped)
	}
}
