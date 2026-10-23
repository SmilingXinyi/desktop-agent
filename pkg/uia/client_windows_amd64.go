//go:build windows && amd64

package uia

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/go-ole/go-ole"
	"golang.org/x/sys/windows"
)

// CLSID_CUIAutomation and the interface IIDs below are from
// UIAutomationClient.h (Windows SDK 7.1). CUIAutomation is the in-proc class
// the .NET UIAutomationClient assembly activates.
var (
	clsidCUIAutomation = ole.GUID{Data1: 0xff48dba4, Data2: 0x60ef, Data3: 0x4201, Data4: [8]byte{0xaa, 0x87, 0x54, 0x10, 0x3e, 0xef, 0x59, 0x4e}}
	iidIUIAutomation   = ole.GUID{Data1: 0x30cbe57d, Data2: 0xd9d0, Data3: 0x452a, Data4: [8]byte{0xab, 0x13, 0x7a, 0xc5, 0xac, 0x48, 0x25, 0xee}}
	iidInvokePattern   = ole.GUID{Data1: 0xfb377fbe, Data2: 0x8ea6, Data3: 0x46d5, Data4: [8]byte{0x9c, 0x73, 0x64, 0x99, 0x64, 0x2d, 0x30, 0x59}}
	iidValuePattern    = ole.GUID{Data1: 0xa94cd8b1, Data2: 0x0844, Data3: 0x4cd6, Data4: [8]byte{0x9d, 0x2d, 0x64, 0x05, 0x37, 0xab, 0x39, 0xe9}}
)

const (
	// COINIT_MULTITHREADED. Microsoft UI Automation client guidance uses the
	// MTA. An STA client must pump messages; this worker has no UI and a
	// pump would re-enter the request loop. The goroutine stays pinned with
	// LockOSThread so COM is still called from one thread only.
	coinitMultithreaded = 0x0
	clsctxInprocServer  = 0x1
)

var (
	ole32                     = windows.NewLazySystemDLL("ole32.dll")
	oleaut32                  = windows.NewLazySystemDLL("oleaut32.dll")
	procCoInitializeEx        = ole32.NewProc("CoInitializeEx")
	procCoUninitialize        = ole32.NewProc("CoUninitialize")
	procCoCreateInstance      = ole32.NewProc("CoCreateInstance")
	procSafeArrayGetLBound    = oleaut32.NewProc("SafeArrayGetLBound")
	procSafeArrayGetUBound    = oleaut32.NewProc("SafeArrayGetUBound")
	procSafeArrayGetElement   = oleaut32.NewProc("SafeArrayGetElement")
	procSafeArrayPutElement   = oleaut32.NewProc("SafeArrayPutElement")
	procSafeArrayCreateVector = oleaut32.NewProc("SafeArrayCreateVector")
	procSafeArrayDestroy      = oleaut32.NewProc("SafeArrayDestroy")
)

// New starts a UI Automation client on the calling goroutine.
// The goroutine is pinned with runtime.LockOSThread and COM is initialized
// COINIT_MULTITHREADED. Close must run on this same goroutine.
func New() (*Client, error) {
	runtime.LockOSThread()
	c := &Client{locked: true, tid: windows.GetCurrentThreadId()}
	if err := c.init(); err != nil {
		c.abandon()
		return nil, err
	}
	return c, nil
}

// Close releases walkers, the true-condition, and the IUIAutomation object,
// then CoUninitialize and UnlockOSThread. Elements must be released first.
func (c *Client) Close() error {
	if c == nil || (!c.locked && c.auto == nil) {
		return nil
	}
	if c.auto != nil {
		if err := c.thread(); err != nil {
			return err
		}
	}
	c.abandon()
	return nil
}

