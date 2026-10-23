//go:build windows

package uia

import (
	"fmt"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const processQueryLimitedInformation = 0x1000

var (
	user32                       = windows.NewLazySystemDLL("user32.dll")
	kernel32                     = windows.NewLazySystemDLL("kernel32.dll")
	procEnumWindows              = user32.NewProc("EnumWindows")
	procEnumChildWindows         = user32.NewProc("EnumChildWindows")
	procIsWindow                 = user32.NewProc("IsWindow")
	procIsWindowVisible          = user32.NewProc("IsWindowVisible")
	procGetClassNameW            = user32.NewProc("GetClassNameW")
	procGetWindowTextW           = user32.NewProc("GetWindowTextW")
	procGetWindowTextLengthW     = user32.NewProc("GetWindowTextLengthW")
	procGetWindowRect            = user32.NewProc("GetWindowRect")
	procGetWindowThreadProcessID = user32.NewProc("GetWindowThreadProcessId")
	procGetParent                = user32.NewProc("GetParent")
	procGetAncestor              = user32.NewProc("GetAncestor")
	procQueryFullProcessImage    = kernel32.NewProc("QueryFullProcessImageNameW")
	procProcessIDToSessionID     = kernel32.NewProc("ProcessIdToSessionId")
	procSetConsoleOutputCP       = kernel32.NewProc("SetConsoleOutputCP")
	procSetConsoleCP             = kernel32.NewProc("SetConsoleCP")

	enumCallbackOnce sync.Once
	enumCallback     uintptr

	// enumDst is the slice the callback appends to. NewCallback slots are
	// process-lifetime and limited, so there is one callback; callers serialize
	// on enumMu and point enumDst at their own slice for the duration of the
	// Win32 call. Keeping the destination in a Go pointer also keeps the slice
	// visible to the garbage collector for the whole enumeration.
	enumMu  sync.Mutex
	enumDst *[]HWND
)

func enumProc(hwnd uintptr, _ uintptr) uintptr {
	*enumDst = append(*enumDst, HWND(hwnd))
	return 1
}

func ensureEnumCallback() uintptr {
	enumCallbackOnce.Do(func() {
		enumCallback = syscall.NewCallback(enumProc)
	})
	return enumCallback
}

// FindWindows returns top-level windows that match f. An empty filter returns
// every top-level window EnumWindows reports, including hidden ones.
func FindWindows(f WindowFilter) ([]Window, error) {
	hwnds, err := enumTopLevel()
	if err != nil {
		return nil, err
	}
	return describeMatching(hwnds, f)
}

func enumTopLevel() ([]HWND, error) {
	enumMu.Lock()
	defer enumMu.Unlock()
	var hwnds []HWND
	enumDst = &hwnds
	defer func() { enumDst = nil }()
	r, _, err := procEnumWindows.Call(ensureEnumCallback(), 0)
	if r == 0 {
		return nil, fmt.Errorf("uia: EnumWindows: %w", err)
	}
	return hwnds, nil
}

func enumChildren(parent HWND) ([]HWND, error) {
	enumMu.Lock()
	defer enumMu.Unlock()
	var hwnds []HWND
	enumDst = &hwnds
	defer func() { enumDst = nil }()
	r, _, err := procEnumChildWindows.Call(uintptr(parent), ensureEnumCallback(), 0)
	if r == 0 && len(hwnds) == 0 {
		// FALSE with a real last-error means the call failed. An empty child
		// list comes back TRUE; a zero result and errno 0 is treated as empty.
		if errno, ok := err.(syscall.Errno); ok && errno != 0 {
			return nil, fmt.Errorf("uia: EnumChildWindows: %w", err)
		}
	}
	return hwnds, nil
}

// ChildWindows returns the direct children of parent (EnumChildWindows, kept
// only when GetParent equals parent).
func ChildWindows(parent HWND) ([]Window, error) {
	if parent == 0 {
		return nil, fmt.Errorf("uia: child windows: %w", ErrNotFound)
	}
	hwnds, err := enumChildren(parent)
	if err != nil {
		return nil, err
	}
	direct := make([]HWND, 0, len(hwnds))
	for _, h := range hwnds {
		p, _, _ := procGetParent.Call(uintptr(h))
		if HWND(p) == parent {
			direct = append(direct, h)
		}
	}
	return describeMatching(direct, WindowFilter{})
}

// DescribeWindow reads class, title, pid, process name, visibility, and rect
// for one HWND.
func DescribeWindow(hwnd HWND) (Window, error) {
	if !isWindow(hwnd) {
		return Window{}, fmt.Errorf("uia: hwnd 0x%X: %w", uintptr(hwnd), ErrNotFound)
	}
	return describeOne(hwnd, map[uint32]string{}), nil
}

// AncestorRoot returns the top-level window of hwnd (GetAncestor GA_ROOT).
func AncestorRoot(hwnd HWND) HWND {
	if hwnd == 0 {
		return 0
	}
	const gaRoot = 2
	h, _, _ := procGetAncestor.Call(uintptr(hwnd), gaRoot)
	if h == 0 {
		return hwnd
	}
	return HWND(h)
}

// InteractiveSession reports the current process session. interactive is false
// for session 0 (services, session-0 scheduled tasks, and a typical WinRM
// session), which cannot see the interactive user's UI Automation tree.
func InteractiveSession() (sessionID uint32, interactive bool, err error) {
	pid := windows.GetCurrentProcessId()
	r, _, callErr := procProcessIDToSessionID.Call(uintptr(pid), uintptr(unsafe.Pointer(&sessionID)))
	if r == 0 {
		return 0, false, fmt.Errorf("uia: ProcessIdToSessionId: %w", callErr)
	}
	return sessionID, sessionID != 0, nil
}

// PrepareConsole switches the console to UTF-8 so element names such as
// "迅雷" survive a legacy code page. Failure is ignored when stdout is not a
// console.
func PrepareConsole() {
	procSetConsoleOutputCP.Call(65001)
	procSetConsoleCP.Call(65001)
}

func describeMatching(hwnds []HWND, f WindowFilter) ([]Window, error) {
	cache := map[uint32]string{}
	out := make([]Window, 0, len(hwnds))
	for _, h := range hwnds {
		w := describeOne(h, cache)
		if f.Match(w) {
			out = append(out, w)
		}
	}
	return out, nil
}

func describeOne(hwnd HWND, cache map[uint32]string) Window {
	pid := windowPID(hwnd)
	return Window{
		HWND:    hwnd,
		Title:   windowText(hwnd),
		Class:   className(hwnd),
		PID:     pid,
		Process: processName(pid, cache),
		Rect:    windowRect(hwnd),
		Visible: isVisible(hwnd),
	}
}

func isWindow(hwnd HWND) bool {
	r, _, _ := procIsWindow.Call(uintptr(hwnd))
	return r != 0
}

func isVisible(hwnd HWND) bool {
	r, _, _ := procIsWindowVisible.Call(uintptr(hwnd))
	return r != 0
}

func className(hwnd HWND) string {
	buf := make([]uint16, 256)
	n, _, _ := procGetClassNameW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

func windowText(hwnd HWND) string {
	n, _, _ := procGetWindowTextLengthW.Call(uintptr(hwnd))
	if n == 0 {
		return ""
	}
	if n > 4096 {
		n = 4096
	}
	buf := make([]uint16, n+1)
	procGetWindowTextW.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return windows.UTF16ToString(buf)
}

func windowRect(hwnd HWND) Rect {
	var r Rect
	procGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&r)))
	return r
}

func windowPID(hwnd HWND) uint32 {
	var pid uint32
	procGetWindowThreadProcessID.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&pid)))
	return pid
}

func processName(pid uint32, cache map[uint32]string) string {
	if pid == 0 {
		return ""
	}
	if cache != nil {
		if name, ok := cache[pid]; ok {
			return name
		}
	}
	name := lookupProcess(pid)
	if cache != nil {
		cache[pid] = name
	}
	return name
}

func lookupProcess(pid uint32) string {
	h, err := windows.OpenProcess(processQueryLimitedInformation, false, pid)
	if err != nil {
		return "?"
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 32768)
	n := uint32(len(buf))
	r, _, _ := procQueryFullProcessImage.Call(
		uintptr(h),
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&n)),
	)
	if r == 0 || n == 0 {
		return "?"
	}
	if int(n) > len(buf) {
		n = uint32(len(buf))
	}
	return baseProcess(windows.UTF16ToString(buf[:n]))
}
