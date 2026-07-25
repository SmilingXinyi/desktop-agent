package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/SmilingXinyi/desktop-agent/config"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver/fake"
	httpserver "github.com/SmilingXinyi/desktop-agent/pkg/server/http"
)

func TestListWindowsAPI(t *testing.T) {
	drv := &fake.Driver{Windows: fake.SampleWindows()}
	srv := httpserver.New(config.Default(), drv)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/windows", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Count   int             `json:"count"`
		Windows []driver.Window `json:"windows"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Count != 2 || len(body.Windows) != 2 {
		t.Fatalf("unexpected body: %+v", body)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/windows?contains=edit", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Count != 1 || body.Windows[0].Title != "Editor" {
		t.Fatalf("filtered body: %+v", body)
	}
}