func (c *Client) init() error {
	uninit, err := coInit()
	if err != nil {
		return err
	}
	c.comUninit = uninit
	auto, err := coCreate()
	if err != nil {
		return err
	}
	c.auto = unsafe.Pointer(auto)
	raw, err := c.getter(slotRawViewWalker)
	if err != nil {
		return err
	}
	c.rawWalker = raw
	ctrl, err := c.getter(slotControlViewWalker)
	if err != nil {
		return err
	}
	c.controlWalker = ctrl
	tc, err := c.getter(slotCreateTrueCondition)
	if err != nil {
		return err
	}
	c.trueCond = tc
	return nil
}

func (c *Client) abandon() {
	releasePtr(c.trueCond)
	releasePtr(c.rawWalker)
	releasePtr(c.controlWalker)
	releasePtr(c.auto)
	c.trueCond = nil
	c.rawWalker = nil
	c.controlWalker = nil
	c.auto = nil
	if c.comUninit {
		procCoUninitialize.Call()
		c.comUninit = false
	}
	if c.locked {
		runtime.UnlockOSThread()
		c.locked = false
	}
}

func (c *Client) thread() error {
	if c == nil || c.auto == nil {
		return ErrClosed
	}
	if windows.GetCurrentThreadId() != c.tid {
		return ErrWrongThread
	}
	return nil
}

// Root returns the desktop root element. The caller must Release it.
func (c *Client) Root() (*Element, error) {
	if err := c.thread(); err != nil {
		return nil, err
	}
	p, err := c.getter(slotGetRootElement)
	if err != nil {
		return nil, err
	}
	return &Element{client: c, raw: p}, nil
}

// FromHandle returns the UI Automation element for a Win32 window.
// The caller must Release it.
func (c *Client) FromHandle(hwnd HWND) (*Element, error) {
	if hwnd == 0 {
		return nil, fmt.Errorf("uia: hwnd 0: %w", ErrNotFound)
	}
	if err := c.thread(); err != nil {
		return nil, err
	}
	var el *ole.IUnknown
	hr, _, _ := syscall.SyscallN(
		methodPtr((*ole.IUnknown)(c.auto), slotElementFromHandle),
		uintptr(c.auto),
		uintptr(hwnd),
		uintptr(unsafe.Pointer(&el)),
	)
	if err := hrErr(hr); err != nil {
		return nil, err
	}
	if el == nil {
		return nil, fmt.Errorf("uia: hwnd 0x%X: %w", uintptr(hwnd), ErrNotFound)
	}
	return &Element{client: c, raw: unsafe.Pointer(el)}, nil
}

// ElementFromPoint returns the element at a screen point in physical pixels.
//
// POINT is two LONGs (8 bytes). The amd64 ABI passes an 8-byte struct in a
// register, so the point is one packed uintptr: x in the low 32 bits, y in
// the high 32 bits. This is not a pointer, unlike the 16-byte VARIANT passed
// to CreatePropertyCondition.
// The caller must Release the element.
func (c *Client) ElementFromPoint(x, y int32) (*Element, error) {
	if err := c.thread(); err != nil {
		return nil, err
	}
	var el *ole.IUnknown
	hr, _, _ := syscall.SyscallN(
		methodPtr((*ole.IUnknown)(c.auto), slotElementFromPoint),
		uintptr(c.auto),
		uintptr(packPoint(x, y)),
		uintptr(unsafe.Pointer(&el)),
	)
	if err := hrErr(hr); err != nil {
		return nil, err
	}
	if el == nil {
		return nil, fmt.Errorf("uia: no element at (%d,%d): %w", x, y, ErrNotFound)
	}
	return &Element{client: c, raw: unsafe.Pointer(el)}, nil
}

