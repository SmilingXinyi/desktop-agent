// Package fake provides an in-memory Driver for CLI and API tests.
package fake

import (
	"context"
	"image"
	"image/color"
	"math"
	"strings"
	"sync"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
)

// Driver is a controllable fake implementation of driver.Driver.
type Driver struct {
	mu sync.Mutex

	PlatformName string
	Windows      []driver.Window
	Displays     []driver.Display

	CursorX, CursorY int
	Typed            []string
	Tapped           []string
	Clicks           []Click
	Moves            []Move
	Scrolls          []Point
	Drags            []Drag
	Focused          []driver.WindowID
	CapturedModes    []string
	Opened           []driver.OpenAppOptions
	Execs            []driver.ExecOptions
	UIAOps           []string
	UIALastQuery     driver.UIAWindowQuery
	UIALastSelector  driver.UIASelector
	UIALastValue     string
	UIALastX         int
	UIALastY         int

	UIAWindowsOut []driver.UIAWindow
	UIADumpOut    driver.UIADump
	UIAFindOut    driver.UIAFindResult
	UIAElementOut driver.UIAElement

	FailListWindows error
	FailGetWindow   error
	FailFocus       error
	FailCapture     error
	FailMouse       error
	FailKeyboard    error
	FailOpenApp     error
	FailExec        error
	FailUIA         error

	ExecResult driver.ExecResult
	lockedID   driver.WindowID
	locked     bool

	// ImageScale multiplies captured bitmap size relative to the screen rect.
	// Zero or negative means 1, so the bitmap matches the rect. Use this to
	// simulate a Retina / DPI capture that is larger than mouse coordinates.
	ImageScale float64
}

// Click records a mouse click invocation.
type Click struct {
	Button driver.MouseButton
	Double bool
}

// Move records a mouse move invocation.
type Move struct {
	X, Y   int
	Smooth bool
}

// Point is a 2D coordinate or scroll delta.
type Point struct {
	X, Y int
}

// Drag records a mouse drag invocation.
type Drag struct {
	FromX, FromY int
	ToX, ToY     int
	Button       driver.MouseButton
}

func (d *Driver) Platform() string {
	if d.PlatformName == "" {
		return "fake"
	}
	return d.PlatformName
}

func (d *Driver) Close() error { return nil }

func (d *Driver) ListWindows(context.Context) ([]driver.Window, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailListWindows != nil {
		return nil, d.FailListWindows
	}
	out := make([]driver.Window, len(d.Windows))
	copy(out, d.Windows)
	return out, nil
}

func (d *Driver) GetWindow(_ context.Context, id driver.WindowID) (*driver.Window, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailGetWindow != nil {
		return nil, d.FailGetWindow
	}
	for i := range d.Windows {
		if d.Windows[i].ID == id {
			w := d.Windows[i]
			return &w, nil
		}
	}
	return nil, driver.ErrNotFound
}

func (d *Driver) FocusWindow(ctx context.Context, id driver.WindowID) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailFocus != nil {
		return d.FailFocus
	}
	found := false
	for i := range d.Windows {
		d.Windows[i].Focused = d.Windows[i].ID == id
		if d.Windows[i].ID == id {
			found = true
		}
	}
	if !found {
		return driver.ErrNotFound
	}
	d.Focused = append(d.Focused, id)
	return nil
}

func (d *Driver) LockWindow(ctx context.Context, id driver.WindowID) error {
	if _, err := d.GetWindow(ctx, id); err != nil {
		return err
	}
	if err := d.FocusWindow(ctx, id); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.lockedID = id
	d.locked = true
	return nil
}

func (d *Driver) UnlockWindow(context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.locked = false
	d.lockedID = ""
	return nil
}

func (d *Driver) LockedWindow(ctx context.Context) (*driver.Window, error) {
	d.mu.Lock()
	id, ok := d.lockedID, d.locked
	d.mu.Unlock()
	if !ok {
		return nil, driver.ErrNotLocked
	}
	return d.GetWindow(ctx, id)
}

func (d *Driver) ListDisplays(context.Context) ([]driver.Display, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.Displays) == 0 {
		return []driver.Display{{
			Index:   0,
			Bounds:  driver.Rect{X: 0, Y: 0, Width: 1920, Height: 1080},
			Primary: true,
		}}, nil
	}
	out := make([]driver.Display, len(d.Displays))
	copy(out, d.Displays)
	return out, nil
}

func (d *Driver) CaptureDisplay(ctx context.Context, displayIndex int, opts driver.CaptureOptions) (image.Image, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailCapture != nil {
		return nil, d.FailCapture
	}
	displays := d.Displays
	if len(displays) == 0 {
		displays = []driver.Display{{Index: 0, Bounds: driver.Rect{Width: 1920, Height: 1080}, Primary: true}}
	}
	if displayIndex < 0 || displayIndex >= len(displays) {
		return nil, driver.ErrInvalidArgument
	}
	d.CapturedModes = append(d.CapturedModes, "display")
	b := displays[displayIndex].Bounds
	w, h := scaleDim(b.Width, d.ImageScale), scaleDim(b.Height, d.ImageScale)
	img := solidImage(w, h, color.RGBA{R: 30, G: 144, B: 255, A: 255})
	return d.maybeCursorLocked(img, b, opts)
}

