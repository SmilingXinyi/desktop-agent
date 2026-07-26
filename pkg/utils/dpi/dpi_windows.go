//go:build windows

package dpi

import (
	"sync"

	"golang.org/x/sys/windows"
)

const (
	logPixelsX = 88

	// DPI_AWARENESS_CONTEXT values (signed handles cast to uintptr).
	dpiContextUnaware      = ^uintptr(0) // -1
	dpiContextSystemAware  = ^uintptr(1) // -2
	dpiContextPerMonitor   = ^uintptr(2) // -3
	dpiContextPerMonitorV2 = ^uintptr(3) // -4

	processPerMonitorDPIAware = 2 // PROCESS_PER_MONITOR_DPI_AWARE
)

var (
	user32 = windows.NewLazySystemDLL("user32.dll")
	gdi32  = windows.NewLazySystemDLL("gdi32.dll")
	shcore = windows.NewLazySystemDLL("shcore.dll")

	procSetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	procSetProcessDPIAware            = user32.NewProc("SetProcessDPIAware")
	procGetDpiForSystem               = user32.NewProc("GetDpiForSystem")
	procGetThreadDpiAwarenessContext  = user32.NewProc("GetThreadDpiAwarenessContext")
	procAreDpiAwarenessContextsEqual  = user32.NewProc("AreDpiAwarenessContextsEqual")
	procGetDC                         = user32.NewProc("GetDC")
	procReleaseDC                     = user32.NewProc("ReleaseDC")
	procGetDeviceCaps                 = gdi32.NewProc("GetDeviceCaps")
	procSetProcessDpiAwareness        = shcore.NewProc("SetProcessDpiAwareness")

	enableOnce sync.Once
	enabledOK  bool
)

// Enable turns on Per-Monitor DPI awareness for this process.
// Must run before any HWND / GDI DPI-dependent calls; otherwise
// GetDeviceCaps(LOGPIXELSX) / GetDpiForSystem stay stuck at 96 (factor=1).
func Enable() {
	enableOnce.Do(func() {
		enabledOK = enableDPIAwareness()
	})
}

func enableDPIAwareness() bool {
	// Windows 10 1703+: Per Monitor V2
	if err := procSetProcessDpiAwarenessContext.Find(); err == nil {
		r, _, _ := procSetProcessDpiAwarenessContext.Call(dpiContextPerMonitorV2)
		if r != 0 {
			return true
		}
		r, _, _ = procSetProcessDpiAwarenessContext.Call(dpiContextPerMonitor)
		if r != 0 {
			return true
		}
	}

	// Windows 8.1+: Per Monitor
	if err := procSetProcessDpiAwareness.Find(); err == nil {
		r, _, _ := procSetProcessDpiAwareness.Call(uintptr(processPerMonitorDPIAware))
		if r == 0 { // S_OK
			return true
		}
	}

	// Vista+: system DPI aware
	if err := procSetProcessDPIAware.Find(); err == nil {
		r, _, _ := procSetProcessDPIAware.Call()
		return r != 0
	}
	return false
}

func platformScale() Scale {
	Enable()

	if err := procGetDpiForSystem.Find(); err == nil {
		dpi, _, _ := procGetDpiForSystem.Call()
		if dpi != 0 {
			return Scale{Factor: float64(dpi) / 96.0}
		}
	}

	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return Scale{Factor: 1}
	}
	defer procReleaseDC.Call(0, hdc)

	dpi, _, _ := procGetDeviceCaps.Call(hdc, logPixelsX)
	if dpi == 0 {
		return Scale{Factor: 1}
	}
	return Scale{Factor: float64(dpi) / 96.0}
}

// Awareness returns a short label for the current thread DPI awareness mode.
func Awareness() string {
	if err := procGetThreadDpiAwarenessContext.Find(); err != nil {
		return "unknown"
	}
	ctx, _, _ := procGetThreadDpiAwarenessContext.Call()
	switch {
	case dpiContextsEqual(ctx, dpiContextPerMonitorV2):
		return "per_monitor_v2"
	case dpiContextsEqual(ctx, dpiContextPerMonitor):
		return "per_monitor"
	case dpiContextsEqual(ctx, dpiContextSystemAware):
		return "system"
	case dpiContextsEqual(ctx, dpiContextUnaware):
		return "unaware"
	default:
		return "unknown"
	}
}

func dpiContextsEqual(a, b uintptr) bool {
	if err := procAreDpiAwarenessContextsEqual.Find(); err != nil {
		return a == b
	}
	r, _, _ := procAreDpiAwarenessContextsEqual.Call(a, b)
	return r != 0
}

// Enabled reports whether Enable() succeeded or the process is already DPI-aware.
func Enabled() bool {
	Enable()
	if enabledOK {
		return true
	}
	a := Awareness()
	return a != "unaware" && a != "unknown"
}
