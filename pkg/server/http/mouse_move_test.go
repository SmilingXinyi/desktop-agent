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

func TestMouseMoveSmoothAPI(t *testing.T) {
	drv := &fake.Driver{}
	srv := httpserver.New(config.Default(), drv)

	body, _ := json.Marshal(map[string]any{"x": 10, "y": 20, "smooth": true})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/mouse/move", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(drv.Moves) != 1 || !drv.Moves[0].Smooth || drv.Moves[0].X != 10 || drv.Moves[0].Y != 20 {
		t.Fatalf("moves=%v", drv.Moves)
	}
}