func (d *Driver) CaptureRect(_ context.Context, rect image.Rectangle, opts driver.CaptureOptions) (image.Image, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailCapture != nil {
		return nil, d.FailCapture
	}
	if rect.Dx() <= 0 || rect.Dy() <= 0 {
		return nil, driver.ErrInvalidArgument
	}
	d.CapturedModes = append(d.CapturedModes, "rect")
	w, h := scaleDim(rect.Dx(), d.ImageScale), scaleDim(rect.Dy(), d.ImageScale)
	img := solidImage(w, h, color.RGBA{R: 50, G: 205, B: 50, A: 255})
	return d.maybeCursorLocked(img, driver.FromImageRect(rect), opts)
}

func (d *Driver) CaptureWindow(ctx context.Context, id driver.WindowID, opts driver.CaptureOptions) (image.Image, error) {
	w, err := d.GetWindow(ctx, id)
	if err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailCapture != nil {
		return nil, d.FailCapture
	}
	d.CapturedModes = append(d.CapturedModes, "window:"+string(id))
	bw, bh := scaleDim(w.Bounds.Width, d.ImageScale), scaleDim(w.Bounds.Height, d.ImageScale)
	img := solidImage(bw, bh, color.RGBA{R: 255, G: 140, B: 0, A: 255})
	return d.maybeCursorLocked(img, w.Bounds, opts)
}

func (d *Driver) maybeCursorLocked(img image.Image, screen driver.Rect, opts driver.CaptureOptions) (image.Image, error) {
	if !opts.IncludeCursor {
		return img, nil
	}
	if d.FailMouse != nil {
		return nil, d.FailMouse
	}
	return driver.OverlayCursor(img, screen, d.CursorX, d.CursorY, driver.FallbackCursorSprite()), nil
}

func (d *Driver) MouseMove(_ context.Context, x, y int, smooth bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailMouse != nil {
		return d.FailMouse
	}
	d.CursorX, d.CursorY = x, y
	d.Moves = append(d.Moves, Move{X: x, Y: y, Smooth: smooth})
	return nil
}

func (d *Driver) MouseClick(_ context.Context, button driver.MouseButton, double bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailMouse != nil {
		return d.FailMouse
	}
	if _, err := driver.NormalizeMouseButton(button); err != nil {
		return err
	}
	d.Clicks = append(d.Clicks, Click{Button: button, Double: double})
	return nil
}

func (d *Driver) MouseDown(context.Context, driver.MouseButton) error { return d.failMouse() }
func (d *Driver) MouseUp(context.Context, driver.MouseButton) error   { return d.failMouse() }

func (d *Driver) MouseDrag(_ context.Context, fromX, fromY, toX, toY int, button driver.MouseButton) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailMouse != nil {
		return d.FailMouse
	}
	if _, err := driver.NormalizeMouseButton(button); err != nil {
		return err
	}
	d.Drags = append(d.Drags, Drag{
		FromX: fromX, FromY: fromY,
		ToX: toX, ToY: toY,
		Button: button,
	})
	d.CursorX, d.CursorY = toX, toY
	return nil
}

func (d *Driver) MouseScroll(_ context.Context, dx, dy int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailMouse != nil {
		return d.FailMouse
	}
	d.Scrolls = append(d.Scrolls, Point{X: dx, Y: dy})
	return nil
}

func (d *Driver) CursorPosition(context.Context) (int, int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailMouse != nil {
		return 0, 0, d.FailMouse
	}
	return d.CursorX, d.CursorY, nil
}

func (d *Driver) KeyTap(_ context.Context, key string, modifiers ...string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailKeyboard != nil {
		return d.FailKeyboard
	}
	if key == "" {
		return driver.ErrInvalidArgument
	}
	d.Tapped = append(d.Tapped, strings.Join(append([]string{key}, modifiers...), "+"))
	return nil
}

func (d *Driver) KeyToggle(context.Context, string, bool) error { return d.failKeyboard() }

func (d *Driver) TypeText(_ context.Context, text string) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailKeyboard != nil {
		return d.FailKeyboard
	}
	d.Typed = append(d.Typed, text)
	return nil
}

func (d *Driver) OpenApp(_ context.Context, opts driver.OpenAppOptions) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailOpenApp != nil {
		return d.FailOpenApp
	}
	if err := opts.Validate(); err != nil {
		return err
	}
	d.Opened = append(d.Opened, opts)
	return nil
}

