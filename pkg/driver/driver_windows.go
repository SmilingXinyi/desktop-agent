//go:build windows && cgo

package driver

import (
	"context"
	"fmt"
	"image"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32                   = windows.NewLazySystemDLL("user32.dll")
	procEnumWindows          = user32.NewProc("EnumWindows")
	procIsWindowVisible      = user32.NewProc("IsWindowVisible")
	procGetWindowTextW       = user32.NewProc("GetWindowTextW")
	procGetWindowTextLengthW = user32.NewProc("GetWindowTextLengthW")
	procGetWindowRect        = user32.NewProc("GetWindowRect")
	procGetWindowThreadProc  = user32.NewProc("GetWindowThreadProcessId")
	procGetForegroundWindow  = user32.NewProc("GetForegroundWindow")
	procSetForegroundWindow  = user32.NewProc("SetForegroundWindow")
	procShowWindow           = user32.NewProc("ShowWindow")
	procSetWindowPos         = user32.NewProc("SetWindowPos")
	procIsIconic             = user32.NewProc("IsIconic")
)

const (
	swRestore     = 9
	hwndTopmost   = ^uintptr(0) // HWND_TOPMOST (-1)
	hwndNotopmost = ^uintptr(1) // HWND_NOTOPMOST (-2)
	swpNoMove     = 0x0002
	swpNoSize     = 0x0001
	swpShowWindow = 0x0040
)

// New returns the Windows driver.
func New() Driver {
	return &windowsDriver{ops: robotgoOps{}}
}

type windowsDriver struct {
	base
	ops robotgoOps
}

func (d *windowsDriver) Platform() string { return "windows" }
func (d *windowsDriver) Close() error     { return d.closeUIA() }

func (d *windowsDriver) ListWindows(ctx context.Context) ([]Window, error) {
	_ = ctx
	var out []Window
	cb := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		if !isWindowVisible(hwnd) {
			return 1
		}
		title := windowText(hwnd)
		if strings.TrimSpace(title) == "" {
			return 1
		}
		pid := windowPID(hwnd)
		bounds, ok := windowRect(hwnd)
		if !ok {
			return 1
		}
		out = append(out, Window{
			ID:       hwndID(hwnd),
			Title:    title,
			PID:      pid,
			Bounds:   bounds,
			Focused:  hwnd == foregroundWindow(),
			Visible:  true,
			OnScreen: bounds.Width > 0 && bounds.Height > 0,
		})
		return 1
	})
	procEnumWindows.Call(cb, 0)
	return out, nil
}

func (d *windowsDriver) GetWindow(ctx context.Context, id WindowID) (*Window, error) {
	hwnd, err := parseHwnd(id)
	if err != nil {
		return nil, err
	}
	list, err := d.ListWindows(ctx)
	if err != nil {
		return nil, err
	}
	for i := range list {
		if list[i].ID == hwndID(hwnd) {
			w := list[i]
			return &w, nil
		}
	}
	return nil, ErrNotFound
}

func (d *windowsDriver) FocusWindow(ctx context.Context, id WindowID) error {
	_ = ctx
	hwnd, err := parseHwnd(id)
	if err != nil {
		return err
	}
	if isIconic(hwnd) {
		procShowWindow.Call(hwnd, swRestore)
	}
	r, _, _ := procSetForegroundWindow.Call(hwnd)
	if r == 0 {
		// Fallback via robotgo / PID
		pid := windowPID(hwnd)
		if err := d.ops.focusPID(pid); err != nil {
			return fmt.Errorf("driver: focus window: %w", err)
		}
	}
	return nil
}

func (d *windowsDriver) LockWindow(ctx context.Context, id WindowID) error {
	if _, err := d.GetWindow(ctx, id); err != nil {
		return err
	}
	if err := d.FocusWindow(ctx, id); err != nil {
		return err
	}
	hwnd, err := parseHwnd(id)
	if err != nil {
		return err
	}
	// Keep window above others while locked.
	procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpShowWindow)
	d.setLocked(id)
	return nil
}

func (d *windowsDriver) UnlockWindow(ctx context.Context) error {
	_ = ctx
	id, ok := d.getLocked()
	if ok {
		if hwnd, err := parseHwnd(id); err == nil {
			procSetWindowPos.Call(hwnd, hwndNotopmost, 0, 0, 0, 0, swpNoMove|swpNoSize|swpShowWindow)
		}
	}
	d.clearLocked()
	return nil
}

func (d *windowsDriver) LockedWindow(ctx context.Context) (*Window, error) {
	id, ok := d.getLocked()
	if !ok {
		return nil, ErrNotLocked
	}
	return d.GetWindow(ctx, id)
}

