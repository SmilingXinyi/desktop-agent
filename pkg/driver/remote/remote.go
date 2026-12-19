// Package remote implements driver.Driver by calling a desktop-agent HTTP API.
package remote

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/pointer"
	"github.com/SmilingXinyi/desktop-agent/pkg/utils/dpi"
)

// Config configures the remote HTTP Driver.
type Config struct {
	// BaseURL is the agent HTTP root, e.g. "http://192.168.1.10:8080".
	BaseURL string
	// Token is sent as Authorization: Bearer <token> when non-empty.
	Token string
	// HTTPClient overrides the default client (tests inject httptest transport).
	HTTPClient *http.Client
}

// Driver talks to a remote agent serve HTTP endpoint.
type Driver struct {
	base   string
	token  string
	client *http.Client

	platform string
}

// New creates a remote Driver. BaseURL is required.
func New(cfg Config) (*Driver, error) {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if base == "" {
		return nil, fmt.Errorf("remote: base URL is required")
	}
	if _, err := url.ParseRequestURI(base); err != nil {
		return nil, fmt.Errorf("remote: invalid base URL: %w", err)
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}
	d := &Driver{base: base, token: cfg.Token, client: client}
	// Best-effort platform probe; failures leave platform empty until health succeeds later.
	if p, err := d.fetchPlatform(context.Background()); err == nil {
		d.platform = p
	}
	return d, nil
}

func (d *Driver) Platform() string {
	if d.platform != "" {
		return d.platform
	}
	return "remote"
}

func (d *Driver) Close() error { return nil }

// ScreenScale returns the remote desktop DPI scale from /api/v1/screen/scale.
func (d *Driver) ScreenScale(ctx context.Context) (dpi.Info, error) {
	var out dpi.Info
	if err := d.getJSON(ctx, "/api/v1/screen/scale", &out); err != nil {
		return dpi.Info{}, err
	}
	return out, nil
}

func (d *Driver) ListWindows(ctx context.Context) ([]driver.Window, error) {
	var out struct {
		Windows []driver.Window `json:"windows"`
	}
	if err := d.getJSON(ctx, "/api/v1/windows", &out); err != nil {
		return nil, err
	}
	return out.Windows, nil
}

func (d *Driver) GetWindow(ctx context.Context, id driver.WindowID) (*driver.Window, error) {
	var win driver.Window
	if err := d.getJSON(ctx, "/api/v1/windows/"+url.PathEscape(string(id)), &win); err != nil {
		return nil, err
	}
	return &win, nil
}

func (d *Driver) FocusWindow(ctx context.Context, id driver.WindowID) error {
	return d.postJSON(ctx, "/api/v1/windows/"+url.PathEscape(string(id))+"/focus", nil, nil)
}

func (d *Driver) LockWindow(ctx context.Context, id driver.WindowID) error {
	return d.postJSON(ctx, "/api/v1/windows/"+url.PathEscape(string(id))+"/lock", nil, nil)
}

func (d *Driver) UnlockWindow(ctx context.Context) error {
	return d.postJSON(ctx, "/api/v1/windows/unlock", nil, nil)
}

func (d *Driver) LockedWindow(ctx context.Context) (*driver.Window, error) {
	var win driver.Window
	if err := d.getJSON(ctx, "/api/v1/windows/locked", &win); err != nil {
		return nil, err
	}
	return &win, nil
}

func (d *Driver) ListDisplays(ctx context.Context) ([]driver.Display, error) {
	var out struct {
		Displays []driver.Display `json:"displays"`
	}
	if err := d.getJSON(ctx, "/api/v1/screen/displays", &out); err != nil {
		return nil, err
	}
	return out.Displays, nil
}

func (d *Driver) CaptureDisplay(ctx context.Context, displayIndex int, opts driver.CaptureOptions) (image.Image, error) {
	return d.capture(ctx, map[string]any{
		"mode":           "display",
		"display_index":  displayIndex,
		"format":         "png",
		"include_cursor": opts.IncludeCursor,
	})
}

