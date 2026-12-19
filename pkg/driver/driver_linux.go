//go:build linux && cgo

package driver

import (
	"context"
	"fmt"
	"image"
	"strconv"
	"strings"

	"github.com/go-vgo/robotgo"
)

// New returns the Linux (X11/Wayland best-effort) driver.
func New() Driver {
	return &linuxDriver{ops: robotgoOps{}}
}

type linuxDriver struct {
	base
	ops robotgoOps
}

func (d *linuxDriver) Platform() string { return "linux" }
func (d *linuxDriver) Close() error     { return d.closeUIA() }

func (d *linuxDriver) ListWindows(ctx context.Context) ([]Window, error) {
	_ = ctx
	if list, err := listWindowsX11(); err == nil && len(list) > 0 {
		return list, nil
	}
	return listWindowsByProcess()
}

func listWindowsByProcess() ([]Window, error) {
	procs, err := robotgo.Process()
	if err != nil {
		return nil, err
	}
	out := make([]Window, 0, len(procs))
	seen := map[int]struct{}{}
	for _, p := range procs {
		if p.Pid <= 0 {
			continue
		}
		if _, ok := seen[p.Pid]; ok {
			continue
		}
		title := strings.TrimSpace(robotgo.GetTitle(p.Pid))
		if title == "" {
			continue
		}
		x, y, w, h := robotgo.GetBounds(p.Pid)
		if w <= 0 || h <= 0 {
			continue
		}
		seen[p.Pid] = struct{}{}
		out = append(out, Window{
			ID:       WindowID(fmt.Sprintf("pid:%d", p.Pid)),
			Title:    title,
			Owner:    p.Name,
			PID:      p.Pid,
			Bounds:   Rect{X: x, Y: y, Width: w, Height: h},
			Visible:  true,
			OnScreen: true,
		})
	}
	return out, nil
}

func (d *linuxDriver) GetWindow(ctx context.Context, id WindowID) (*Window, error) {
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
	// Allow looking up by pid: when list uses xid: ids.
	if pid, err := parsePID(id); err == nil {
		for i := range list {
			if list[i].PID == pid {
				w := list[i]
				return &w, nil
			}
		}
	}
	return nil, ErrNotFound
}

func (d *linuxDriver) FocusWindow(ctx context.Context, id WindowID) error {
	if xid, err := parseXID(id); err == nil {
		if err := focusWindowX11(xid); err == nil {
			return nil
		}
	}
	w, err := d.GetWindow(ctx, id)
	if err != nil {
		return err
	}
	return d.ops.focusPID(w.PID)
}

func (d *linuxDriver) LockWindow(ctx context.Context, id WindowID) error {
	if _, err := d.GetWindow(ctx, id); err != nil {
		return err
	}
	if err := d.FocusWindow(ctx, id); err != nil {
		return err
	}
	d.setLocked(id)
	return nil
}

func (d *linuxDriver) UnlockWindow(ctx context.Context) error {
	_ = ctx
	d.clearLocked()
	return nil
}

func (d *linuxDriver) LockedWindow(ctx context.Context) (*Window, error) {
	id, ok := d.getLocked()
	if !ok {
		return nil, ErrNotLocked
	}
	return d.GetWindow(ctx, id)
}

func (d *linuxDriver) ListDisplays(ctx context.Context) ([]Display, error) {
	return d.ops.listDisplays(ctx)
}
func (d *linuxDriver) CaptureDisplay(ctx context.Context, i int, opts CaptureOptions) (image.Image, error) {
	return captureDisplayWithCursor(ctx, d, d.ListDisplays, d.ops.captureDisplay, i, opts)
}
func (d *linuxDriver) CaptureRect(ctx context.Context, r image.Rectangle, opts CaptureOptions) (image.Image, error) {
	img, err := d.ops.captureRect(ctx, r)
	if err != nil {
		return nil, err
	}
	return applyCursorOption(ctx, d, img, FromImageRect(r), opts)
}
func (d *linuxDriver) CaptureWindow(ctx context.Context, id WindowID, opts CaptureOptions) (image.Image, error) {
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

func (d *linuxDriver) MouseMove(ctx context.Context, x, y int, smooth bool) error {
	return d.ops.mouseMove(ctx, x, y, smooth)
}
func (d *linuxDriver) MouseClick(ctx context.Context, b MouseButton, double bool) error {
	return d.ops.mouseClick(ctx, b, double)
}
func (d *linuxDriver) MouseDown(ctx context.Context, b MouseButton) error {
	return d.ops.mouseDown(ctx, b)
}
func (d *linuxDriver) MouseUp(ctx context.Context, b MouseButton) error {
	return d.ops.mouseUp(ctx, b)
}
func (d *linuxDriver) MouseDrag(ctx context.Context, fromX, fromY, toX, toY int, b MouseButton) error {
	return d.ops.mouseDrag(ctx, fromX, fromY, toX, toY, b)
}
func (d *linuxDriver) MouseScroll(ctx context.Context, dx, dy int) error {
	return d.ops.mouseScroll(ctx, dx, dy)
}
func (d *linuxDriver) CursorPosition(ctx context.Context) (int, int, error) {
	return d.ops.cursorPosition(ctx)
}
func (d *linuxDriver) KeyTap(ctx context.Context, key string, mods ...string) error {
	return d.ops.keyTap(ctx, key, mods...)
}
func (d *linuxDriver) KeyToggle(ctx context.Context, key string, down bool) error {
	return d.ops.keyToggle(ctx, key, down)
}
func (d *linuxDriver) TypeText(ctx context.Context, text string) error {
	return d.ops.typeText(ctx, text)
}
func (d *linuxDriver) OpenApp(ctx context.Context, opts OpenAppOptions) error {
	return openApp(ctx, opts)
}
func (d *linuxDriver) Exec(ctx context.Context, opts ExecOptions) (ExecResult, error) {
	return runExec(ctx, opts)
}

func parsePID(id WindowID) (int, error) {
	s := string(id)
	if strings.HasPrefix(s, "pid:") {
		s = strings.TrimPrefix(s, "pid:")
	} else if strings.HasPrefix(s, "xid:") {
		return 0, ErrInvalidArgument
	}
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return 0, ErrInvalidArgument
	}
	return n, nil
}
