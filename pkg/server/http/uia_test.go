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

func TestUIAHTTP(t *testing.T) {
	drv := &fake.Driver{
		UIAWindowsOut: []driver.UIAWindow{{
			HWND: 0x40128, Title: "迅雷", Class: "Chrome_WidgetWin_0", Process: "Thunder", Visible: true,
		}},
		UIAElementOut: driver.UIAElement{
			Name: "\uE65F 新建任务", ControlType: "Button", Patterns: []string{"Invoke"},
			Path: []int{0, 2}, RuntimeID: []int32{42, 7},
		},
	}
	srv := httpserver.New(config.Default(), drv)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/uia/windows?process=thunder&visible=true", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("windows status=%d body=%s", rec.Code, rec.Body.String())
	}
	var listed struct {
		Count   int                `json:"count"`
		Windows []driver.UIAWindow `json:"windows"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if listed.Count != 1 || listed.Windows[0].HWND != 0x40128 {
		t.Fatalf("windows %+v", listed)
	}
	if drv.UIALastQuery.Process != "thunder" || drv.UIALastQuery.Visible == nil || !*drv.UIALastQuery.Visible {
		t.Fatalf("query %+v", drv.UIALastQuery)
	}

	body := []byte(`{"hwnd":262440,"name":"新建任务","control":"Button","normalize":true}`)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/uia/invoke", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("invoke status=%d body=%s", rec.Code, rec.Body.String())
	}
	if drv.UIALastSelector.HWND != 262440 || drv.UIALastSelector.Name != "新建任务" || drv.UIALastSelector.Control != "Button" {
		t.Fatalf("selector %+v", drv.UIALastSelector)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/v1/uia/value", bytes.NewReader([]byte(`{"hwnd":1,"path":[0,2],"value":"https://example.com/a.zip"}`)))
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("value status=%d body=%s", rec.Code, rec.Body.String())
	}
	if drv.UIALastValue != "https://example.com/a.zip" || len(drv.UIALastSelector.Path) != 2 {
		t.Fatalf("set selector %+v value %q", drv.UIALastSelector, drv.UIALastValue)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/v1/uia/element", bytes.NewReader([]byte(`{"x":10,"y":20}`)))
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("element status=%d body=%s", rec.Code, rec.Body.String())
	}
	if drv.UIALastX != 10 || drv.UIALastY != 20 {
		t.Fatalf("point %d,%d", drv.UIALastX, drv.UIALastY)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/v1/windows?contains=edit", nil)
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("existing windows status=%d", rec.Code)
	}
}