func (d *Driver) CaptureRect(ctx context.Context, rect image.Rectangle, opts driver.CaptureOptions) (image.Image, error) {
	r := driver.FromImageRect(rect)
	return d.capture(ctx, map[string]any{
		"mode":           "rect",
		"rect":           r,
		"format":         "png",
		"include_cursor": opts.IncludeCursor,
	})
}

func (d *Driver) CaptureWindow(ctx context.Context, id driver.WindowID, opts driver.CaptureOptions) (image.Image, error) {
	return d.capture(ctx, map[string]any{
		"mode":           "window",
		"window_id":      string(id),
		"format":         "png",
		"include_cursor": opts.IncludeCursor,
	})
}

func (d *Driver) MouseMove(ctx context.Context, x, y int, smooth bool) error {
	return d.postJSON(ctx, "/api/v1/mouse/move", map[string]any{"x": x, "y": y, "smooth": smooth}, nil)
}

func (d *Driver) MouseClick(ctx context.Context, button driver.MouseButton, double bool) error {
	return d.postJSON(ctx, "/api/v1/mouse/click", map[string]any{
		"button": string(button),
		"double": double,
	}, nil)
}

func (d *Driver) MouseDown(context.Context, driver.MouseButton) error {
	return driver.ErrUnsupported
}

func (d *Driver) MouseUp(context.Context, driver.MouseButton) error {
	return driver.ErrUnsupported
}

func (d *Driver) MouseDrag(ctx context.Context, fromX, fromY, toX, toY int, button driver.MouseButton) error {
	return d.postJSON(ctx, "/api/v1/mouse/drag", map[string]any{
		"from_x": fromX,
		"from_y": fromY,
		"to_x":   toX,
		"to_y":   toY,
		"button": string(button),
	}, nil)
}

// Ensure remote.Driver satisfies the screenshot-pixel pointer interface.
var _ pointer.ImagePointer = (*Driver)(nil)

// ClickImage forwards screenshot-pixel clicks to the remote agent, which maps
// them with the frame from its own latest capture.
func (d *Driver) ClickImage(ctx context.Context, in pointer.ClickInput) (pointer.PointResult, error) {
	var out pointer.PointResult
	if err := d.postJSON(ctx, "/api/v1/mouse/click-image", imagePointBody(in.X, in.Y, in.Button, in.Double, false, in.ViewWidth, in.ViewHeight, in.Frame), &out); err != nil {
		return pointer.PointResult{}, err
	}
	return out, nil
}

// MoveImage forwards a screenshot-pixel move to the remote agent.
func (d *Driver) MoveImage(ctx context.Context, in pointer.MoveInput) (pointer.PointResult, error) {
	var out pointer.PointResult
	if err := d.postJSON(ctx, "/api/v1/mouse/move-image", imagePointBody(in.X, in.Y, "", false, in.Smooth, in.ViewWidth, in.ViewHeight, in.Frame), &out); err != nil {
		return pointer.PointResult{}, err
	}
	return out, nil
}

// DragImage forwards a screenshot-pixel drag to the remote agent.
func (d *Driver) DragImage(ctx context.Context, in pointer.DragInput) (pointer.DragResult, error) {
	body := map[string]any{
		"from_x":      in.FromX,
		"from_y":      in.FromY,
		"to_x":        in.ToX,
		"to_y":        in.ToY,
		"button":      string(in.Button),
		"view_width":  in.ViewWidth,
		"view_height": in.ViewHeight,
	}
	if in.Frame != nil {
		body["frame"] = in.Frame
	}
	var out pointer.DragResult
	if err := d.postJSON(ctx, "/api/v1/mouse/drag-image", body, &out); err != nil {
		return pointer.DragResult{}, err
	}
	return out, nil
}

func imagePointBody(x, y int, button driver.MouseButton, double, smooth bool, viewW, viewH int, frame *pointer.Frame) map[string]any {
	body := map[string]any{
		"x":           x,
		"y":           y,
		"button":      string(button),
		"double":      double,
		"smooth":      smooth,
		"view_width":  viewW,
		"view_height": viewH,
	}
	if frame != nil {
		body["frame"] = frame
	}
	return body
}

func (d *Driver) MouseScroll(ctx context.Context, dx, dy int) error {
	return d.postJSON(ctx, "/api/v1/mouse/scroll", map[string]any{"dx": dx, "dy": dy}, nil)
}

