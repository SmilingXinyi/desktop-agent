// Package driver provides a cross-platform desktop automation SDK.
//
// Real OS backends require CGO (robotgo / screenshot). Builds with
// CGO_ENABLED=0 use a stub driver that returns ErrUnsupported.
package driver

import (
	"context"
	"errors"
	"image"
	"sync"
)

var (
	// ErrUnsupported indicates the operation is not available on this platform/build.
	ErrUnsupported = errors.New("driver: operation unsupported on this platform/build")
	// ErrNotFound indicates the target window was not found.
	ErrNotFound = errors.New("driver: window not found")
	// ErrElementNotFound indicates a UI Automation element was not found.
	// The window itself may exist. HTTP maps this to 404, same as ErrNotFound.
	ErrElementNotFound = errors.New("driver: element not found")
	// ErrNotLocked indicates no window is currently locked.
	ErrNotLocked = errors.New("driver: no window locked")
	// ErrInvalidArgument indicates invalid input.
	ErrInvalidArgument = errors.New("driver: invalid argument")
)

// Driver is the unified cross-platform desktop automation interface.
type Driver interface {
	// Platform returns the runtime OS name (windows, darwin, linux).
	Platform() string
	// Close releases any resources held by the driver.
	Close() error

	// Windows
	ListWindows(ctx context.Context) ([]Window, error)
	GetWindow(ctx context.Context, id WindowID) (*Window, error)
	FocusWindow(ctx context.Context, id WindowID) error
	LockWindow(ctx context.Context, id WindowID) error
	UnlockWindow(ctx context.Context) error
	LockedWindow(ctx context.Context) (*Window, error)

	// Screen
	ListDisplays(ctx context.Context) ([]Display, error)
	CaptureDisplay(ctx context.Context, displayIndex int, opts CaptureOptions) (image.Image, error)
	CaptureRect(ctx context.Context, rect image.Rectangle, opts CaptureOptions) (image.Image, error)
	CaptureWindow(ctx context.Context, id WindowID, opts CaptureOptions) (image.Image, error)

	// Mouse
	// MouseMove moves the cursor to (x,y). When smooth is true, slides linearly
	// from the current position; otherwise teleports instantly.
	MouseMove(ctx context.Context, x, y int, smooth bool) error
	MouseClick(ctx context.Context, button MouseButton, double bool) error
	MouseDown(ctx context.Context, button MouseButton) error
	MouseUp(ctx context.Context, button MouseButton) error
	// MouseDrag presses button at (fromX,fromY), moves to (toX,toY), then releases.
	MouseDrag(ctx context.Context, fromX, fromY, toX, toY int, button MouseButton) error
	MouseScroll(ctx context.Context, dx, dy int) error
	CursorPosition(ctx context.Context) (x, y int, err error)

	// Keyboard
	KeyTap(ctx context.Context, key string, modifiers ...string) error
	KeyToggle(ctx context.Context, key string, down bool) error
	TypeText(ctx context.Context, text string) error

	// Apps
	// OpenApp launches an application, file, or URI on the local desktop.
	OpenApp(ctx context.Context, opts OpenAppOptions) error

	// System
	// Exec runs a command on the agent host (argv or shell). Non-zero exit is
	// returned in ExecResult, not as an error, unless the process fails to start.
	Exec(ctx context.Context, opts ExecOptions) (ExecResult, error)

	// UI Automation (Windows amd64, including CGO_ENABLED=0). Other platforms
	// return ErrUnsupported. These methods do not change ListWindows.
	UIAWindows(ctx context.Context, query UIAWindowQuery) ([]UIAWindow, error)
	UIADump(ctx context.Context, req UIADumpRequest) (UIADump, error)
	UIAFind(ctx context.Context, sel UIASelector) (UIAFindResult, error)
	UIAInvoke(ctx context.Context, sel UIASelector) (UIAElement, error)
	UIASetValue(ctx context.Context, sel UIASelector, value string) (UIAElement, error)
	UIAElementAt(ctx context.Context, x, y int) (UIAElement, error)
}

// base holds shared mutable state for platform drivers.
type base struct {
	mu          sync.RWMutex
	lockedID    WindowID
	locked      bool
	uia         *uiaState
	uiaClosed   bool
	uiaInFlight int
	uiaIdle     sync.Cond
}

func (b *base) setLocked(id WindowID) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lockedID = id
	b.locked = true
}

func (b *base) clearLocked() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lockedID = ""
	b.locked = false
}

func (b *base) getLocked() (WindowID, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.lockedID, b.locked
}
