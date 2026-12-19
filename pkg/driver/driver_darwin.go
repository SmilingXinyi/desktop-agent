//go:build darwin && cgo

package driver

/*
#cgo LDFLAGS: -framework CoreGraphics -framework CoreFoundation
#include <CoreGraphics/CoreGraphics.h>
#include <CoreFoundation/CoreFoundation.h>
#include <stdlib.h>

static CFArrayRef copyWindowList(void) {
	return CGWindowListCopyWindowInfo(
		kCGWindowListOptionOnScreenOnly | kCGWindowListExcludeDesktopElements,
		kCGNullWindowID
	);
}

static long long dictInt64(CFDictionaryRef dict, CFStringRef key) {
	CFNumberRef num = (CFNumberRef)CFDictionaryGetValue(dict, key);
	if (num == NULL) {
		return 0;
	}
	long long v = 0;
	CFNumberGetValue(num, kCFNumberLongLongType, &v);
	return v;
}

static char* dictCString(CFDictionaryRef dict, CFStringRef key) {
	CFStringRef s = (CFStringRef)CFDictionaryGetValue(dict, key);
	if (s == NULL) {
		return NULL;
	}
	CFIndex len = CFStringGetLength(s);
	CFIndex max = CFStringGetMaximumSizeForEncoding(len, kCFStringEncodingUTF8) + 1;
	char *buf = (char*)malloc((size_t)max);
	if (buf == NULL) {
		return NULL;
	}
	if (!CFStringGetCString(s, buf, max, kCFStringEncodingUTF8)) {
		free(buf);
		return NULL;
	}
	return buf;
}

static int dictBounds(CFDictionaryRef dict, double *x, double *y, double *w, double *h) {
	CFDictionaryRef b = (CFDictionaryRef)CFDictionaryGetValue(dict, kCGWindowBounds);
	if (b == NULL) {
		return 0;
	}
	CGRect r;
	if (!CGRectMakeWithDictionaryRepresentation(b, &r)) {
		return 0;
	}
	*x = r.origin.x;
	*y = r.origin.y;
	*w = r.size.width;
	*h = r.size.height;
	return 1;
}
*/
import "C"

import (
	"context"
	"fmt"
	"image"
	"strconv"
	"strings"
	"unsafe"
)

// New returns the macOS driver.
func New() Driver {
	return &darwinDriver{ops: robotgoOps{}}
}

type darwinDriver struct {
	base
	ops robotgoOps
}

func (d *darwinDriver) Platform() string { return "darwin" }
func (d *darwinDriver) Close() error     { return d.closeUIA() }

func (d *darwinDriver) ListWindows(ctx context.Context) ([]Window, error) {
	_ = ctx
	cfArray := C.copyWindowList()
	if cfArray == 0 {
		return nil, fmt.Errorf("driver: CGWindowListCopyWindowInfo failed")
	}
	defer C.CFRelease(C.CFTypeRef(cfArray))

	count := int(C.CFArrayGetCount(cfArray))
	out := make([]Window, 0, count)
	for i := 0; i < count; i++ {
		dict := C.CFDictionaryRef(C.CFArrayGetValueAtIndex(cfArray, C.CFIndex(i)))
		w, ok := parseCGWindow(dict)
		if !ok {
			continue
		}
		out = append(out, w)
	}
	return out, nil
}

func (d *darwinDriver) GetWindow(ctx context.Context, id WindowID) (*Window, error) {
	list, err := d.ListWindows(ctx)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].ID == id {
			w := list[i]
			return &w, nil
		}
	}
	return nil, ErrNotFound
}

func (d *darwinDriver) FocusWindow(ctx context.Context, id WindowID) error {
	w, err := d.GetWindow(ctx, id)
	if err != nil {
		return err
	}
	return d.ops.focusPID(w.PID)
}

func (d *darwinDriver) LockWindow(ctx context.Context, id WindowID) error {
	if _, err := d.GetWindow(ctx, id); err != nil {
		return err
	}
	if err := d.FocusWindow(ctx, id); err != nil {
		return err
	}
	d.setLocked(id)
	return nil
}

func (d *darwinDriver) UnlockWindow(ctx context.Context) error {
	_ = ctx
	d.clearLocked()
	return nil
}

func (d *darwinDriver) LockedWindow(ctx context.Context) (*Window, error) {
	id, ok := d.getLocked()
	if !ok {
		return nil, ErrNotLocked
	}
	return d.GetWindow(ctx, id)
}