// Same reports whether a and b are the same UI Automation element.
func (c *Client) Same(a, b *Element) (bool, error) {
	if err := c.thread(); err != nil {
		return false, err
	}
	if a == nil || a.raw == nil || b == nil || b.raw == nil {
		return false, ErrReleased
	}
	var same int32
	hr, _, _ := syscall.SyscallN(
		methodPtr((*ole.IUnknown)(c.auto), slotCompareElements),
		uintptr(c.auto),
		uintptr(a.raw),
		uintptr(b.raw),
		uintptr(unsafe.Pointer(&same)),
	)
	if err := hrErr(hr); err != nil {
		return false, err
	}
	return same != 0, nil
}

// Release drops the COM reference. It is safe to call more than once.
func (e *Element) Release() error {
	if e == nil || e.raw == nil {
		return nil
	}
	if err := e.client.thread(); err != nil {
		return err
	}
	(*ole.IUnknown)(e.raw).Release()
	e.raw = nil
	return nil
}

// Duplicate adds a COM reference and returns an independent handle.
// The caller must Release it.
func (e *Element) Duplicate() (*Element, error) {
	if err := e.usable(); err != nil {
		return nil, err
	}
	(*ole.IUnknown)(e.raw).AddRef()
	return &Element{client: e.client, raw: e.raw}, nil
}

// RuntimeID returns the element's runtime id. The slice is stable for the
// current tree; providers may mint a new id when the UI is rebuilt.
func (e *Element) RuntimeID() ([]int32, error) {
	if err := e.usable(); err != nil {
		return nil, err
	}
	var sa uintptr
	hr, _, _ := syscall.SyscallN(
		methodPtr(e.iface(), slotGetRuntimeId),
		uintptr(e.raw),
		uintptr(unsafe.Pointer(&sa)),
	)
	if err := hrErr(hr); err != nil {
		return nil, err
	}
	if sa == 0 {
		return []int32{}, nil
	}
	return readRuntimeID(sa)
}

// Patterns reports Invoke and Value when the element supports them.
// A missing pattern is omitted; it is not an error.
func (e *Element) Patterns() ([]string, error) {
	if err := e.usable(); err != nil {
		return nil, err
	}
	out := []string{}
	checks := []struct {
		name string
		id   int32
		iid  *ole.GUID
	}{
		{"Invoke", PatternInvoke, &iidInvokePattern},
		{"Value", PatternValue, &iidValuePattern},
	}
	for _, item := range checks {
		p, err := e.pattern(item.id, item.iid)
		if errors.Is(err, ErrPatternNotSupported) {
			continue
		}
		if err != nil {
			return nil, err
		}
		p.Release()
		out = append(out, item.name)
	}
	return out, nil
}

// Parent returns the parent in the requested view, or nil at the root.
// The caller must Release it.
func (e *Element) Parent(view View) (*Element, error) {
	if err := e.usable(); err != nil {
		return nil, err
	}
	walker := e.client.rawWalker
	if view == ViewControl {
		walker = e.client.controlWalker
	}
	if walker == nil {
		return nil, ErrClosed
	}
	return e.client.walk(walker, e, slotWalkerParent)
}

// Name returns the Name property.
func (e *Element) Name() (string, error) { return e.bstr(slotCurrentName) }

// AutomationID returns the AutomationId property.
func (e *Element) AutomationID() (string, error) { return e.bstr(slotCurrentAutomationID) }

// ClassName returns the ClassName property.
func (e *Element) ClassName() (string, error) { return e.bstr(slotCurrentClassName) }

// FrameworkID returns the FrameworkId property (for example "Win32" or "Chrome").
func (e *Element) FrameworkID() (string, error) { return e.bstr(slotCurrentFrameworkID) }

// HelpText returns the HelpText property.
func (e *Element) HelpText() (string, error) { return e.bstr(slotCurrentHelpText) }

// ControlType returns the control type identifier.
func (e *Element) ControlType() (ControlType, error) {
	v, err := e.i4(slotCurrentControlType)
	if err != nil {
		return 0, err
	}
	return ControlType(v), nil
}

// ProcessID returns the owning process id.
func (e *Element) ProcessID() (int32, error) { return e.i4(slotCurrentProcessID) }