func (d *Driver) Exec(_ context.Context, opts driver.ExecOptions) (driver.ExecResult, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailExec != nil {
		return driver.ExecResult{}, d.FailExec
	}
	if err := opts.Validate(); err != nil {
		return driver.ExecResult{}, err
	}
	d.Execs = append(d.Execs, opts)
	res := d.ExecResult
	if res.OK || res.ExitCode != 0 || res.Detached || res.Stdout != "" || res.Stderr != "" {
		return res, nil
	}
	return driver.ExecResult{OK: true, ExitCode: 0, Detached: opts.Detach, PID: 4242}, nil
}

func (d *Driver) failMouse() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailMouse != nil {
		return d.FailMouse
	}
	return nil
}

func (d *Driver) failKeyboard() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.FailKeyboard != nil {
		return d.FailKeyboard
	}
	return nil
}

func scaleDim(n int, scale float64) int {
	if scale <= 0 {
		scale = 1
	}
	v := int(math.Round(float64(n) * scale))
	if v < 1 {
		return 1
	}
	return v
}

func (d *Driver) UIAWindows(_ context.Context, query driver.UIAWindowQuery) ([]driver.UIAWindow, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.UIAOps = append(d.UIAOps, "windows")
	d.UIALastQuery = query
	if d.FailUIA != nil {
		return nil, d.FailUIA
	}
	out := make([]driver.UIAWindow, len(d.UIAWindowsOut))
	copy(out, d.UIAWindowsOut)
	return out, nil
}

func (d *Driver) UIADump(_ context.Context, req driver.UIADumpRequest) (driver.UIADump, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.UIAOps = append(d.UIAOps, "dump")
	d.UIALastSelector = driver.UIASelector{
		HWND: req.HWND, Class: req.Class, Process: req.Process, Title: req.Title, Visible: req.Visible, View: req.View,
	}
	if d.FailUIA != nil {
		return driver.UIADump{}, d.FailUIA
	}
	return d.UIADumpOut, nil
}

func (d *Driver) UIAFind(_ context.Context, sel driver.UIASelector) (driver.UIAFindResult, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.UIAOps = append(d.UIAOps, "find")
	d.UIALastSelector = sel
	if d.FailUIA != nil {
		return driver.UIAFindResult{}, d.FailUIA
	}
	out := d.UIAFindOut
	if out.Elements == nil {
		out.Elements = []driver.UIAElement{}
	}
	out.Count = len(out.Elements)
	return out, nil
}

func (d *Driver) UIAInvoke(_ context.Context, sel driver.UIASelector) (driver.UIAElement, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.UIAOps = append(d.UIAOps, "invoke")
	d.UIALastSelector = sel
	if d.FailUIA != nil {
		return driver.UIAElement{}, d.FailUIA
	}
	if d.UIAElementOut.Name == "" && d.UIAElementOut.ControlType == "" {
		el := d.UIAElementOut
		el.Name = sel.Name
		el.Selector = sel
		el.Patterns = []string{"Invoke"}
		return el, nil
	}
	return d.UIAElementOut, nil
}

func (d *Driver) UIASetValue(_ context.Context, sel driver.UIASelector, value string) (driver.UIAElement, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.UIAOps = append(d.UIAOps, "set")
	d.UIALastSelector = sel
	d.UIALastValue = value
	if d.FailUIA != nil {
		return driver.UIAElement{}, d.FailUIA
	}
	el := d.UIAElementOut
	el.Selector = sel
	if el.Patterns == nil {
		el.Patterns = []string{"Value"}
	}
	return el, nil
}

func (d *Driver) UIAElementAt(_ context.Context, x, y int) (driver.UIAElement, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.UIAOps = append(d.UIAOps, "at")
	d.UIALastX, d.UIALastY = x, y
	if d.FailUIA != nil {
		return driver.UIAElement{}, d.FailUIA
	}
	el := d.UIAElementOut
	if el.Patterns == nil {
		el.Patterns = []string{}
	}
	return el, nil
}

func solidImage(w, h int, c color.RGBA) *image.RGBA {
	if w <= 0 {
		w = 1
	}
	if h <= 0 {
		h = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, c)
		}
	}
	return img
}

// SampleWindows returns a deterministic fixture used by CLI one-to-one tests.
func SampleWindows() []driver.Window {
	return []driver.Window{
		{
			ID:       "win:1",
			Title:    "Editor",
			Owner:    "code",
			PID:      101,
			Bounds:   driver.Rect{X: 10, Y: 20, Width: 800, Height: 600},
			Visible:  true,
			OnScreen: true,
		},
		{
			ID:       "win:2",
			Title:    "Browser",
			Owner:    "chrome",
			PID:      202,
			Bounds:   driver.Rect{X: 100, Y: 100, Width: 1200, Height: 800},
			Visible:  true,
			OnScreen: true,
		},
	}
}
