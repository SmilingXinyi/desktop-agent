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

func TestOpenAppAPI(t *testing.T) {
	drv := &fake.Driver{}
	srv := httpserver.New(config.Default(), drv)

	body, _ := json.Marshal(map[string]any{"name": "notepad"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/apps/open", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out struct {
		OK     bool   `json:"ok"`
		Target string `json:"target"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if !out.OK || out.Target != "notepad" {
		t.Fatalf("out=%+v", out)
	}
	if len(drv.Opened) != 1 || drv.Opened[0].Name != "notepad" {
		t.Fatalf("opened=%v", drv.Opened)
	}

	// Reject multiple targets
	body, _ = json.Marshal(map[string]any{"name": "a", "uri": "https://x"})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/apps/open", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code == http.StatusOK {
		t.Fatalf("expected error for multi target, body=%s", rec.Body.String())
	}
}