func (d *windowsDriver) ListDisplays(ctx context.Context) ([]Display, error) {
	return d.ops.listDisplays(ctx)
}
func (d *windowsDriver) CaptureDisplay(ctx context.Context, i int, opts CaptureOptions) (image.Image, error) {
	return captureDisplayWithCursor(ctx, d, d.ListDisplays, d.ops.captureDisplay, i, opts)
}
func (d *windowsDriver) CaptureRect(ctx context.Context, r image.Rectangle, opts CaptureOptions) (image.Image, error) {
	img, err := d.ops.captureRect(ctx, r)
	if err != nil {
		return nil, err
	}
	return applyCursorOption(ctx, d, img, FromImageRect(r), opts)
}
func (d *windowsDriver) CaptureWindow(ctx context.Context, id WindowID, opts CaptureOptions) (image.Image, error) {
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

func (d *windowsDriver) MouseMove(ctx context.Context, x, y int, smooth bool) error {
	return d.ops.mouseMove(ctx, x, y, smooth)
}
func (d *windowsDriver) MouseClick(ctx context.Context, b MouseButton, double bool) error {
	return d.ops.mouseClick(ctx, b, double)
}
func (d *windowsDriver) MouseDown(ctx context.Context, b MouseButton) error {
	return d.ops.mouseDown(ctx, b)
}
func (d *windowsDriver) MouseUp(ctx context.Context, b MouseButton) error {
	return d.ops.mouseUp(ctx, b)
}
func (d *windowsDriver) MouseDrag(ctx context.Context, fromX, fromY, toX, toY int, b MouseButton) error {
	return d.ops.mouseDrag(ctx, fromX, fromY, toX, toY, b)
}
func (d *windowsDriver) MouseScroll(ctx context.Context, dx, dy int) error {
	return d.ops.mouseScroll(ctx, dx, dy)
}
func (d *windowsDriver) CursorPosition(ctx context.Context) (int, int, error) {
	return d.ops.cursorPosition(ctx)
}
func (d *windowsDriver) KeyTap(ctx context.Context, key string, mods ...string) error {
	return d.ops.keyTap(ctx, key, mods...)
}
func (d *windowsDriver) KeyToggle(ctx context.Context, key string, down bool) error {
	return d.ops.keyToggle(ctx, key, down)
}
func (d *windowsDriver) TypeText(ctx context.Context, text string) error {
	return d.ops.typeText(ctx, text)
}
func (d *windowsDriver) OpenApp(ctx context.Context, opts OpenAppOptions) error {
	return openApp(ctx, opts)
}
func (d *windowsDriver) Exec(ctx context.Context, opts ExecOptions) (ExecResult, error) {
	return runExec(ctx, opts)
}

func hwndID(hwnd uintptr) WindowID {
	return WindowID(fmt.Sprintf("hwnd:%d", hwnd))
}

func parseHwnd(id WindowID) (uintptr, error) {
	s := string(id)
	if !strings.HasPrefix(s, "hwnd:") {
		// Allow raw numeric handle.
		n, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return 0, ErrInvalidArgument
		}
		return uintptr(n), nil
	}
	n, err := strconv.ParseUint(strings.TrimPrefix(s, "hwnd:"), 10, 64)
	if err != nil {
		return 0, ErrInvalidArgument
	}
	return uintptr(n), nil
}

func isWindowVisible(hwnd uintptr) bool {
	r, _, _ := procIsWindowVisible.Call(hwnd)
	return r != 0
}

func isIconic(hwnd uintptr) bool {
	r, _, _ := procIsIconic.Call(hwnd)
	return r != 0
}

func foregroundWindow() uintptr {
	r, _, _ := procGetForegroundWindow.Call()
	return r
}

func windowText(hwnd uintptr) string {
	l, _, _ := procGetWindowTextLengthW.Call(hwnd)
	if l == 0 {
		return ""
	}
	buf := make([]uint16, l+1)
	procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), l+1)
	return windows.UTF16ToString(buf)
}

func windowPID(hwnd uintptr) int {
	var pid uint32
	procGetWindowThreadProc.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	return int(pid)
}

type rect struct {
	Left, Top, Right, Bottom int32
}

func windowRect(hwnd uintptr) (Rect, bool) {
	var r rect
	ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	if ok == 0 {
		return Rect{}, false
	}
	return Rect{
		X:      int(r.Left),
		Y:      int(r.Top),
		Width:  int(r.Right - r.Left),
		Height: int(r.Bottom - r.Top),
	}, true
}