func (d *darwinDriver) ListDisplays(ctx context.Context) ([]Display, error) {
	return d.ops.listDisplays(ctx)
}
func (d *darwinDriver) CaptureDisplay(ctx context.Context, i int, opts CaptureOptions) (image.Image, error) {
	return captureDisplayWithCursor(ctx, d, d.ListDisplays, d.ops.captureDisplay, i, opts)
}
func (d *darwinDriver) CaptureRect(ctx context.Context, r image.Rectangle, opts CaptureOptions) (image.Image, error) {
	img, err := d.ops.captureRect(ctx, r)
	if err != nil {
		return nil, err
	}
	return applyCursorOption(ctx, d, img, FromImageRect(r), opts)
}
func (d *darwinDriver) CaptureWindow(ctx context.Context, id WindowID, opts CaptureOptions) (image.Image, error) {
	w, err := d.GetWindow(ctx, id)
	if err != nil {
		return nil, err
	}
	img, err := d.ops.captureRect(ctx, w.Bounds.ToImageRect())
	if err != nil {
		return nil, err
	}
	return applyCursorOption(ctx, d, img, w.Bounds, opts)
}

func (d *darwinDriver) MouseMove(ctx context.Context, x, y int, smooth bool) error {
	return d.ops.mouseMove(ctx, x, y, smooth)
}
func (d *darwinDriver) MouseClick(ctx context.Context, b MouseButton, double bool) error {
	return d.ops.mouseClick(ctx, b, double)
}
func (d *darwinDriver) MouseDown(ctx context.Context, b MouseButton) error {
	return d.ops.mouseDown(ctx, b)
}
func (d *darwinDriver) MouseUp(ctx context.Context, b MouseButton) error {
	return d.ops.mouseUp(ctx, b)
}
func (d *darwinDriver) MouseDrag(ctx context.Context, fromX, fromY, toX, toY int, b MouseButton) error {
	return d.ops.mouseDrag(ctx, fromX, fromY, toX, toY, b)
}
func (d *darwinDriver) MouseScroll(ctx context.Context, dx, dy int) error {
	return d.ops.mouseScroll(ctx, dx, dy)
}
func (d *darwinDriver) CursorPosition(ctx context.Context) (int, int, error) {
	return d.ops.cursorPosition(ctx)
}
func (d *darwinDriver) KeyTap(ctx context.Context, key string, mods ...string) error {
	return d.ops.keyTap(ctx, key, mods...)
}
func (d *darwinDriver) KeyToggle(ctx context.Context, key string, down bool) error {
	return d.ops.keyToggle(ctx, key, down)
}
func (d *darwinDriver) TypeText(ctx context.Context, text string) error {
	return d.ops.typeText(ctx, text)
}
func (d *darwinDriver) OpenApp(ctx context.Context, opts OpenAppOptions) error {
	return openApp(ctx, opts)
}
func (d *darwinDriver) Exec(ctx context.Context, opts ExecOptions) (ExecResult, error) {
	return runExec(ctx, opts)
}

func parseCGWindow(dict C.CFDictionaryRef) (Window, bool) {
	number := int(C.dictInt64(dict, C.kCGWindowNumber))
	pid := int(C.dictInt64(dict, C.kCGWindowOwnerPID))
	layer := int(C.dictInt64(dict, C.kCGWindowLayer))
	if layer != 0 || number == 0 {
		return Window{}, false
	}

	title := cfGoString(C.dictCString(dict, C.kCGWindowName))
	owner := cfGoString(C.dictCString(dict, C.kCGWindowOwnerName))
	if strings.TrimSpace(title) == "" && strings.TrimSpace(owner) == "" {
		return Window{}, false
	}

	var x, y, w, h C.double
	if C.dictBounds(dict, &x, &y, &w, &h) == 0 {
		return Window{}, false
	}
	bounds := Rect{X: int(x), Y: int(y), Width: int(w), Height: int(h)}
	if bounds.Width < 2 || bounds.Height < 2 {
		return Window{}, false
	}
	if title == "" {
		title = owner
	}
	return Window{
		ID:       WindowID(fmt.Sprintf("cg:%d", number)),
		Title:    title,
		Owner:    owner,
		PID:      pid,
		Bounds:   bounds,
		Visible:  true,
		OnScreen: true,
	}, true
}

func cfGoString(p *C.char) string {
	if p == nil {
		return ""
	}
	defer C.free(unsafe.Pointer(p))
	return C.GoString(p)
}

func parseCGID(id WindowID) (int, error) {
	s := string(id)
	if !strings.HasPrefix(s, "cg:") {
		return 0, ErrInvalidArgument
	}
	n, err := strconv.Atoi(strings.TrimPrefix(s, "cg:"))
	if err != nil {
		return 0, ErrInvalidArgument
	}
	return n, nil
}
