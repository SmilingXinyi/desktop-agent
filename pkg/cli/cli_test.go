package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SmilingXinyi/desktop-agent/pkg/cli"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver/fake"
)

func newTestApp(t *testing.T, fakeDrv *fake.Driver) (*cli.App, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	if fakeDrv.Windows == nil {
		fakeDrv.Windows = fake.SampleWindows()
	}
	stdout := &bytes.Buffer{}
	stderr := &bytes.Buffer{}
	app := cli.New(cli.Options{
		Stdout: stdout,
		Stderr: stderr,
		NewDriver: func() driver.Driver {
			return fakeDrv
		},
	})
	return app, stdout, stderr
}

func TestCLI_HelpAndVersion(t *testing.T) {
	app, stdout, _ := newTestApp(t, &fake.Driver{})
	if code := app.Run([]string{"help"}); code != cli.ExitOK {
		t.Fatalf("help exit=%d", code)
	}
	if code := app.Run([]string{"version"}); code != cli.ExitOK {
		t.Fatalf("version exit=%d", code)
	}
	if !strings.Contains(stdout.String(), "desktop-agent") {
		t.Fatalf("version output=%q", stdout.String())
	}
}

func TestCLI_WindowsListGetFocusLock(t *testing.T) {
	drv := &fake.Driver{Windows: fake.SampleWindows()}
	app, stdout, stderr := newTestApp(t, drv)

	// list
	stdout.Reset()
	if code := app.Run([]string{"windows", "list", "--json"}); code != cli.ExitOK {
		t.Fatalf("list exit=%d stderr=%s", code, stderr.String())
	}
	var listed struct {
		Count   int             `json:"count"`
		Windows []driver.Window `json:"windows"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if listed.Count != 2 || len(listed.Windows) != 2 {
		t.Fatalf("want 2 windows, got count=%d len=%d", listed.Count, len(listed.Windows))
	}

	// filtered list
	stdout.Reset()
	if code := app.Run([]string{"windows", "list", "--json", "--contains", "edit"}); code != cli.ExitOK {
		t.Fatalf("filtered list exit=%d stderr=%s", code, stderr.String())
	}
	if err := json.Unmarshal(stdout.Bytes(), &listed); err != nil {
		t.Fatal(err)
	}
	if listed.Count != 1 || listed.Windows[0].Title != "Editor" {
		t.Fatalf("filtered list: %+v", listed)
	}

	// default subcommand is list
	stdout.Reset()
	if code := app.Run([]string{"windows", "--json"}); code != cli.ExitOK {
		t.Fatalf("default list exit=%d stderr=%s", code, stderr.String())
	}

	// get info
	stdout.Reset()
	if code := app.Run([]string{"windows", "get", "win:1", "--json"}); code != cli.ExitOK {
		t.Fatalf("get exit=%d stderr=%s", code, stderr.String())
	}
	var got driver.Window
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Title != "Editor" || got.PID != 101 {
		t.Fatalf("unexpected window: %+v", got)
	}

	// select / focus
	stdout.Reset()
	if code := app.Run([]string{"windows", "focus", "win:2"}); code != cli.ExitOK {
		t.Fatalf("focus exit=%d stderr=%s", code, stderr.String())
	}
	if len(drv.Focused) == 0 || drv.Focused[len(drv.Focused)-1] != "win:2" {
		t.Fatalf("focus not recorded: %v", drv.Focused)
	}

	// lock + locked + unlock
	stdout.Reset()
	if code := app.Run([]string{"windows", "lock", "win:1"}); code != cli.ExitOK {
		t.Fatalf("lock exit=%d stderr=%s", code, stderr.String())
	}
	stdout.Reset()
	if code := app.Run([]string{"windows", "locked", "--json"}); code != cli.ExitOK {
		t.Fatalf("locked exit=%d stderr=%s", code, stderr.String())
	}
	var locked driver.Window
	if err := json.Unmarshal(stdout.Bytes(), &locked); err != nil {
		t.Fatal(err)
	}
	if locked.ID != "win:1" {
		t.Fatalf("locked=%s", locked.ID)
	}
	if code := app.Run([]string{"windows", "unlock"}); code != cli.ExitOK {
		t.Fatalf("unlock exit=%d", code)
	}
}

func TestCLI_WindowsGetNotFound(t *testing.T) {
	app, _, stderr := newTestApp(t, &fake.Driver{Windows: fake.SampleWindows()})
	if code := app.Run([]string{"windows", "get", "missing"}); code != cli.ExitFailed {
		t.Fatalf("exit=%d stderr=%s", code, stderr.String())
	}
}

func TestCLI_ScreenDisplaysAndCapture(t *testing.T) {
	drv := &fake.Driver{Windows: fake.SampleWindows()}
	app, stdout, stderr := newTestApp(t, drv)
	dir := t.TempDir()

	// displays
	stdout.Reset()
	if code := app.Run([]string{"screen", "displays", "--json"}); code != cli.ExitOK {
		t.Fatalf("displays exit=%d stderr=%s", code, stderr.String())
	}
	var disp struct {
		Displays []driver.Display `json:"displays"`
		Scale    struct {
			Factor float64 `json:"factor"`
			DPI    float64 `json:"dpi"`
			Coords string  `json:"coords"`
		} `json:"scale"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &disp); err != nil {
		t.Fatal(err)
	}
	if len(disp.Displays) != 1 || disp.Displays[0].Bounds.Width != 1920 {
		t.Fatalf("unexpected displays: %+v", disp.Displays)
	}
	if disp.Scale.Factor <= 0 || disp.Scale.Coords != "physical" {
		t.Fatalf("unexpected scale: %+v", disp.Scale)
	}

	// desktop scale
	stdout.Reset()
	if code := app.Run([]string{"screen", "scale", "--json"}); code != cli.ExitOK {
		t.Fatalf("scale exit=%d stderr=%s", code, stderr.String())
	}
	var scale struct {
		Factor float64 `json:"factor"`
		DPI    float64 `json:"dpi"`
		Coords string  `json:"coords"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &scale); err != nil {
		t.Fatal(err)
	}
	if scale.Factor <= 0 || scale.DPI != scale.Factor*96 || scale.Coords != "physical" {
		t.Fatalf("unexpected scale command: %+v", scale)
	}

	// full desktop capture
	desktopPath := filepath.Join(dir, "desktop.png")
	stdout.Reset()
	if code := app.Run([]string{"screen", "capture", "--display", "0", "-o", desktopPath}); code != cli.ExitOK {
		t.Fatalf("desktop capture exit=%d stderr=%s", code, stderr.String())
	}
	assertPNGSize(t, desktopPath, 1920, 1080)
	if len(drv.CapturedModes) == 0 || drv.CapturedModes[len(drv.CapturedModes)-1] != "display" {
		t.Fatalf("capture modes=%v", drv.CapturedModes)
	}

	// window capture
	windowPath := filepath.Join(dir, "window.png")
	stdout.Reset()
	if code := app.Run([]string{"screen", "capture", "--window", "win:1", "-o", windowPath}); code != cli.ExitOK {
		t.Fatalf("window capture exit=%d stderr=%s", code, stderr.String())
	}
	assertPNGSize(t, windowPath, 800, 600)
}

func TestCLI_ScreenCaptureCursor(t *testing.T) {
	drv := &fake.Driver{CursorX: 20, CursorY: 30}
	app, _, stderr := newTestApp(t, drv)
	dir := t.TempDir()

	plainPath := filepath.Join(dir, "plain.png")
	if code := app.Run([]string{"screen", "capture", "--display", "0", "-o", plainPath}); code != cli.ExitOK {
		t.Fatalf("plain capture exit=%d stderr=%s", code, stderr.String())
	}
	cursorPath := filepath.Join(dir, "cursor.png")
	if code := app.Run([]string{"screen", "capture", "--display", "0", "--cursor", "-o", cursorPath}); code != cli.ExitOK {
		t.Fatalf("cursor capture exit=%d stderr=%s", code, stderr.String())
	}
	plain := decodePNG(t, plainPath)
	withCursor := decodePNG(t, cursorPath)
	if imagesEqual(plain, withCursor) {
		t.Fatal("expected --cursor to change screenshot pixels")
	}
	// Fallback arrow tip is drawn at the cursor position.
	r, g, b, _ := withCursor.At(20, 30).RGBA()
	if r == 0x1e00 && g == 0x9000 && b == 0xff00 {
		t.Fatalf("cursor tip pixel unchanged at 20,30")
	}
}

func TestCLI_ClickImage(t *testing.T) {
	drv := &fake.Driver{}
	app, stdout, stderr := newTestApp(t, drv)
	args := []string{
		"mouse", "click-image", "--json",
		"--x", "1440", "--y", "900",
		"--button", "left", "--double",
		"--image-width", "2880", "--image-height", "1800",
		"--origin-x", "0", "--origin-y", "0",
		"--screen-width", "1440", "--screen-height", "900",
	}
	if code := app.Run(args); code != cli.ExitOK {
		t.Fatalf("exit=%d stderr=%s", code, stderr.String())
	}
	var got struct {
		ScreenX int `json:"screen_x"`
		ScreenY int `json:"screen_y"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.ScreenX != 720 || got.ScreenY != 450 || drv.CursorX != 720 || drv.CursorY != 450 {
		t.Fatalf("got=%+v cursor=%d,%d", got, drv.CursorX, drv.CursorY)
	}
	if len(drv.Clicks) != 1 || !drv.Clicks[0].Double {
		t.Fatalf("clicks=%v", drv.Clicks)
	}

	stderr.Reset()
	if code := app.Run([]string{"mouse", "click-image", "--x", "1", "--y", "2"}); code != cli.ExitUsage {
		t.Fatalf("missing frame exit=%d stderr=%s", code, stderr.String())
	}

	stdout.Reset()
	moveArgs := []string{
		"mouse", "move-image",
		"--x", "0", "--y", "0", "--smooth",
		"--image-width", "2880", "--image-height", "1800",
		"--origin-x", "10", "--origin-y", "20",
		"--screen-width", "1440", "--screen-height", "900",
	}
	if code := app.Run(moveArgs); code != cli.ExitOK {
		t.Fatalf("move exit=%d stderr=%s", code, stderr.String())
	}
	if drv.CursorX != 10 || drv.CursorY != 20 || !drv.Moves[len(drv.Moves)-1].Smooth {
		t.Fatalf("cursor=%d,%d moves=%v", drv.CursorX, drv.CursorY, drv.Moves)
	}

	dragArgs := []string{
		"mouse", "drag-image",
		"--from-x", "0", "--from-y", "0", "--to-x", "2879", "--to-y", "1799",
		"--image-width", "2880", "--image-height", "1800",
		"--origin-x", "0", "--origin-y", "0",
		"--screen-width", "1440", "--screen-height", "900",
	}
	if code := app.Run(dragArgs); code != cli.ExitOK {
		t.Fatalf("drag exit=%d stderr=%s", code, stderr.String())
	}
	if len(drv.Drags) != 1 || drv.Drags[0].ToX != 1439 || drv.Drags[0].ToY != 899 {
		t.Fatalf("drags=%v", drv.Drags)
	}
}

func TestCLI_MouseAndKeyboard(t *testing.T) {
	drv := &fake.Driver{}
	app, stdout, stderr := newTestApp(t, drv)

	if code := app.Run([]string{"mouse", "move", "--x", "120", "--y", "340"}); code != cli.ExitOK {
		t.Fatalf("move exit=%d stderr=%s", code, stderr.String())
	}
	if drv.CursorX != 120 || drv.CursorY != 340 {
		t.Fatalf("cursor=%d,%d", drv.CursorX, drv.CursorY)
	}
	if len(drv.Moves) != 1 || drv.Moves[0].Smooth {
		t.Fatalf("moves=%v", drv.Moves)
	}

	stdout.Reset()
	if code := app.Run([]string{"mouse", "position", "--json"}); code != cli.ExitOK {
		t.Fatalf("position exit=%d", code)
	}
	var pos struct{ X, Y int }
	if err := json.Unmarshal(stdout.Bytes(), &pos); err != nil {
		t.Fatal(err)
	}
	if pos.X != 120 || pos.Y != 340 {
		t.Fatalf("pos=%+v", pos)
	}

	if code := app.Run([]string{"mouse", "move", "--x", "130", "--y", "350", "--smooth"}); code != cli.ExitOK {
		t.Fatalf("smooth move exit=%d stderr=%s", code, stderr.String())
	}
	if len(drv.Moves) != 2 || !drv.Moves[1].Smooth || drv.Moves[1].X != 130 {
		t.Fatalf("smooth moves=%v", drv.Moves)
	}

	if code := app.Run([]string{"mouse", "click", "--button", "right", "--double"}); code != cli.ExitOK {
		t.Fatalf("click exit=%d stderr=%s", code, stderr.String())
	}
	if len(drv.Clicks) != 1 || drv.Clicks[0].Button != driver.MouseRight || !drv.Clicks[0].Double {
		t.Fatalf("clicks=%v", drv.Clicks)
	}

	if code := app.Run([]string{"mouse", "scroll", "--dx", "1", "--dy", "-3"}); code != cli.ExitOK {
		t.Fatalf("scroll exit=%d", code)
	}
	if len(drv.Scrolls) != 1 || drv.Scrolls[0] != (fake.Point{X: 1, Y: -3}) {
		t.Fatalf("scrolls=%v", drv.Scrolls)
	}

	if code := app.Run([]string{"mouse", "drag", "--from-x", "10", "--from-y", "20", "--to-x", "110", "--to-y", "220", "--button", "left"}); code != cli.ExitOK {
		t.Fatalf("drag exit=%d stderr=%s", code, stderr.String())
	}
	if len(drv.Drags) != 1 || drv.Drags[0] != (fake.Drag{FromX: 10, FromY: 20, ToX: 110, ToY: 220, Button: driver.MouseLeft}) {
		t.Fatalf("drags=%v", drv.Drags)
	}
	if drv.CursorX != 110 || drv.CursorY != 220 {
		t.Fatalf("cursor after drag=%d,%d", drv.CursorX, drv.CursorY)
	}

	if code := app.Run([]string{"keyboard", "tap", "a", "--mod", "ctrl,shift"}); code != cli.ExitOK {
		t.Fatalf("tap exit=%d stderr=%s", code, stderr.String())
	}
	if len(drv.Tapped) != 1 || drv.Tapped[0] != "a+ctrl+shift" {
		t.Fatalf("tapped=%v", drv.Tapped)
	}

	if code := app.Run([]string{"keyboard", "shortcut", "ctrl+shift+s"}); code != cli.ExitOK {
		t.Fatalf("shortcut exit=%d stderr=%s", code, stderr.String())
	}
	if len(drv.Tapped) != 2 || drv.Tapped[1] != "s+ctrl+shift" {
		t.Fatalf("tapped after shortcut=%v", drv.Tapped)
	}

	if code := app.Run([]string{"keyboard", "type", "hello", "world"}); code != cli.ExitOK {
		t.Fatalf("type exit=%d stderr=%s", code, stderr.String())
	}
	if len(drv.Typed) != 1 || drv.Typed[0] != "hello world" {
		t.Fatalf("typed=%v", drv.Typed)
	}

	if code := app.Run([]string{"app", "open", "--name", "notepad"}); code != cli.ExitOK {
		t.Fatalf("app open exit=%d stderr=%s", code, stderr.String())
	}
	if len(drv.Opened) != 1 || drv.Opened[0].Name != "notepad" {
		t.Fatalf("opened=%v", drv.Opened)
	}

	stdout.Reset()
	if code := app.Run([]string{"exec", "--json", "--shell", "echo hi"}); code != cli.ExitOK {
		t.Fatalf("exec exit=%d stderr=%s", code, stderr.String())
	}
	if len(drv.Execs) != 1 || drv.Execs[0].Shell != "echo hi" {
		t.Fatalf("execs=%v", drv.Execs)
	}
	if code := app.Run([]string{"exec", "--detach", "--", "shutdown", "/s", "/t", "0"}); code != cli.ExitOK {
		t.Fatalf("exec detach exit=%d stderr=%s", code, stderr.String())
	}
	if len(drv.Execs) != 2 || !drv.Execs[1].Detach || drv.Execs[1].Command != "shutdown" {
		t.Fatalf("detach execs=%v", drv.Execs)
	}
}

func TestCLI_OneToOneMatrix(t *testing.T) {
	// Explicit one-to-one matrix: each capability has exactly one CLI invocation under test.
	cases := []struct {
		name  string
		args  []string
		check func(t *testing.T, drv *fake.Driver, stdout string)
	}{
		{
			name: "window_selection",
			args: []string{"windows", "select", "win:2"},
			check: func(t *testing.T, drv *fake.Driver, _ string) {
				if len(drv.Focused) == 0 || drv.Focused[len(drv.Focused)-1] != "win:2" {
					t.Fatalf("not focused: %v", drv.Focused)
				}
			},
		},
		{
			name: "window_info",
			args: []string{"windows", "info", "win:1", "--json"},
			check: func(t *testing.T, _ *fake.Driver, stdout string) {
				if !strings.Contains(stdout, `"title": "Editor"`) {
					t.Fatalf("stdout=%s", stdout)
				}
			},
		},
		{
			name: "window_screenshot",
			args: nil, // filled below with temp path
		},
		{
			name: "desktop_screenshot",
			args: nil,
		},
		{
			name: "mouse_move",
			args: []string{"mouse", "move", "--x", "11", "--y", "22"},
			check: func(t *testing.T, drv *fake.Driver, _ string) {
				if drv.CursorX != 11 || drv.CursorY != 22 {
					t.Fatalf("cursor=%d,%d", drv.CursorX, drv.CursorY)
				}
			},
		},
		{
			name: "mouse_click",
			args: []string{"mouse", "click", "--button", "left"},
			check: func(t *testing.T, drv *fake.Driver, _ string) {
				if len(drv.Clicks) == 0 {
					t.Fatal("no click")
				}
			},
		},
		{
			name: "mouse_drag",
			args: []string{"mouse", "drag", "--from-x", "1", "--from-y", "2", "--to-x", "3", "--to-y", "4"},
			check: func(t *testing.T, drv *fake.Driver, _ string) {
				if len(drv.Drags) != 1 || drv.Drags[0].ToX != 3 || drv.Drags[0].ToY != 4 {
					t.Fatalf("drags=%v", drv.Drags)
				}
			},
		},
		{
			name: "keyboard_tap",
			args: []string{"keyboard", "tap", "enter"},
			check: func(t *testing.T, drv *fake.Driver, _ string) {
				if len(drv.Tapped) == 0 || drv.Tapped[0] != "enter" {
					t.Fatalf("tapped=%v", drv.Tapped)
				}
			},
		},
		{
			name: "keyboard_shortcut",
			args: []string{"keyboard", "shortcut", "ctrl+c"},
			check: func(t *testing.T, drv *fake.Driver, _ string) {
				if len(drv.Tapped) == 0 || drv.Tapped[0] != "c+ctrl" {
					t.Fatalf("tapped=%v", drv.Tapped)
				}
			},
		},
		{
			name: "keyboard_type",
			args: []string{"keyboard", "type", "ping"},
			check: func(t *testing.T, drv *fake.Driver, _ string) {
				if len(drv.Typed) == 0 || drv.Typed[0] != "ping" {
					t.Fatalf("typed=%v", drv.Typed)
				}
			},
		},
		{
			name: "app_open",
			args: []string{"app", "open", "--uri", "https://example.com"},
			check: func(t *testing.T, drv *fake.Driver, _ string) {
				if len(drv.Opened) == 0 || drv.Opened[0].URI != "https://example.com" {
					t.Fatalf("opened=%v", drv.Opened)
				}
			},
		},
	}

	dir := t.TempDir()
	for i := range cases {
		switch cases[i].name {
		case "window_screenshot":
			p := filepath.Join(dir, "w.png")
			cases[i].args = []string{"screen", "capture", "--window", "win:1", "-o", p, "--quiet"}
			cases[i].check = func(t *testing.T, drv *fake.Driver, _ string) {
				assertPNGSize(t, p, 800, 600)
				found := false
				for _, m := range drv.CapturedModes {
					if m == "window:win:1" {
						found = true
					}
				}
				if !found {
					t.Fatalf("modes=%v", drv.CapturedModes)
				}
			}
		case "desktop_screenshot":
			p := filepath.Join(dir, "d.png")
			cases[i].args = []string{"screen", "capture", "--display", "0", "-o", p, "--quiet"}
			cases[i].check = func(t *testing.T, _ *fake.Driver, _ string) {
				assertPNGSize(t, p, 1920, 1080)
			}
		}
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			drv := &fake.Driver{Windows: fake.SampleWindows()}
			app, stdout, stderr := newTestApp(t, drv)
			if code := app.Run(tc.args); code != cli.ExitOK {
				t.Fatalf("exit=%d stderr=%s", code, stderr.String())
			}
			tc.check(t, drv, stdout.String())
		})
	}
}