// IsEnabled returns the IsEnabled property.
func (e *Element) IsEnabled() (bool, error) { return e.boolProp(slotCurrentIsEnabled) }

// IsOffscreen returns the IsOffscreen property.
func (e *Element) IsOffscreen() (bool, error) { return e.boolProp(slotCurrentIsOffscreen) }

// IsKeyboardFocusable returns the IsKeyboardFocusable property.
func (e *Element) IsKeyboardFocusable() (bool, error) {
	return e.boolProp(slotCurrentIsKeyboardFocusable)
}

// NativeWindowHandle returns the HWND backing this element, or 0 when the
// node is not a Win32 window.
func (e *Element) NativeWindowHandle() (HWND, error) {
	if err := e.usable(); err != nil {
		return 0, err
	}
	var h uintptr
	hr, _, _ := syscall.SyscallN(
		methodPtr(e.iface(), slotCurrentNativeWindowHandle),
		uintptr(e.raw),
		uintptr(unsafe.Pointer(&h)),
	)
	if err := hrErr(hr); err != nil {
		return 0, err
	}
	return HWND(h), nil
}

// Rect returns the bounding rectangle in physical pixels.
func (e *Element) Rect() (Rect, error) {
	if err := e.usable(); err != nil {
		return Rect{}, err
	}
	var r Rect
	hr, _, _ := syscall.SyscallN(
		methodPtr(e.iface(), slotCurrentBoundingRectangle),
		uintptr(e.raw),
		uintptr(unsafe.Pointer(&r)),
	)
	if err := hrErr(hr); err != nil {
		return Rect{}, err
	}
	return r, nil
}

// Children returns immediate children in the requested view.
// The caller must Release every returned element.
func (e *Element) Children(view View) ([]*Element, error) {
	if err := e.usable(); err != nil {
		return nil, err
	}
	walker := e.client.rawWalker
	if view == ViewControl {
		walker = e.client.controlWalker
	}
	if walker == nil {
		return nil, ErrClosed
	}
	first, err := e.client.walk(walker, e, slotWalkerFirstChild)
	if err != nil || first == nil {
		return nil, err
	}
	out := []*Element{first}
	cur := first
	for len(out) <= 1<<20 {
		next, err := e.client.walk(walker, cur, slotWalkerNextSibling)
		if err != nil {
			releaseAll(out)
			return nil, err
		}
		if next == nil {
			return out, nil
		}
		out = append(out, next)
		cur = next
	}
	releaseAll(out)
	return nil, fmt.Errorf("uia: child walk exceeded %d nodes", 1<<20)
}

// FindAll returns elements in scope that satisfy cond, in tree order.
// The caller must Release every returned element.
func (e *Element) FindAll(scope Scope, cond Condition) ([]*Element, error) {
	if err := e.usable(); err != nil {
		return nil, err
	}
	plan := planCondition(cond)
	raw, owned, err := e.client.build(plan)
	if err != nil {
		return nil, err
	}
	if owned {
		defer releasePtr(raw)
	}
	var arr *ole.IUnknown
	hr, _, _ := syscall.SyscallN(
		methodPtr(e.iface(), slotFindAll),
		uintptr(e.raw),
		uintptr(scope),
		uintptr(raw),
		uintptr(unsafe.Pointer(&arr)),
	)
	if err := hrErr(hr); err != nil {
		return nil, err
	}
	if arr == nil {
		return nil, nil
	}
	defer arr.Release()

	var length int32
	hr, _, _ = syscall.SyscallN(
		methodPtr(arr, slotArrayLength),
		uintptr(unsafe.Pointer(arr)),
		uintptr(unsafe.Pointer(&length)),
	)
	if err := hrErr(hr); err != nil {
		return nil, err
	}
	if length < 0 || length > 1<<20 {
		return nil, fmt.Errorf("uia: element array length %d", length)
	}
	out := make([]*Element, 0, length)
	for i := int32(0); i < length; i++ {
		var item *ole.IUnknown
		hr, _, _ = syscall.SyscallN(
			methodPtr(arr, slotArrayGetElement),
			uintptr(unsafe.Pointer(arr)),
			uintptr(i),
			uintptr(unsafe.Pointer(&item)),
		)
		if err := hrErr(hr); err != nil {
			releaseAll(out)
			return nil, err
		}
		if item == nil {
			continue
		}
		el := &Element{client: e.client, raw: unsafe.Pointer(item)}
		if plan.PostName == "" {
			out = append(out, el)
			continue
		}
		name, nerr := el.Name()
		if nerr != nil {
			_ = el.Release()
			releaseAll(out)
			return nil, nerr
		}
		if nameMatches(name, plan.PostName, plan.PostExact, plan.Normalize) {
			out = append(out, el)
			continue
		}
		_ = el.Release()
	}
	return out, nil
}