func (d *Driver) CursorPosition(ctx context.Context) (int, int, error) {
	var out struct {
		X int `json:"x"`
		Y int `json:"y"`
	}
	if err := d.getJSON(ctx, "/api/v1/mouse/position", &out); err != nil {
		return 0, 0, err
	}
	return out.X, out.Y, nil
}

func (d *Driver) KeyTap(ctx context.Context, key string, modifiers ...string) error {
	return d.postJSON(ctx, "/api/v1/keyboard/tap", map[string]any{
		"key":       key,
		"modifiers": modifiers,
	}, nil)
}

// FireShortcut sends a chord such as "ctrl+shift+s" to the remote agent.
func (d *Driver) FireShortcut(ctx context.Context, chord string) error {
	return d.postJSON(ctx, "/api/v1/keyboard/shortcut", map[string]any{
		"keys": chord,
	}, nil)
}

func (d *Driver) KeyToggle(context.Context, string, bool) error {
	return driver.ErrUnsupported
}

func (d *Driver) TypeText(ctx context.Context, text string) error {
	return d.postJSON(ctx, "/api/v1/keyboard/type", map[string]any{"text": text}, nil)
}

func (d *Driver) OpenApp(ctx context.Context, opts driver.OpenAppOptions) error {
	return d.postJSON(ctx, "/api/v1/apps/open", opts, nil)
}

func (d *Driver) UIAWindows(ctx context.Context, query driver.UIAWindowQuery) ([]driver.UIAWindow, error) {
	v := url.Values{}
	if query.Class != "" {
		v.Set("class", query.Class)
	}
	if query.Process != "" {
		v.Set("process", query.Process)
	}
	if query.Title != "" {
		v.Set("title", query.Title)
	}
	if query.Visible != nil {
		v.Set("visible", strconv.FormatBool(*query.Visible))
	}
	path := "/api/v1/uia/windows"
	if enc := v.Encode(); enc != "" {
		path += "?" + enc
	}
	var out struct {
		Windows []driver.UIAWindow `json:"windows"`
	}
	if err := d.getJSON(ctx, path, &out); err != nil {
		return nil, err
	}
	if out.Windows == nil {
		out.Windows = []driver.UIAWindow{}
	}
	return out.Windows, nil
}

func (d *Driver) UIADump(ctx context.Context, req driver.UIADumpRequest) (driver.UIADump, error) {
	var out driver.UIADump
	if err := d.postJSONLimit(ctx, "/api/v1/uia/dump", req, &out, uiaDumpBodyLimit); err != nil {
		return driver.UIADump{}, err
	}
	return out, nil
}

func (d *Driver) UIAFind(ctx context.Context, sel driver.UIASelector) (driver.UIAFindResult, error) {
	var out driver.UIAFindResult
	if err := d.postJSON(ctx, "/api/v1/uia/find", sel, &out); err != nil {
		return driver.UIAFindResult{}, err
	}
	if out.Elements == nil {
		out.Elements = []driver.UIAElement{}
	}
	return out, nil
}

func (d *Driver) UIAInvoke(ctx context.Context, sel driver.UIASelector) (driver.UIAElement, error) {
	var out driver.UIAElement
	if err := d.postJSON(ctx, "/api/v1/uia/invoke", sel, &out); err != nil {
		return driver.UIAElement{}, err
	}
	return out, nil
}

func (d *Driver) UIASetValue(ctx context.Context, sel driver.UIASelector, value string) (driver.UIAElement, error) {
	body := driver.UIASetValueRequest{UIASelector: sel, Value: value}
	var out driver.UIAElement
	if err := d.postJSON(ctx, "/api/v1/uia/value", body, &out); err != nil {
		return driver.UIAElement{}, err
	}
	return out, nil
}

func (d *Driver) UIAElementAt(ctx context.Context, x, y int) (driver.UIAElement, error) {
	var out driver.UIAElement
	if err := d.postJSON(ctx, "/api/v1/uia/element", map[string]any{"x": x, "y": y}, &out); err != nil {
		return driver.UIAElement{}, err
	}
	return out, nil
}