func TestCLI_InspectFullPipeline(t *testing.T) {
	drv := &fake.Driver{
		PlatformName: "fake",
		Windows:      fake.SampleWindows(),
		CursorX:      9,
		CursorY:      8,
	}
	app, stdout, stderr := newTestApp(t, drv)
	outDir := t.TempDir()
	if code := app.Run([]string{"inspect", "--out", outDir}); code != cli.ExitOK {
		t.Fatalf("inspect exit=%d stderr=%s stdout=%s", code, stderr.String(), stdout.String())
	}
	text := stdout.String()
	for _, want := range []string{"driver_readiness", "PASS", "desktop_capture", "full pipeline: READY"} {
		if !strings.Contains(text, want) {
			t.Fatalf("missing %q in:\n%s", want, text)
		}
	}
	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("expected inspect capture under --out")
	}

	// Stub-like platform must fail inspect and explain how to enable full pipeline.
	stubApp, stubOut, _ := newTestApp(t, &fake.Driver{PlatformName: "linux+stub"})
	if code := stubApp.Run([]string{"inspect"}); code != cli.ExitUnavailable {
		t.Fatalf("stub inspect exit=%d", code)
	}
	if !strings.Contains(stubOut.String(), "How to enable the full pipeline") {
		t.Fatalf("missing enable guidance:\n%s", stubOut.String())
	}
	if !strings.Contains(stubOut.String(), "WRONG:") {
		t.Fatalf("missing WRONG prompt callout:\n%s", stubOut.String())
	}
}

