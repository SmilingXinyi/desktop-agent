package driver_test

import (
	"context"
	"errors"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
)

// Integration checks against the real platform driver.
// With CGO_ENABLED=0 these skip via ErrUnsupported / stub platform.
func TestIntegration_ListDisplaysAndCaptureDesktop(t *testing.T) {
	drv := driver.New()
	defer drv.Close()
	ctx := context.Background()

	if strings.Contains(drv.Platform(), "stub") {
		t.Skip("stub driver; rebuild with CGO_ENABLED=1 for integration")
	}

	displays, err := drv.ListDisplays(ctx)
	if err != nil {
		if errors.Is(err, driver.ErrUnsupported) {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	if len(displays) == 0 {
		t.Fatal("no displays")
	}

	img, err := drv.CaptureDisplay(ctx, displays[0].Index, driver.CaptureOptions{})
	if err != nil {
		// Bare Xvfb without a compositor/WM often returns EOF from screenshot backends.
		t.Skipf("desktop capture unavailable in this environment: %v", err)
	}
	b := img.Bounds()
	if b.Dx() < 2 || b.Dy() < 2 {
		t.Fatalf("desktop capture too small: %v", b)
	}
	t.Logf("desktop capture %dx%d on display %d", b.Dx(), b.Dy(), displays[0].Index)

	withCursor, err := drv.CaptureDisplay(ctx, displays[0].Index, driver.CaptureOptions{IncludeCursor: true})
	if err != nil {
		t.Fatalf("capture with cursor: %v", err)
	}
	cb := withCursor.Bounds()
	if cb.Dx() != b.Dx() || cb.Dy() != b.Dy() {
		t.Fatalf("cursor capture size=%v want %v", cb, b)
	}
}

func TestIntegration_WindowListGetAndCapture(t *testing.T) {
	drv := driver.New()
	defer drv.Close()
	ctx := context.Background()

	if strings.Contains(drv.Platform(), "stub") {
		t.Skip("stub driver; rebuild with CGO_ENABLED=1 for integration")
	}

	list, err := drv.ListWindows(ctx)
	if err != nil {
		if errors.Is(err, driver.ErrUnsupported) {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	if len(list) == 0 {
		t.Skip("no windows available in this environment")
	}

	win := list[0]
	got, err := drv.GetWindow(ctx, win.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != win.ID {
		t.Fatalf("get id=%s want %s", got.ID, win.ID)
	}

	// Focus/select best-effort (may fail under headless sessions).
	if err := drv.FocusWindow(ctx, win.ID); err != nil {
		t.Logf("focus skipped: %v", err)
	}

	img, err := drv.CaptureWindow(ctx, win.ID, driver.CaptureOptions{})
	if err != nil {
		t.Logf("window capture skipped: %v", err)
		return
	}
	b := img.Bounds()
	if b.Dx() < 1 || b.Dy() < 1 {
		t.Fatalf("window capture empty: %v", b)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "window.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	// Keep dependency-free: encode via image.Image bounds check only.
	_ = image.Image(img)
	t.Logf("captured window %s (%dx%d) title=%q", win.ID, b.Dx(), b.Dy(), win.Title)
}

func TestIntegration_MouseKeyboardBestEffort(t *testing.T) {
	drv := driver.New()
	defer drv.Close()
	ctx := context.Background()

	if strings.Contains(drv.Platform(), "stub") {
		t.Skip("stub driver; rebuild with CGO_ENABLED=1 for integration")
	}

	x0, y0, err := drv.CursorPosition(ctx)
	if err != nil {
		if errors.Is(err, driver.ErrUnsupported) {
			t.Skip(err)
		}
		t.Fatal(err)
	}

	targetX, targetY := x0+1, y0+1
	if err := drv.MouseMove(ctx, targetX, targetY, false); err != nil {
		t.Fatalf("mouse move: %v", err)
	}
	x1, y1, err := drv.CursorPosition(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("cursor %d,%d -> %d,%d", x0, y0, x1, y1)

	fromX, fromY := x0, y0
	toX, toY := x0+5, y0+5
	if err := drv.MouseDrag(ctx, fromX, fromY, toX, toY, driver.MouseLeft); err != nil {
		t.Fatalf("mouse drag: %v", err)
	}
	x2, y2, err := drv.CursorPosition(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("drag %d,%d -> cursor %d,%d", fromX, fromY, x2, y2)

	// Restore roughly to avoid disturbing the operator too much.
	_ = drv.MouseMove(ctx, x0, y0, false)

	if err := drv.KeyTap(ctx, "shift"); err != nil {
		t.Logf("key tap skipped: %v", err)
	}
	if err := drv.TypeText(ctx, ""); err != nil {
		t.Logf("type empty skipped: %v", err)
	}
}

func TestStub_UnsupportedContract(t *testing.T) {
	drv := driver.New()
	defer drv.Close()
	if !strings.Contains(drv.Platform(), "stub") {
		t.Skip("only asserts stub contract when CGO is disabled")
	}
	ctx := context.Background()
	if _, err := drv.ListWindows(ctx); !errors.Is(err, driver.ErrUnsupported) {
		t.Fatalf("ListWindows err=%v", err)
	}
	if _, err := drv.CaptureDisplay(ctx, 0, driver.CaptureOptions{}); !errors.Is(err, driver.ErrUnsupported) {
		t.Fatalf("CaptureDisplay err=%v", err)
	}
	if err := drv.MouseMove(ctx, 1, 1, false); !errors.Is(err, driver.ErrUnsupported) {
		t.Fatalf("MouseMove err=%v", err)
	}
}