func (d *Driver) Exec(ctx context.Context, opts driver.ExecOptions) (driver.ExecResult, error) {
	var out driver.ExecResult
	if err := d.postJSON(ctx, "/api/v1/system/exec", opts, &out); err != nil {
		return driver.ExecResult{}, err
	}
	return out, nil
}

func (d *Driver) capture(ctx context.Context, body map[string]any) (image.Image, error) {
	data, contentType, err := d.postRaw(ctx, "/api/v1/screen/capture", body)
	if err != nil {
		return nil, err
	}
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("remote: decode capture (%s): %w", contentType, err)
	}
	_ = format
	return img, nil
}

func (d *Driver) fetchPlatform(ctx context.Context) (string, error) {
	var out struct {
		Platform string `json:"platform"`
	}
	if err := d.getJSON(ctx, "/api/health", &out); err != nil {
		return "", err
	}
	return out.Platform, nil
}

const (
	jsonBodyLimit    = 8 << 20
	uiaDumpBodyLimit = 32 << 20
)

func (d *Driver) getJSON(ctx context.Context, path string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.base+path, nil)
	if err != nil {
		return err
	}
	return d.doJSON(req, dst, jsonBodyLimit)
}

func (d *Driver) postJSON(ctx context.Context, path string, body any, dst any) error {
	return d.postJSONLimit(ctx, path, body, dst, jsonBodyLimit)
}

func (d *Driver) postJSONLimit(ctx context.Context, path string, body any, dst any, limit int64) error {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		r = bytes.NewReader(b)
	} else {
		r = bytes.NewReader([]byte("{}"))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.base+path, r)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	return d.doJSON(req, dst, limit)
}

func (d *Driver) postRaw(ctx context.Context, path string, body any) ([]byte, string, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.base+path, bytes.NewReader(b))
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	d.applyAuth(req)
	res, err := d.client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 64<<20))
	if err != nil {
		return nil, "", err
	}
	if res.StatusCode >= 400 {
		return nil, "", mapHTTPError(res.StatusCode, data)
	}
	return data, res.Header.Get("Content-Type"), nil
}

func (d *Driver) doJSON(req *http.Request, dst any, limit int64) error {
	d.applyAuth(req)
	res, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, limit))
	if err != nil {
		return err
	}
	if res.StatusCode >= 400 {
		return mapHTTPError(res.StatusCode, data)
	}
	if dst == nil || res.StatusCode == http.StatusNoContent || len(bytes.TrimSpace(data)) == 0 {
		return nil
	}
	if err := json.Unmarshal(data, dst); err != nil {
		return fmt.Errorf("remote: decode %s: %w", req.URL.Path, err)
	}
	return nil
}

func (d *Driver) applyAuth(req *http.Request) {
	if d.token != "" {
		req.Header.Set("Authorization", "Bearer "+d.token)
	}
}

func mapHTTPError(code int, body []byte) error {
	msg := strings.TrimSpace(string(body))
	var payload struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &payload) == nil && payload.Error != "" {
		msg = payload.Error
	}
	switch code {
	case http.StatusNotFound:
		// The server already chose window vs element. Keep that sentence
		// instead of prefixing every 404 with "window not found".
		if strings.HasPrefix(msg, driver.ErrElementNotFound.Error()) {
			return fmt.Errorf("%w%s", driver.ErrElementNotFound, strings.TrimPrefix(msg, driver.ErrElementNotFound.Error()))
		}
		return fmt.Errorf("%w: %s", driver.ErrNotFound, msg)
	case http.StatusConflict:
		return fmt.Errorf("%w: %s", driver.ErrNotLocked, msg)
	case http.StatusBadRequest:
		return fmt.Errorf("%w: %s", driver.ErrInvalidArgument, msg)
	case http.StatusNotImplemented:
		return fmt.Errorf("%w: %s", driver.ErrUnsupported, msg)
	case http.StatusUnauthorized:
		return fmt.Errorf("remote: unauthorized: %s", msg)
	default:
		if msg == "" {
			msg = http.StatusText(code)
		}
		return fmt.Errorf("remote: http %d: %s", code, msg)
	}
}
