package http_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SmilingXinyi/desktop-agent/config"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver/fake"
	httpserver "github.com/SmilingXinyi/desktop-agent/pkg/server/http"
)

func TestExecAPI(t *testing.T) {
	drv := &fake.Driver{
		ExecResult: driver.ExecResult{OK: true, ExitCode: 0, Stdout: "hi\n"},
	}
	srv := httpserver.New(config.Default(), drv)

	body, _ := json.Marshal(map[string]any{"shell": "echo hi"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/system/exec", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var out driver.ExecResult
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if !out.OK || out.Stdout != "hi\n" {
		t.Fatalf("out=%+v", out)
	}
	if len(drv.Execs) != 1 || drv.Execs[0].Shell != "echo hi" {
		t.Fatalf("execs=%v", drv.Execs)
	}

	body, _ = json.Marshal(map[string]any{
		"command": "shutdown",
		"args":    []string{"/s", "/t", "0"},
		"detach":  true,
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/system/exec", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("detach status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(drv.Execs) != 2 || !drv.Execs[1].Detach || drv.Execs[1].Command != "shutdown" {
		t.Fatalf("execs=%v", drv.Execs)
	}

	body, _ = json.Marshal(map[string]any{"command": "x", "shell": "y"})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/system/exec", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code == http.StatusOK {
		t.Fatalf("expected validation error, body=%s", rec.Body.String())
	}
}
