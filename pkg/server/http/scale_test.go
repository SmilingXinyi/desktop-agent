package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SmilingXinyi/desktop-agent/config"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver/fake"
	httpserver "github.com/SmilingXinyi/desktop-agent/pkg/server/http"
)

func TestScreenScaleAPI(t *testing.T) {
	srv := httpserver.New(config.Default(), &fake.Driver{})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/screen/scale", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Factor    float64 `json:"factor"`
		DPI       float64 `json:"dpi"`
		Coords    string  `json:"coords"`
		Awareness string  `json:"awareness"`
		DPIAware  bool    `json:"dpi_aware"`
		Platform  string  `json:"platform"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Factor <= 0 {
		t.Fatalf("factor=%v", body.Factor)
	}
	if body.Coords != "physical" {
		t.Fatalf("coords=%q", body.Coords)
	}
	if body.DPI != body.Factor*96 {
		t.Fatalf("dpi=%v factor=%v", body.DPI, body.Factor)
	}
	if body.Platform == "" {
		t.Fatal("platform empty")
	}
	if !body.DPIAware {
		t.Fatalf("dpi_aware=false awareness=%q", body.Awareness)
	}
}