// FindFirst returns the first element in tree order that satisfies cond.
// The caller must Release it.
func (e *Element) FindFirst(scope Scope, cond Condition) (*Element, error) {
	plan := planCondition(cond)
	if plan.PostName != "" {
		all, err := e.FindAll(scope, cond)
		if err != nil {
			return nil, err
		}
		if len(all) == 0 {
			return nil, ErrNotFound
		}
		releaseAll(all[1:])
		return all[0], nil
	}
	if err := e.usable(); err != nil {
		return nil, err
	}
	raw, owned, err := e.client.build(plan)
	if err != nil {
		return nil, err
	}
	if owned {
		defer releasePtr(raw)
	}
	var found *ole.IUnknown
	hr, _, _ := syscall.SyscallN(
		methodPtr(e.iface(), slotFindFirst),
		uintptr(e.raw),
		uintptr(scope),
		uintptr(raw),
		uintptr(unsafe.Pointer(&found)),
	)
	if err := hrErr(hr); err != nil {
		return nil, err
	}
	if found == nil {
		return nil, ErrNotFound
	}
	return &Element{client: e.client, raw: unsafe.Pointer(found)}, nil
}

// Invoke calls IUIAutomationInvokePattern::Invoke.
func (e *Element) Invoke() error {
	p, err := e.pattern(PatternInvoke, &iidInvokePattern)
	if err != nil {
		return err
	}
	defer p.Release()
	hr, _, _ := syscall.SyscallN(methodPtr(p, slotInvoke), uintptr(unsafe.Pointer(p)))
	return hrErr(hr)
}

// SetValue calls IUIAutomationValuePattern::SetValue.
func (e *Element) SetValue(value string) error {
	p, err := e.pattern(PatternValue, &iidValuePattern)
	if err != nil {
		return err
	}
	defer p.Release()
	if err := validateBSTR(value); err != nil {
		return err
	}
	b := ole.SysAllocString(value)
	if b == nil && value != "" {
		return errors.New("uia: SysAllocString failed")
	}
	defer ole.SysFreeString(b)
	hr, _, _ := syscall.SyscallN(
		methodPtr(p, slotValueSetValue),
		uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(b)),
	)
	runtime.KeepAlive(b)
	return hrErr(hr)
}

// Value returns IUIAutomationValuePattern::CurrentValue.
func (e *Element) Value() (string, error) {
	p, err := e.pattern(PatternValue, &iidValuePattern)
	if err != nil {
		return "", err
	}
	defer p.Release()
	var b *uint16
	hr, _, _ := syscall.SyscallN(
		methodPtr(p, slotValueCurrentValue),
		uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(&b)),
	)
	if err := hrErr(hr); err != nil {
		return "", err
	}
	return takeBSTR(b), nil
}

