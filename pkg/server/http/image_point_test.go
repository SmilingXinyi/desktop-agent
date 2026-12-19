package http_test

import (
	"bytes"
	"encoding/json"
	"image"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/SmilingXinyi/desktop-agent/config"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver/fake"
	"github.com/SmilingXinyi/desktop-agent/pkg/pointer"
	httpserver "github.com/SmilingXinyi/desktop-agent/pkg/server/http"
)

func TestCaptureHeadersAndClickImage(t *testing.T) {
	drv := &fake.Driver{
		ImageScale: 2,
		Displays: []driver.Display{{
			Index:   0,
			Bounds:  driver.Rect{X: 100, Y: 50, Width: 200, Height: 100},
			Primary: true,
		}},
		Windows: fake.SampleWindows(),
	}
	srv := httpserver.New(config.Default(), drv)

	rec := postJSON(t, srv, "/api/v1/screen/capture", map[string]any{"mode": "display", "display_index": 0})
	if rec.Code != http.StatusOK {
		t.Fatalf("capture status=%d body=%s", rec.Code, rec.Body.String())
	}
	img, _, err := image.Decode(rec.Body)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 400 || img.Bounds().Dy() != 200 {
		t.Fatalf("image=%v", img.Bounds())
	}
	assertHeader(t, rec, pointer.HeaderImageWidth, "400")
	assertHeader(t, rec, pointer.HeaderImageHeight, "200")
	assertHeader(t, rec, pointer.HeaderOriginX, "100")
	assertHeader(t, rec, pointer.HeaderOriginY, "50")
	assertHeader(t, rec, pointer.HeaderScreenWidth, "200")
	assertHeader(t, rec, pointer.HeaderScreenHeight, "100")

	rec = postJSON(t, srv, "/api/v1/mouse/click-image", map[string]any{
		"x": 200, "y": 100, "button": "left", "double": true,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("click status=%d body=%s", rec.Code, rec.Body.String())
	}
	var clicked pointer.PointResult
	if err := json.Unmarshal(rec.Body.Bytes(), &clicked); err != nil {
		t.Fatal(err)
	}
	if !clicked.OK || clicked.ScreenX != 200 || clicked.ScreenY != 100 {
		t.Fatalf("clicked=%+v", clicked)
	}
	if clicked.Frame.ImageWidth != 400 || clicked.Frame.OriginX != 100 {
		t.Fatalf("frame=%+v", clicked.Frame)
	}
	if drv.CursorX != 200 || drv.CursorY != 100 {
		t.Fatalf("cursor=%d,%d", drv.CursorX, drv.CursorY)
	}
	if len(drv.Clicks) != 1 || !drv.Clicks[0].Double || drv.Clicks[0].Button != driver.MouseLeft {
		t.Fatalf("clicks=%v", drv.Clicks)
	}

	rec = postJSON(t, srv, "/api/v1/mouse/move-image", map[string]any{
		"x": 0, "y": 0, "smooth": true,
		"view_width": 100, "view_height": 50,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("move status=%d body=%s", rec.Code, rec.Body.String())
	}
	var moved pointer.PointResult
	if err := json.Unmarshal(rec.Body.Bytes(), &moved); err != nil {
		t.Fatal(err)
	}
	// view 100x50 over screen 200x100 at origin (100,50).
	// (0,0) maps half a view-pixel in: round(0.5*2-0.5)=1, plus origin.
	if moved.ScreenX != 101 || moved.ScreenY != 51 || !drv.Moves[len(drv.Moves)-1].Smooth {
		t.Fatalf("moved=%+v moves=%v", moved, drv.Moves)
	}

	rec = postJSON(t, srv, "/api/v1/mouse/drag-image", map[string]any{
		"from_x": 0, "from_y": 0, "to_x": 399, "to_y": 199, "button": "right",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("drag status=%d body=%s", rec.Code, rec.Body.String())
	}
	var dragged pointer.DragResult
	if err := json.Unmarshal(rec.Body.Bytes(), &dragged); err != nil {
		t.Fatal(err)
	}
	if dragged.FromScreenX != 100 || dragged.FromScreenY != 50 || dragged.ToScreenX != 299 || dragged.ToScreenY != 149 {
		t.Fatalf("dragged=%+v", dragged)
	}
	if len(drv.Drags) != 1 || drv.Drags[0].Button != driver.MouseRight || drv.Drags[0].ToX != 299 {
		t.Fatalf("drags=%v", drv.Drags)
	}
}

func TestCaptureIncludeCursor(t *testing.T) {
	drv := &fake.Driver{CursorX: 12, CursorY: 18}
	srv := httpserver.New(config.Default(), drv)

	plain := postJSON(t, srv, "/api/v1/screen/capture", map[string]any{"mode": "display", "display_index": 0})
	if plain.Code != http.StatusOK {
		t.Fatalf("plain status=%d body=%s", plain.Code, plain.Body.String())
	}
	withCursor := postJSON(t, srv, "/api/v1/screen/capture", map[string]any{
		"mode": "display", "display_index": 0, "include_cursor": true,
	})
	if withCursor.Code != http.StatusOK {
		t.Fatalf("cursor status=%d body=%s", withCursor.Code, withCursor.Body.String())
	}
	plainImg, _, err := image.Decode(plain.Body)
	if err != nil {
		t.Fatal(err)
	}
	cursorImg, _, err := image.Decode(withCursor.Body)
	if err != nil {
		t.Fatal(err)
	}
	if plainImg.Bounds() != cursorImg.Bounds() {
		t.Fatalf("bounds plain=%v cursor=%v", plainImg.Bounds(), cursorImg.Bounds())
	}
	if plainImg.At(12, 18) == cursorImg.At(12, 18) {
		t.Fatal("include_cursor did not change the cursor pixel")
	}
}

func TestClickImageWithoutCapture(t *testing.T) {
	srv := httpserver.New(config.Default(), &fake.Driver{})
	rec := postJSON(t, srv, "/api/v1/mouse/click-image", map[string]any{"x": 1, "y": 2})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}

	rec = postJSON(t, srv, "/api/v1/mouse/click-image", map[string]any{
		"x": 10, "y": 10,
		"frame": pointer.Frame{ImageWidth: 20, ImageHeight: 20, ScreenWidth: 10, ScreenHeight: 10},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("explicit frame status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func postJSON(t *testing.T, srv *httpserver.Server, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func assertHeader(t *testing.T, rec *httptest.ResponseRecorder, key, want string) {
	t.Helper()
	if got := rec.Header().Get(key); got != want {
		t.Fatalf("%s=%q want %q", key, got, want)
	}
	if _, err := strconv.Atoi(want); err != nil {
		t.Fatal(err)
	}
}
