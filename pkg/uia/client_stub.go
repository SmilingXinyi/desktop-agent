//go:build !(windows && amd64)

package uia

import (
	"fmt"
	"runtime"
)

// New reports that the COM client is unavailable. Window enumeration on
// Windows is separate and does not use this constructor.
func New() (*Client, error) {
	if runtime.GOOS == "windows" {
		return nil, fmt.Errorf("%w (COM client is implemented for windows/amd64 only)", ErrUnsupported)
	}
	return nil, ErrUnsupported
}

// Close is a no-op when the COM client is unavailable.
func (c *Client) Close() error { return nil }

// Root is unavailable off windows/amd64.
func (c *Client) Root() (*Element, error) { return nil, ErrUnsupported }

// FromHandle is unavailable off windows/amd64.
func (c *Client) FromHandle(HWND) (*Element, error) { return nil, ErrUnsupported }

// ElementFromPoint is unavailable off windows/amd64.
func (c *Client) ElementFromPoint(int32, int32) (*Element, error) { return nil, ErrUnsupported }

// Same is unavailable off windows/amd64.
func (c *Client) Same(*Element, *Element) (bool, error) { return false, ErrUnsupported }

// Release is a no-op when the COM client is unavailable.
func (e *Element) Release() error { return nil }

// Duplicate is unavailable off windows/amd64.
func (e *Element) Duplicate() (*Element, error) {
	if e == nil || e.raw == nil {
		return nil, ErrReleased
	}
	return nil, ErrUnsupported
}

// RuntimeID is unavailable off windows/amd64.
func (e *Element) RuntimeID() ([]int32, error) {
	if e == nil || e.raw == nil {
		return nil, ErrReleased
	}
	return nil, ErrUnsupported
}

// Patterns is unavailable off windows/amd64.
func (e *Element) Patterns() ([]string, error) {
	if e == nil || e.raw == nil {
		return nil, ErrReleased
	}
	return nil, ErrUnsupported
}

// Parent is unavailable off windows/amd64.
func (e *Element) Parent(View) (*Element, error) {
	if e == nil || e.raw == nil {
		return nil, ErrReleased
	}
	return nil, ErrUnsupported
}

// Name is unavailable off windows/amd64.
func (e *Element) Name() (string, error) { return "", ErrUnsupported }

// AutomationID is unavailable off windows/amd64.
func (e *Element) AutomationID() (string, error) { return "", ErrUnsupported }

// ClassName is unavailable off windows/amd64.
func (e *Element) ClassName() (string, error) { return "", ErrUnsupported }

// FrameworkID is unavailable off windows/amd64.
func (e *Element) FrameworkID() (string, error) { return "", ErrUnsupported }

// HelpText is unavailable off windows/amd64.
func (e *Element) HelpText() (string, error) { return "", ErrUnsupported }

// ControlType is unavailable off windows/amd64.
func (e *Element) ControlType() (ControlType, error) { return 0, ErrUnsupported }

// ProcessID is unavailable off windows/amd64.
func (e *Element) ProcessID() (int32, error) { return 0, ErrUnsupported }

// IsEnabled is unavailable off windows/amd64.
func (e *Element) IsEnabled() (bool, error) { return false, ErrUnsupported }

// IsOffscreen is unavailable off windows/amd64.
func (e *Element) IsOffscreen() (bool, error) { return false, ErrUnsupported }

// IsKeyboardFocusable is unavailable off windows/amd64.
func (e *Element) IsKeyboardFocusable() (bool, error) { return false, ErrUnsupported }

// NativeWindowHandle is unavailable off windows/amd64.
func (e *Element) NativeWindowHandle() (HWND, error) { return 0, ErrUnsupported }

// Rect is unavailable off windows/amd64.
func (e *Element) Rect() (Rect, error) { return Rect{}, ErrUnsupported }

// Children is unavailable off windows/amd64.
func (e *Element) Children(View) ([]*Element, error) { return nil, ErrUnsupported }

// FindAll is unavailable off windows/amd64.
func (e *Element) FindAll(Scope, Condition) ([]*Element, error) { return nil, ErrUnsupported }

// FindFirst is unavailable off windows/amd64.
func (e *Element) FindFirst(Scope, Condition) (*Element, error) { return nil, ErrUnsupported }

// findByRuntimeIDCondition is the windows/amd64 property-condition lookup.
// Other builds skip it so FindRuntimeID uses the tree walk.
func (e *Element) findByRuntimeIDCondition([]int32) (*Element, error) {
	return nil, ErrUnsupported
}

// Invoke is unavailable off windows/amd64.
func (e *Element) Invoke() error { return ErrUnsupported }

// SetValue is unavailable off windows/amd64.
func (e *Element) SetValue(string) error { return ErrUnsupported }

// Value is unavailable off windows/amd64.
func (e *Element) Value() (string, error) { return "", ErrUnsupported }