func (e *Element) pattern(id int32, iid *ole.GUID) (*ole.IUnknown, error) {
	if err := e.usable(); err != nil {
		return nil, err
	}
	var out *ole.IUnknown
	hr, _, _ := syscall.SyscallN(
		methodPtr(e.iface(), slotGetCurrentPatternAs),
		uintptr(e.raw),
		uintptr(id),
		uintptr(unsafe.Pointer(iid)),
		uintptr(unsafe.Pointer(&out)),
	)
	if patternUnsupported(hr) || (hresultCode(hr) == hresultSOK && out == nil) {
		if out != nil {
			out.Release()
		}
		return nil, ErrPatternNotSupported
	}
	if err := hrErr(hr); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) build(p condPlan) (unsafe.Pointer, bool, error) {
	if err := c.thread(); err != nil {
		return nil, false, err
	}
	if p.UseTrue {
		if c.trueCond == nil {
			return nil, false, ErrClosed
		}
		return c.trueCond, false, nil
	}
	var parts []unsafe.Pointer
	releaseParts := func() {
		for _, part := range parts {
			releasePtr(part)
		}
	}
	if p.Control != 0 {
		part, err := c.createPropertyCondition(PropControlType, variantI4(int32(p.Control)))
		if err != nil {
			return nil, false, err
		}
		parts = append(parts, part)
	}
	if p.Name != "" {
		value, freeB, err := variantBSTR(p.Name)
		if err != nil {
			releaseParts()
			return nil, false, err
		}
		part, err := c.createPropertyCondition(PropName, value)
		freeB()
		if err != nil {
			releaseParts()
			return nil, false, err
		}
		parts = append(parts, part)
	}
	switch len(parts) {
	case 1:
		return parts[0], true, nil
	case 2:
		and, err := c.createAndCondition(parts[0], parts[1])
		releaseParts()
		if err != nil {
			return nil, false, err
		}
		return and, true, nil
	default:
		return nil, false, errors.New("uia: empty condition")
	}
}

// createPropertyCondition calls IUIAutomation::CreatePropertyCondition.
//
// On windows/amd64 the value parameter is a 16-byte VARIANT. The Microsoft
// x64 ABI passes a struct that is not 1, 2, 4, or 8 bytes as a pointer to
// caller-allocated memory, so the third argument is &value. Do not pass
// go-ole's VARIANT here: that type is 24 bytes on amd64.
func (c *Client) createPropertyCondition(prop int32, value variant) (unsafe.Pointer, error) {
	var out *ole.IUnknown
	hr, _, _ := syscall.SyscallN(
		methodPtr((*ole.IUnknown)(c.auto), slotCreatePropertyCondition),
		uintptr(c.auto),
		uintptr(prop),
		uintptr(unsafe.Pointer(&value)),
		uintptr(unsafe.Pointer(&out)),
	)
	runtime.KeepAlive(&value)
	if err := hrErr(hr); err != nil {
		return nil, err
	}
	if out == nil {
		return nil, errors.New("uia: CreatePropertyCondition returned nil")
	}
	return unsafe.Pointer(out), nil
}

func (c *Client) createAndCondition(a, b unsafe.Pointer) (unsafe.Pointer, error) {
	var out *ole.IUnknown
	hr, _, _ := syscall.SyscallN(
		methodPtr((*ole.IUnknown)(c.auto), slotCreateAndCondition),
		uintptr(c.auto),
		uintptr(a),
		uintptr(b),
		uintptr(unsafe.Pointer(&out)),
	)
	if err := hrErr(hr); err != nil {
		return nil, err
	}
	if out == nil {
		return nil, errors.New("uia: CreateAndCondition returned nil")
	}
	return unsafe.Pointer(out), nil
}

func (c *Client) getter(index int) (unsafe.Pointer, error) {
	var out *ole.IUnknown
	hr, _, _ := syscall.SyscallN(
		methodPtr((*ole.IUnknown)(c.auto), index),
		uintptr(c.auto),
		uintptr(unsafe.Pointer(&out)),
	)
	if err := hrErr(hr); err != nil {
		return nil, err
	}
	if out == nil {
		return nil, errors.New("uia: COM call returned a nil interface")
	}
	return unsafe.Pointer(out), nil
}

