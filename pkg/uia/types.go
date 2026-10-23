package uia

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unsafe"
)

// ErrUnsupported is returned when UI Automation is not available on this
// platform. Window enumeration on Windows still works; the COM client is
// implemented for windows/amd64 only.
var ErrUnsupported = errors.New("uia: UI Automation is not supported on this platform")

// ErrNotFound is returned when a window or element cannot be found.
var ErrNotFound = errors.New("uia: not found")

// ErrInvalidString is returned when a string argument contains a NUL byte.
// SysAllocString cannot represent that string.
var ErrInvalidString = errors.New("uia: string contains a NUL byte")

// ErrPatternNotSupported is returned when an element does not implement the
// requested control pattern (Invoke, Value, ...).
var ErrPatternNotSupported = errors.New("uia: pattern not supported")

// ErrWrongThread is returned when a Client or Element method is called from a
// different goroutine than the one that created the Client.
var ErrWrongThread = errors.New("uia: call from the goroutine that created the Client")

// ErrClosed is returned when a Client method is used after Close.
var ErrClosed = errors.New("uia: client closed")

// ErrReleased is returned when an Element method is used after Release.
var ErrReleased = errors.New("uia: element released")

// HWND is a Win32 window handle. On Windows it is the native HWND value.
type HWND uintptr

// Client is a UI Automation session. New pins the calling goroutine to its OS
// thread; every method on the Client and on Elements it returns must run there.
// Close releases the session. Unexported fields hold COM interface pointers on
// windows/amd64.
type Client struct {
	tid           uint32
	locked        bool
	comUninit     bool
	auto          unsafe.Pointer
	rawWalker     unsafe.Pointer
	controlWalker unsafe.Pointer
	trueCond      unsafe.Pointer
}

// Element is one node in a UI Automation tree. The caller owns it and must
// Release it on the Client goroutine before Client.Close.
type Element struct {
	client *Client
	raw    unsafe.Pointer
}

// Rect is a rectangle in physical pixels. The field order matches the Win32
// RECT layout (left, top, right, bottom) so the value returned by
// IUIAutomationElement::get_CurrentBoundingRectangle can be stored directly.
type Rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

// Width returns Right-Left.
func (r Rect) Width() int32 { return r.Right - r.Left }

// Height returns Bottom-Top.
func (r Rect) Height() int32 { return r.Bottom - r.Top }

// Window is one top-level or child HWND.
type Window struct {
	HWND    HWND
	Title   string
	Class   string
	PID     uint32
	Process string
	Rect    Rect
	Visible bool
}

// String formats the window. The rectangle is L T R B (WxH).
func (w Window) String() string {
	vis := 0
	if w.Visible {
		vis = 1
	}
	proc := w.Process
	if proc == "" {
		proc = "?"
	}
	return fmt.Sprintf("hwnd=0x%X class=%q title=%q pid=%d(%s) visible=%d rect=%s",
		uintptr(w.HWND), w.Class, w.Title, w.PID, proc, vis, w.Rect)
}

// String labels a rectangle as L T R B (WxH), in physical pixels.
func (r Rect) String() string {
	return fmt.Sprintf("L=%d T=%d R=%d B=%d (%dx%d)", r.Left, r.Top, r.Right, r.Bottom, r.Width(), r.Height())
}

// WindowFilter selects windows. Empty string fields match anything. Comparisons
// are case-insensitive substrings. Visible, when non-nil, requires
// Window.Visible == *Visible. VisibleOnly is the same as Visible == true.
type WindowFilter struct {
	Class       string
	Title       string
	Process     string
	VisibleOnly bool
	Visible     *bool
}

// Match reports whether w satisfies the filter.
func (f WindowFilter) Match(w Window) bool {
	if f.VisibleOnly && !w.Visible {
		return false
	}
	if f.Visible != nil && w.Visible != *f.Visible {
		return false
	}
	if !containsFold(w.Class, f.Class) {
		return false
	}
	if !containsFold(w.Title, f.Title) {
		return false
	}
	if !containsFold(w.Process, f.Process) {
		return false
	}
	return true
}

// Scope is a UI Automation TreeScope value.
type Scope int32

const (
	ScopeElement     Scope = 0x1
	ScopeChildren    Scope = 0x2
	ScopeDescendants Scope = 0x4
	ScopeParent      Scope = 0x8
	ScopeAncestors   Scope = 0x10
	ScopeSubtree     Scope = ScopeElement | ScopeChildren | ScopeDescendants
)

// View selects which UI Automation tree walker to use.
type View int

const (
	// ViewRaw is TreeWalker.RawViewWalker: every node the provider exposes.
	ViewRaw View = iota
	// ViewControl is TreeWalker.ControlViewWalker: nodes with IsControlElement.
	ViewControl
)

// Condition selects elements for FindAll and FindFirst.
//
// Name is compared as a case-sensitive substring unless Exact is set, in which
// case it is a UI Automation property condition on the Name property (also
// case-sensitive). An empty Name matches any name. A zero ControlType matches
// any control type.
//
// Substring name matching is applied in this process after a FindAll, because
// the Windows 7-era PropertyConditionFlags value only offers IgnoreCase, not
// substring. The Xunlei "新建任务" button name carries a private-use icon
// prefix, so the working probe searched for the substring.
//
// Normalize strips Unicode private-use characters (icon fonts such as U+E65F)
// and trims whitespace on both sides before the comparison. The element's raw
// Name is unchanged. Exact and substring both become in-process filters when
// Normalize is set, because the raw property still contains the icon glyph.
type Condition struct {
	Name        string
	Exact       bool
	Normalize   bool
	ControlType ControlType
}

// DumpOptions controls Dump. Non-positive MaxDepth and MaxCount select the
// defaults (60 and 20000), which match the probe used against Xunlei.
type DumpOptions struct {
	MaxDepth int
	MaxCount int
	View     View
}

// ParseHWND parses a window handle. Base 0 accepts a 0x prefix.
func ParseHWND(s string) (HWND, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("uia: empty hwnd")
	}
	v, err := strconv.ParseUint(s, 0, 64)
	if err != nil || v == 0 {
		return 0, fmt.Errorf("uia: invalid hwnd %q", s)
	}
	return HWND(v), nil
}

func containsFold(s, sub string) bool {
	if sub == "" {
		return true
	}
	return strings.Contains(strings.ToLower(s), strings.ToLower(sub))
}

// baseProcess returns the file name without a trailing .exe.
func baseProcess(full string) string {
	base := full
	if i := strings.LastIndexAny(full, `\/`); i >= 0 {
		base = full[i+1:]
	}
	if len(base) > 4 && strings.EqualFold(base[len(base)-4:], ".exe") {
		base = base[:len(base)-4]
	}
	return base
}

func hard(err error) bool {
	return errors.Is(err, ErrWrongThread) || errors.Is(err, ErrReleased) || errors.Is(err, ErrClosed)
}