func TestCLI_UnsupportedPrompt(t *testing.T) {
	app, _, stderr := newTestApp(t, &fake.Driver{
		FailListWindows: driver.ErrUnsupported,
	})
	if code := app.Run([]string{"windows", "list"}); code != cli.ExitUnavailable {
		t.Fatalf("exit=%d", code)
	}
	msg := stderr.String()
	if !strings.Contains(msg, "Common mistake") || !strings.Contains(msg, "desktop-agent inspect") {
		t.Fatalf("unsupported prompt not user-friendly:\n%s", msg)
	}
}

func TestCLI_ServeHook(t *testing.T) {
	called := false
	app := cli.New(cli.Options{
		Stdout: &bytes.Buffer{},
		Stderr: &bytes.Buffer{},
		ServeFunc: func(ctx context.Context, args []string) error {
			called = true
			return nil
		},
	})
	if code := app.Run([]string{"serve", "--http", ":0"}); code != cli.ExitOK {
		t.Fatalf("exit=%d", code)
	}
	if !called {
		t.Fatal("serve hook not called")
	}
}

func TestCLI_UIA(t *testing.T) {
	norm := true
	drv := &fake.Driver{
		UIAWindowsOut: []driver.UIAWindow{{
			HWND: 0x40128, Title: "迅雷", Class: "Chrome_WidgetWin_0", Process: "Thunder", Visible: true,
			Rect: driver.UIARect{Left: 12, Top: 4, Right: 1012, Bottom: 724, Width: 1000, Height: 720},
		}},
		UIAElementOut: driver.UIAElement{
			Name: "\uE65F 新建任务", ControlType: "Button", Enabled: true,
			Patterns: []string{"Invoke"}, Path: []int{0, 2}, RuntimeID: []int32{42, 7},
			Selector: driver.UIASelector{HWND: 0x40128, View: "raw", Path: []int{0, 2}, RuntimeID: []int32{42, 7}},
		},
	}
	app, stdout, stderr := newTestApp(t, drv)
	if code := app.Run([]string{"--json", "uia", "windows", "--process", "thunder", "--visible", "true"}); code != cli.ExitOK {
		t.Fatalf("windows exit=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "迅雷") {
		t.Fatalf("stdout=%s", stdout.String())
	}
	stdout.Reset()
	if code := app.Run([]string{"uia", "invoke", "--hwnd", "0x40128", "--path", "0/2", "--name", "新建任务"}); code != cli.ExitOK {
		t.Fatalf("invoke exit=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Invoked via InvokePattern") {
		t.Fatalf("invoke stdout=%s", stdout.String())
	}
	if drv.UIALastSelector.HWND != 0x40128 || len(drv.UIALastSelector.Path) != 2 || drv.UIALastSelector.Path[1] != 2 {
		t.Fatalf("selector %+v", drv.UIALastSelector)
	}
	if drv.UIALastSelector.Normalize == nil || *drv.UIALastSelector.Normalize != norm {
		t.Fatalf("normalize %+v", drv.UIALastSelector.Normalize)
	}
	stdout.Reset()
	if code := app.Run([]string{"uia", "set", "--hwnd", "0x10", "--value", "https://example.com/a.zip"}); code != cli.ExitOK {
		t.Fatalf("set exit=%d stderr=%s", code, stderr.String())
	}
	if drv.UIALastValue != "https://example.com/a.zip" {
		t.Fatalf("value %q", drv.UIALastValue)
	}
	if code := app.Run([]string{"uia", "at"}); code != cli.ExitUsage {
		t.Fatalf("at usage exit=%d", code)
	}
}

func assertPNGSize(t *testing.T, path string, wantW, wantH int) {
	t.Helper()
	img := decodePNG(t, path)
	b := img.Bounds()
	if b.Dx() != wantW || b.Dy() != wantH {
		t.Fatalf("%s size=%dx%d want %dx%d", path, b.Dx(), b.Dy(), wantW, wantH)
	}
}

func decodePNG(t *testing.T, path string) image.Image {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func imagesEqual(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	r := a.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if a.At(x, y) != b.At(x, y) {
				return false
			}
		}
	}
	return true
}