func (c *Client) walk(walker unsafe.Pointer, el *Element, index int) (*Element, error) {
	var next *ole.IUnknown
	hr, _, _ := syscall.SyscallN(
		methodPtr((*ole.IUnknown)(walker), index),
		uintptr(walker),
		uintptr(el.raw),
		uintptr(unsafe.Pointer(&next)),
	)
	if err := hrErr(hr); err != nil {
		return nil, err
	}
	if next == nil {
		return nil, nil
	}
	return &Element{client: c, raw: unsafe.Pointer(next)}, nil
}

func (e *Element) usable() error {
	if e == nil || e.raw == nil {
		return ErrReleased
	}
	return e.client.thread()
}

func (e *Element) iface() *ole.IUnknown { return (*ole.IUnknown)(e.raw) }

func (e *Element) bstr(index int) (string, error) {
	if err := e.usable(); err != nil {
		return "", err
	}
	var b *uint16
	hr, _, _ := syscall.SyscallN(
		methodPtr(e.iface(), index),
		uintptr(e.raw),
		uintptr(unsafe.Pointer(&b)),
	)
	if err := hrErr(hr); err != nil {
		return "", err
	}
	return takeBSTR(b), nil
}

func (e *Element) boolProp(index int) (bool, error) {
	if err := e.usable(); err != nil {
		return false, err
	}
	var v int32
	hr, _, _ := syscall.SyscallN(
		methodPtr(e.iface(), index),
		uintptr(e.raw),
		uintptr(unsafe.Pointer(&v)),
	)
	if err := hrErr(hr); err != nil {
		return false, err
	}
	return v != 0, nil
}

func (e *Element) i4(index int) (int32, error) {
	if err := e.usable(); err != nil {
		return 0, err
	}
	var v int32
	hr, _, _ := syscall.SyscallN(
		methodPtr(e.iface(), index),
		uintptr(e.raw),
		uintptr(unsafe.Pointer(&v)),
	)
	if err := hrErr(hr); err != nil {
		return 0, err
	}
	return v, nil
}

func methodPtr(unk *ole.IUnknown, index int) uintptr {
	// RawVTable is the COM lpVtbl. Slot 0 is QueryInterface.
	// 96 covers IUIAutomationElement through GetClickablePoint (slot 84).
	table := (*[96]uintptr)(unsafe.Pointer(unk.RawVTable))
	return table[index]
}

func releasePtr(p unsafe.Pointer) {
	if p == nil {
		return
	}
	(*ole.IUnknown)(p).Release()
}

func takeBSTR(b *uint16) string {
	if b == nil {
		return ""
	}
	s := ole.BstrToString(b)
	_ = ole.SysFreeString((*int16)(unsafe.Pointer(b)))
	return s
}

func variantBSTR(s string) (variant, func(), error) {
	if err := validateBSTR(s); err != nil {
		return variant{}, func() {}, err
	}
	b := ole.SysAllocString(s)
	if b == nil {
		return variant{}, func() {}, errors.New("uia: SysAllocString failed")
	}
	v := variant{VT: vtBSTR, Val: uint64(uintptr(unsafe.Pointer(b)))}
	return v, func() { _ = ole.SysFreeString(b) }, nil
}

func coInit() (bool, error) {
	hr, _, _ := procCoInitializeEx.Call(0, uintptr(coinitMultithreaded))
	switch hresultCode(hr) {
	case hresultSOK, hresultSFalse:
		// S_FALSE means COM was already initialized on this thread with the
		// same model. CoUninitialize must still balance this call.
		return true, nil
	case hresultRPCEChangedMode:
		return false, errors.New("uia: COM is already initialized on this thread with a different concurrency model")
	default:
		return false, ole.NewError(uintptr(hresultCode(hr)))
	}
}

