package remote_test

import (
	"context"
	"errors"
	"fmt"
	"image"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SmilingXinyi/desktop-agent/config"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver/fake"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver/remote"
	"github.com/SmilingXinyi/desktop-agent/pkg/pointer"
	httpserver "github.com/SmilingXinyi/desktop-agent/pkg/server/http"
)

func TestRemoteDriverAgainstHTTP(t *testing.T) {
	fakeDrv := &fake.Driver{
		PlatformName: "fake",
		Windows:      fake.SampleWindows(),
		CursorX:      11,
		CursorY:      22,
	}
	cfg := config.Default()
	cfg.Security.Token = "secret"
	httpSrv := httpserver.New(cfg, fakeDrv)
	ts := httptest.NewServer(httpSrv.Handler())
	t.Cleanup(ts.Close)

	drv, err := remote.New(remote.Config{
		BaseURL:    ts.URL,
		Token:      "secret",
		HTTPClient: ts.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	list, err := drv.ListWindows(ctx)
	if err != nil {
		t.Fatalf("ListWindows: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("windows=%d", len(list))
	}

	if err := drv.FocusWindow(ctx, "win:1"); err != nil {
		t.Fatalf("FocusWindow: %v", err)
	}
	if err := drv.LockWindow(ctx, "win:1"); err != nil {
		t.Fatalf("LockWindow: %v", err)
	}
	locked, err := drv.LockedWindow(ctx)
	if err != nil || locked.ID != "win:1" {
		t.Fatalf("LockedWindow: %+v err=%v", locked, err)
	}

	if err := drv.MouseMove(ctx, 100, 200, false); err != nil {
		t.Fatalf("MouseMove: %v", err)
	}
	x, y, err := drv.CursorPosition(ctx)
	if err != nil || x != 100 || y != 200 {
		t.Fatalf("CursorPosition=%d,%d err=%v", x, y, err)
	}
	if err := drv.MouseMove(ctx, 150, 250, true); err != nil {
		t.Fatalf("MouseMove smooth: %v", err)
	}
	if len(fakeDrv.Moves) < 2 || !fakeDrv.Moves[len(fakeDrv.Moves)-1].Smooth {
		t.Fatalf("moves=%v", fakeDrv.Moves)
	}
	if err := drv.TypeText(ctx, "hi"); err != nil {
		t.Fatalf("TypeText: %v", err)
	}
	if len(fakeDrv.Typed) != 1 || fakeDrv.Typed[0] != "hi" {
		t.Fatalf("typed=%v", fakeDrv.Typed)
	}

	img, err := drv.CaptureDisplay(ctx, 0, driver.CaptureOptions{})
	if err != nil {
		t.Fatalf("CaptureDisplay: %v", err)
	}
	if img.Bounds().Empty() {
		t.Fatal("empty capture")
	}

	scale, err := drv.ScreenScale(ctx)
	if err != nil {
		t.Fatalf("ScreenScale: %v", err)
	}
	if scale.Coords != "physical" || scale.Factor <= 0 {
		t.Fatalf("scale=%+v", scale)
	}

	_, err = drv.GetWindow(ctx, "missing")
	if !errors.Is(err, driver.ErrNotFound) {
		t.Fatalf("GetWindow missing: %v", err)
	}

	if err := drv.KeyTap(ctx, "a", "ctrl"); err != nil {
		t.Fatal(err)
	}
	if err := drv.FireShortcut(ctx, "ctrl+shift+s"); err != nil {
		t.Fatal(err)
	}
	if len(fakeDrv.Tapped) < 2 {
		t.Fatalf("tapped=%v", fakeDrv.Tapped)
	}
	if err := drv.OpenApp(ctx, driver.OpenAppOptions{Name: "notepad"}); err != nil {
		t.Fatal(err)
	}
	if len(fakeDrv.Opened) != 1 || fakeDrv.Opened[0].Name != "notepad" {
		t.Fatalf("opened=%v", fakeDrv.Opened)
	}
	res, err := drv.Exec(ctx, driver.ExecOptions{Shell: "echo hi", Detach: true})
	if err != nil {
		t.Fatalf("Exec: %v", err)
	}
	if !res.Detached || len(fakeDrv.Execs) != 1 || !fakeDrv.Execs[0].Detach {
		t.Fatalf("exec res=%+v execs=%v", res, fakeDrv.Execs)
	}

	bad, err := remote.New(remote.Config{BaseURL: ts.URL, Token: "wrong", HTTPClient: ts.Client()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bad.ListWindows(ctx); err == nil {
		t.Fatal("expected unauthorized")
	}
}

func TestRemoteClickImageForwardsToAgent(t *testing.T) {
	fakeDrv := &fake.Driver{
		ImageScale: 2,
		Displays: []driver.Display{{
			Index:   0,
			Bounds:  driver.Rect{X: 100, Y: 50, Width: 200, Height: 100},
			Primary: true,
		}},
	}
	httpSrv := httpserver.New(config.Default(), fakeDrv)
	ts := httptest.NewServer(httpSrv.Handler())
	t.Cleanup(ts.Close)

	drv, err := remote.New(remote.Config{BaseURL: ts.URL, HTTPClient: ts.Client()})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := drv.CaptureDisplay(ctx, 0, driver.CaptureOptions{}); err != nil {
		t.Fatal(err)
	}
	// Image pixel (0,0) must be mapped by the remote agent (origin 100,50),
	// not treated as a raw mouse coordinate and not mapped twice.
	out, err := drv.ClickImage(ctx, pointer.ClickInput{X: 0, Y: 0, Button: driver.MouseLeft})
	if err != nil {
		t.Fatal(err)
	}
	if out.ScreenX != 100 || out.ScreenY != 50 {
		t.Fatalf("mapped=%+v", out)
	}
	if fakeDrv.CursorX != 100 || fakeDrv.CursorY != 50 {
		t.Fatalf("cursor=%d,%d moves=%v", fakeDrv.CursorX, fakeDrv.CursorY, fakeDrv.Moves)
	}
	if len(fakeDrv.Clicks) != 1 {
		t.Fatalf("clicks=%v", fakeDrv.Clicks)
	}

	moved, err := drv.MoveImage(ctx, pointer.MoveInput{X: 0, Y: 0, Smooth: true})
	if err != nil || moved.ScreenX != 100 || !fakeDrv.Moves[len(fakeDrv.Moves)-1].Smooth {
		t.Fatalf("move=%+v err=%v moves=%v", moved, err, fakeDrv.Moves)
	}
	dragged, err := drv.DragImage(ctx, pointer.DragInput{FromX: 0, FromY: 0, ToX: 399, ToY: 199})
	if err != nil {
		t.Fatal(err)
	}
	if dragged.FromScreenX != 100 || dragged.ToScreenX != 299 || dragged.ToScreenY != 149 {
		t.Fatalf("drag=%+v", dragged)
	}
}

func TestRemoteCaptureRect(t *testing.T) {
	fakeDrv := &fake.Driver{}
	httpSrv := httpserver.New(config.Default(), fakeDrv)
	ts := httptest.NewServer(httpSrv.Handler())
	t.Cleanup(ts.Close)

	drv, err := remote.New(remote.Config{BaseURL: ts.URL, HTTPClient: ts.Client()})
	if err != nil {
		t.Fatal(err)
	}
	img, err := drv.CaptureRect(context.Background(), image.Rect(0, 0, 40, 30), driver.CaptureOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 40 || img.Bounds().Dy() != 30 {
		t.Fatalf("bounds=%v", img.Bounds())
	}
}

func TestRemoteCaptureIncludeCursor(t *testing.T) {
	fakeDrv := &fake.Driver{CursorX: 8, CursorY: 9}
	httpSrv := httpserver.New(config.Default(), fakeDrv)
	ts := httptest.NewServer(httpSrv.Handler())
	t.Cleanup(ts.Close)

	drv, err := remote.New(remote.Config{BaseURL: ts.URL, HTTPClient: ts.Client()})
	if err != nil {
		t.Fatal(err)
	}
	plain, err := drv.CaptureDisplay(context.Background(), 0, driver.CaptureOptions{})
	if err != nil {
		t.Fatal(err)
	}
	withCursor, err := drv.CaptureDisplay(context.Background(), 0, driver.CaptureOptions{IncludeCursor: true})
	if err != nil {
		t.Fatal(err)
	}
	if plain.At(8, 9) == withCursor.At(8, 9) {
		t.Fatal("remote include_cursor did not change the cursor pixel")
	}
}

func TestRemoteUIA(t *testing.T) {
	fakeDrv := &fake.Driver{
		UIAWindowsOut: []driver.UIAWindow{{HWND: 7, Title: "迅雷", Process: "Thunder", Visible: true}},
		UIAElementOut: driver.UIAElement{Name: "新建任务", ControlType: "Button", Patterns: []string{"Invoke"}},
	}
	httpSrv := httpserver.New(config.Default(), fakeDrv)
	ts := httptest.NewServer(httpSrv.Handler())
	t.Cleanup(ts.Close)
	drv, err := remote.New(remote.Config{BaseURL: ts.URL, HTTPClient: ts.Client()})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	yes := true
	list, err := drv.UIAWindows(ctx, driver.UIAWindowQuery{Process: "thunder", Visible: &yes})
	if err != nil || len(list) != 1 || list[0].Title != "迅雷" {
		t.Fatalf("windows %+v err=%v", list, err)
	}
	el, err := drv.UIAInvoke(ctx, driver.UIASelector{HWND: 7, Name: "新建任务", Control: "Button"})
	if err != nil || el.Name != "新建任务" {
		t.Fatalf("invoke %+v err=%v", el, err)
	}
	if fakeDrv.UIALastSelector.HWND != 7 || fakeDrv.UIALastSelector.Control != "Button" {
		t.Fatalf("selector %+v", fakeDrv.UIALastSelector)
	}
	if _, err := drv.UIASetValue(ctx, driver.UIASelector{HWND: 7, Path: []int{1}}, "https://example.com/a.zip"); err != nil {
		t.Fatal(err)
	}
	if fakeDrv.UIALastValue != "https://example.com/a.zip" {
		t.Fatalf("value %q", fakeDrv.UIALastValue)
	}

	fakeDrv.FailUIA = fmt.Errorf("%w: %v", driver.ErrElementNotFound, errors.New("uia: not found"))
	_, err = drv.UIAFind(ctx, driver.UIASelector{HWND: 7, RuntimeID: []int32{9, 9}})
	if !errors.Is(err, driver.ErrElementNotFound) || errors.Is(err, driver.ErrNotFound) {
		t.Fatalf("remote element: %v", err)
	}
	if strings.Contains(err.Error(), "window not found") {
		t.Fatalf("remote element message: %v", err)
	}

	fakeDrv.FailUIA = fmt.Errorf("%w: %v", driver.ErrInvalidArgument, errors.New("uia: string contains a NUL byte"))
	_, err = drv.UIASetValue(ctx, driver.UIASelector{HWND: 7}, "a\x00b")
	if !errors.Is(err, driver.ErrInvalidArgument) {
		t.Fatalf("remote nul: %v", err)
	}
}
