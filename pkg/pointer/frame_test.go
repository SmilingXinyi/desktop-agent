package pointer

import (
	"context"
	"errors"
	"image"
	"testing"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver/fake"
)

func TestToScreenRetinaAndIdentity(t *testing.T) {
	retina := Frame{ImageWidth: 2880, ImageHeight: 1800, ScreenWidth: 1440, ScreenHeight: 900}
	sx, sy, err := retina.ToScreen(1440, 900)
	if err != nil {
		t.Fatal(err)
	}
	if sx != 720 || sy != 450 {
		t.Fatalf("retina got %d,%d", sx, sy)
	}

	id := Frame{ImageWidth: 100, ImageHeight: 50, ScreenWidth: 100, ScreenHeight: 50}
	for _, p := range []int{0, 1, 10, 49, 99} {
		x, _, err := id.ToScreen(p, 0)
		if err != nil {
			t.Fatal(err)
		}
		if p < 100 && x != p {
			t.Fatalf("identity x %d -> %d", p, x)
		}
	}
	_, y, err := id.ToScreen(0, 49)
	if err != nil || y != 49 {
		t.Fatalf("identity y got %d err=%v", y, err)
	}
}

func TestToScreenWindowOriginAndClamp(t *testing.T) {
	f := Frame{
		ImageWidth: 1600, ImageHeight: 1200,
		OriginX: 10, OriginY: 20,
		ScreenWidth: 800, ScreenHeight: 600,
	}
	sx, sy, err := f.ToScreen(800, 600)
	if err != nil {
		t.Fatal(err)
	}
	if sx != 410 || sy != 320 {
		t.Fatalf("origin got %d,%d", sx, sy)
	}

	sx, sy, err = f.ToScreen(-40, 5000)
	if err != nil {
		t.Fatal(err)
	}
	if sx != 10 || sy != 20+600-1 {
		t.Fatalf("clamp got %d,%d", sx, sy)
	}
}

func TestWithView(t *testing.T) {
	base := Frame{ImageWidth: 400, ImageHeight: 200, ScreenWidth: 200, ScreenHeight: 100}
	view, err := base.WithView(100, 50)
	if err != nil {
		t.Fatal(err)
	}
	sx, sy, err := view.ToScreen(50, 25)
	if err != nil {
		t.Fatal(err)
	}
	if sx != 101 || sy != 51 {
		t.Fatalf("view got %d,%d", sx, sy)
	}
	if _, err := base.WithView(10, 0); err == nil {
		t.Fatal("expected partial view error")
	}
	same, err := base.WithView(0, 0)
	if err != nil || same != base {
		t.Fatalf("keep image size: %+v err=%v", same, err)
	}
}

func TestResolveRequiresFrame(t *testing.T) {
	_, err := Resolve(nil, nil, 0, 0)
	if !errors.Is(err, driver.ErrInvalidArgument) {
		t.Fatalf("err=%v", err)
	}
	var session Session
	_, err = Resolve(&session, nil, 0, 0)
	if !errors.Is(err, driver.ErrInvalidArgument) {
		t.Fatalf("empty session err=%v", err)
	}
	stored := Frame{ImageWidth: 20, ImageHeight: 10, ScreenWidth: 10, ScreenHeight: 5}
	session.Store(stored)
	got, err := Resolve(&session, nil, 0, 0)
	if err != nil || got != stored {
		t.Fatalf("session got %+v err=%v", got, err)
	}
	override := Frame{ImageWidth: 8, ImageHeight: 4, ScreenWidth: 8, ScreenHeight: 4}
	got, err = Resolve(&session, &override, 0, 0)
	if err != nil || got != override {
		t.Fatalf("override got %+v err=%v", got, err)
	}
}

func TestFrameFromImageAndScreenRect(t *testing.T) {
	drv := &fake.Driver{
		ImageScale: 2,
		Displays: []driver.Display{{
			Index:   0,
			Bounds:  driver.Rect{X: 100, Y: 50, Width: 200, Height: 100},
			Primary: true,
		}},
		Windows: fake.SampleWindows(),
	}
	ctx := context.Background()
	screen, err := ScreenRect(ctx, drv, "display", 0, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	img, err := drv.CaptureDisplay(ctx, 0, driver.CaptureOptions{})
	if err != nil {
		t.Fatal(err)
	}
	frame, err := FrameFromImage(img, screen)
	if err != nil {
		t.Fatal(err)
	}
	if frame.ImageWidth != 400 || frame.ImageHeight != 200 || frame.OriginX != 100 || frame.ScreenWidth != 200 {
		t.Fatalf("frame=%+v", frame)
	}

	win, err := ScreenRect(ctx, drv, "window", 0, nil, "win:1")
	if err != nil {
		t.Fatal(err)
	}
	if win.X != 10 || win.Y != 20 || win.Width != 800 || win.Height != 600 {
		t.Fatalf("window rect=%+v", win)
	}

	rect := &driver.Rect{X: 3, Y: 4, Width: 30, Height: 40}
	got, err := ScreenRect(ctx, drv, "rect", 0, rect, "")
	if err != nil || got != *rect {
		t.Fatalf("rect=%+v err=%v", got, err)
	}
	if _, err := ScreenRect(ctx, drv, "nope", 0, nil, ""); !errors.Is(err, driver.ErrInvalidArgument) {
		t.Fatalf("mode err=%v", err)
	}
	if _, err := FrameFromImage(nil, screen); !errors.Is(err, driver.ErrInvalidArgument) {
		t.Fatalf("nil image err=%v", err)
	}
	if _, err := FrameFromImage(image.NewRGBA(image.Rect(0, 0, 0, 0)), screen); err == nil {
		t.Fatal("expected empty image error")
	}
}

func TestClickMoveDrag(t *testing.T) {
	drv := &fake.Driver{}
	frame := Frame{ImageWidth: 2880, ImageHeight: 1800, ScreenWidth: 1440, ScreenHeight: 900}
	ctx := context.Background()

	sx, sy, err := Click(ctx, drv, frame, 1440, 900, "", true)
	if err != nil {
		t.Fatal(err)
	}
	if sx != 720 || sy != 450 {
		t.Fatalf("click screen %d,%d", sx, sy)
	}
	if drv.CursorX != 720 || drv.CursorY != 450 {
		t.Fatalf("cursor=%d,%d", drv.CursorX, drv.CursorY)
	}
	if len(drv.Clicks) != 1 || drv.Clicks[0].Button != driver.MouseLeft || !drv.Clicks[0].Double {
		t.Fatalf("clicks=%v", drv.Clicks)
	}

	sx, sy, err = Move(ctx, drv, frame, 0, 0, true)
	if err != nil || sx != 0 || sy != 0 || !drv.Moves[len(drv.Moves)-1].Smooth {
		t.Fatalf("move %d,%d smooth=%v err=%v", sx, sy, drv.Moves, err)
	}

	x1, y1, x2, y2, err := Drag(ctx, drv, frame, 0, 0, 2879, 1799, driver.MouseRight)
	if err != nil {
		t.Fatal(err)
	}
	if x1 != 0 || y1 != 0 || x2 != 1439 || y2 != 899 {
		t.Fatalf("drag %d,%d -> %d,%d", x1, y1, x2, y2)
	}
	if len(drv.Drags) != 1 || drv.Drags[0].Button != driver.MouseRight {
		t.Fatalf("drags=%v", drv.Drags)
	}
}