// findByRuntimeIDCondition uses UIA_RuntimeIdPropertyId (VT_I4|VT_ARRAY).
// FindRuntimeID falls back to a tree walk when this returns an error or
// ErrNotFound, including a provider that does not support the condition.
func (e *Element) findByRuntimeIDCondition(id []int32) (*Element, error) {
	if err := e.usable(); err != nil {
		return nil, err
	}
	value, freeSA, err := variantInt32Array(id)
	if err != nil {
		return nil, err
	}
	raw, err := e.client.createPropertyCondition(PropRuntimeID, value)
	freeSA()
	if err != nil {
		return nil, err
	}
	defer releasePtr(raw)
	var found *ole.IUnknown
	hr, _, _ := syscall.SyscallN(
		methodPtr(e.iface(), slotFindFirst),
		uintptr(e.raw),
		uintptr(ScopeSubtree),
		uintptr(raw),
		uintptr(unsafe.Pointer(&found)),
	)
	if err := hrErr(hr); err != nil {
		if found != nil {
			found.Release()
		}
		return nil, err
	}
	if found == nil {
		return nil, ErrNotFound
	}
	return &Element{client: e.client, raw: unsafe.Pointer(found)}, nil
}

func variantInt32Array(id []int32) (variant, func(), error) {
	if len(id) == 0 || len(id) > 32 {
		return variant{}, func() {}, fmt.Errorf("uia: runtime id length %d", len(id))
	}
	sa, _, _ := procSafeArrayCreateVector.Call(uintptr(vtI4), 0, uintptr(len(id)))
	if sa == 0 {
		return variant{}, func() {}, errors.New("uia: SafeArrayCreateVector failed")
	}
	destroy := func() { _, _, _ = procSafeArrayDestroy.Call(sa) }
	for i := range id {
		idx := int32(i)
		val := id[i]
		hr, _, _ := procSafeArrayPutElement.Call(sa, uintptr(unsafe.Pointer(&idx)), uintptr(unsafe.Pointer(&val)))
		if err := hrErr(hr); err != nil {
			destroy()
			return variant{}, func() {}, err
		}
	}
	return variant{VT: vtArray | vtI4, Val: uint64(sa)}, destroy, nil
}

func readRuntimeID(sa uintptr) ([]int32, error) {
	defer procSafeArrayDestroy.Call(sa)
	var lo, hi int32
	hr, _, _ := procSafeArrayGetLBound.Call(sa, 1, uintptr(unsafe.Pointer(&lo)))
	if err := hrErr(hr); err != nil {
		return nil, err
	}
	hr, _, _ = procSafeArrayGetUBound.Call(sa, 1, uintptr(unsafe.Pointer(&hi)))
	if err := hrErr(hr); err != nil {
		return nil, err
	}
	if hi < lo {
		return []int32{}, nil
	}
	n := int64(hi) - int64(lo) + 1
	if n > 32 {
		return nil, fmt.Errorf("uia: runtime id length %d", n)
	}
	out := make([]int32, 0, n)
	for i := lo; i <= hi; i++ {
		var v int32
		idx := i
		hr, _, _ = procSafeArrayGetElement.Call(sa, uintptr(unsafe.Pointer(&idx)), uintptr(unsafe.Pointer(&v)))
		if err := hrErr(hr); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func coCreate() (*ole.IUnknown, error) {
	var unk *ole.IUnknown
	hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidCUIAutomation)),
		0,
		uintptr(clsctxInprocServer),
		uintptr(unsafe.Pointer(&iidIUIAutomation)),
		uintptr(unsafe.Pointer(&unk)),
	)
	if err := hrErr(hr); err != nil {
		return nil, err
	}
	if unk == nil {
		return nil, errors.New("uia: CoCreateInstance returned nil")
	}
	return unk, nil
}
