package driver

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/SmilingXinyi/desktop-agent/pkg/uia"
)

func TestUIAUnsupportedOffWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("UI Automation is implemented on Windows")
	}
	d := New()
	t.Cleanup(func() { _ = d.Close() })
	ctx := context.Background()
	if _, err := d.UIAWindows(ctx, UIAWindowQuery{}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("windows: %v", err)
	}
	if _, err := d.UIADump(ctx, UIADumpRequest{Process: "thunder"}); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("dump: %v", err)
	}
	if _, err := d.UIAElementAt(ctx, 1, 2); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("at: %v", err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := d.UIADump(ctx, UIADumpRequest{}); err == nil {
		t.Fatal("dump after close should fail")
	}
}

func TestParseUIAView(t *testing.T) {
	if _, err := parseUIAView("sideways"); !errors.Is(err, ErrInvalidArgument) {
		t.Fatalf("view: %v", err)
	}
	v, err := parseUIAView("")
	if err != nil || viewName(v) != "raw" {
		t.Fatalf("default view %v %v", v, err)
	}
	if on := normalizeOn(nil); !on {
		t.Fatal("normalize defaults on")
	}
	off := false
	if normalizeOn(&off) {
		t.Fatal("explicit false")
	}
}

func TestMapUIANotFoundAndNUL(t *testing.T) {
	win := mapUIA(fmt.Errorf("uia: no window matches: %w", uia.ErrNotFound))
	if !errors.Is(win, ErrNotFound) || errors.Is(win, ErrElementNotFound) {
		t.Fatalf("window: %v", win)
	}
	if strings.Contains(win.Error(), "element not found") {
		t.Fatalf("window message: %v", win)
	}

	el := mapUIA(missElement(uia.ErrNotFound))
	if !errors.Is(el, ErrElementNotFound) || errors.Is(el, ErrNotFound) {
		t.Fatalf("element: %v", el)
	}
	if !strings.Contains(el.Error(), "element not found") || strings.Contains(el.Error(), "window not found") {
		t.Fatalf("element message: %v", el)
	}
	if missElement(nil) != nil {
		t.Fatal("nil miss")
	}
	other := errors.New("uia: boom")
	if missElement(other) != other {
		t.Fatal("non-notfound should pass through")
	}

	nul := mapUIA(uia.ErrInvalidString)
	if !errors.Is(nul, ErrInvalidArgument) || !strings.Contains(nul.Error(), "NUL") {
		t.Fatalf("nul: %v", nul)
	}
}
