//go:build !windows

package uia

// FindWindows is not available off Windows.
func FindWindows(WindowFilter) ([]Window, error) { return nil, ErrUnsupported }

// ChildWindows is not available off Windows.
func ChildWindows(HWND) ([]Window, error) { return nil, ErrUnsupported }

// DescribeWindow is not available off Windows.
func DescribeWindow(HWND) (Window, error) { return Window{}, ErrUnsupported }

// InteractiveSession is not available off Windows.
func InteractiveSession() (uint32, bool, error) { return 0, false, ErrUnsupported }

// PrepareConsole is a no-op off Windows.
func PrepareConsole() {}

// AncestorRoot is not available off Windows.
func AncestorRoot(hwnd HWND) HWND { return hwnd }
