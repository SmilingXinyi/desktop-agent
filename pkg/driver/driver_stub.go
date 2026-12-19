//go:build !cgo

package driver

import (
	"context"
	"image"
	"runtime"
)

// New returns a stub driver when CGO is disabled.
func New() Driver {
	return &stubDriver{}
}

type stubDriver struct {
	base
}

func (d *stubDriver) Platform() string { return runtime.GOOS + "+stub" }
func (d *stubDriver) Close() error     { return d.closeUIA() }

func (d *stubDriver) ListWindows(context.Context) ([]Window, error) {
	return nil, ErrUnsupported
}
func (d *stubDriver) GetWindow(context.Context, WindowID) (*Window, error) {
	return nil, ErrUnsupported
}
func (d *stubDriver) FocusWindow(context.Context, WindowID) error { return ErrUnsupported }
func (d *stubDriver) LockWindow(context.Context, WindowID) error  { return ErrUnsupported }
func (d *stubDriver) UnlockWindow(context.Context) error {
	d.clearLocked()
	return nil
}
func (d *stubDriver) LockedWindow(context.Context) (*Window, error) {
	if _, ok := d.getLocked(); !ok {
		return nil, ErrNotLocked
	}
	return nil, ErrUnsupported
}
func (d *stubDriver) ListDisplays(context.Context) ([]Display, error) {
	return nil, ErrUnsupported
}
func (d *stubDriver) CaptureDisplay(context.Context, int, CaptureOptions) (image.Image, error) {
	return nil, ErrUnsupported
}
func (d *stubDriver) CaptureRect(context.Context, image.Rectangle, CaptureOptions) (image.Image, error) {
	return nil, ErrUnsupported
}
func (d *stubDriver) CaptureWindow(context.Context, WindowID, CaptureOptions) (image.Image, error) {
	return nil, ErrUnsupported
}
func (d *stubDriver) MouseMove(context.Context, int, int, bool) error { return ErrUnsupported }
func (d *stubDriver) MouseClick(context.Context, MouseButton, bool) error {
	return ErrUnsupported
}
func (d *stubDriver) MouseDown(context.Context, MouseButton) error { return ErrUnsupported }
func (d *stubDriver) MouseUp(context.Context, MouseButton) error   { return ErrUnsupported }
func (d *stubDriver) MouseDrag(context.Context, int, int, int, int, MouseButton) error {
	return ErrUnsupported
}
func (d *stubDriver) MouseScroll(context.Context, int, int) error { return ErrUnsupported }
func (d *stubDriver) CursorPosition(context.Context) (int, int, error) {
	return 0, 0, ErrUnsupported
}
func (d *stubDriver) KeyTap(context.Context, string, ...string) error { return ErrUnsupported }
func (d *stubDriver) KeyToggle(context.Context, string, bool) error   { return ErrUnsupported }
func (d *stubDriver) TypeText(context.Context, string) error          { return ErrUnsupported }

// OpenApp works without CGO (os/exec / shell open).
func (d *stubDriver) OpenApp(ctx context.Context, opts OpenAppOptions) error {
	return openApp(ctx, opts)
}

// Exec works without CGO (os/exec).
func (d *stubDriver) Exec(ctx context.Context, opts ExecOptions) (ExecResult, error) {
	return runExec(ctx, opts)
}
