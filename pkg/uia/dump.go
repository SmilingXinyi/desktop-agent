package uia

import (
	"fmt"
	"sort"
	"strings"
)

// Dump limits. Zero selects the default. A larger caller-supplied depth or
// count is clamped: snapWalk and dumpWalk recurse, and an unbounded depth
// can overflow the stack.
const (
	defaultDumpDepth = 60
	defaultDumpCount = 20000
	maxDumpDepth     = 128
	maxDumpCount     = 100000
)

func clampDumpOptions(opt DumpOptions) DumpOptions {
	if opt.MaxDepth <= 0 {
		opt.MaxDepth = defaultDumpDepth
	} else if opt.MaxDepth > maxDumpDepth {
		opt.MaxDepth = maxDumpDepth
	}
	if opt.MaxCount <= 0 {
		opt.MaxCount = defaultDumpCount
	} else if opt.MaxCount > maxDumpCount {
		opt.MaxCount = maxDumpCount
	}
	return opt
}

type elementSnapshot struct {
	ControlType  string
	Name         string
	AutomationID string
	ClassName    string
	FrameworkID  string
	HWND         HWND
	Enabled      bool
	Offscreen    bool
	Focusable    bool
	Rect         Rect
	Value        string
}

// Format prints one element as a single line. The rectangle is
// left, top, width, height, matching the UIA half of the reference dumper.
func Format(e *Element) (string, error) {
	snap, err := snapshot(e)
	if err != nil {
		return "", err
	}
	return formatLine(0, snap), nil
}

// Dump walks the subtree of e and returns an indented tree plus a type summary.
// The root element is not released; children fetched for the walk are.
func Dump(e *Element, opt DumpOptions) (string, error) {
	if e == nil {
		return "", ErrReleased
	}
	opt = clampDumpOptions(opt)
	var b strings.Builder
	counts := map[string]int{}
	n := 0
	if err := dumpWalk(&b, e, 0, opt, &n, counts); err != nil {
		return b.String(), err
	}
	b.WriteString(dumpSummary(n, counts))
	return b.String(), nil
}

func dumpWalk(b *strings.Builder, e *Element, depth int, opt DumpOptions, n *int, counts map[string]int) error {
	if *n >= opt.MaxCount {
		return nil
	}
	snap, err := snapshot(e)
	if err != nil {
		return err
	}
	*n++
	counts[snap.ControlType]++
	b.WriteString(formatLine(depth, snap))
	if depth >= opt.MaxDepth {
		return nil
	}
	kids, err := e.Children(opt.View)
	if err != nil {
		if hard(err) {
			return err
		}
		fmt.Fprintf(b, "%s<error %v>\n", strings.Repeat(" ", (depth+1)*2), err)
		return nil
	}
	defer releaseAll(kids)
	for _, kid := range kids {
		if *n >= opt.MaxCount {
			break
		}
		if err := dumpWalk(b, kid, depth+1, opt, n, counts); err != nil {
			return err
		}
	}
	return nil
}

func snapshot(e *Element) (elementSnapshot, error) {
	var snap elementSnapshot
	if e == nil {
		return snap, ErrReleased
	}
	ct, err := e.ControlType()
	if hard(err) {
		return snap, err
	}
	if err != nil || ct == 0 {
		snap.ControlType = "?"
	} else {
		snap.ControlType = ct.String()
	}
	if snap.Name, err = softString(e.Name); err != nil {
		return snap, err
	}
	if snap.AutomationID, err = softString(e.AutomationID); err != nil {
		return snap, err
	}
	if snap.ClassName, err = softString(e.ClassName); err != nil {
		return snap, err
	}
	if snap.FrameworkID, err = softString(e.FrameworkID); err != nil {
		return snap, err
	}
	if snap.HWND, err = softHWND(e.NativeWindowHandle); err != nil {
		return snap, err
	}
	if snap.Enabled, err = softBool(e.IsEnabled); err != nil {
		return snap, err
	}
	if snap.Offscreen, err = softBool(e.IsOffscreen); err != nil {
		return snap, err
	}
	if snap.Focusable, err = softBool(e.IsKeyboardFocusable); err != nil {
		return snap, err
	}
	if snap.Rect, err = softRect(e.Rect); err != nil {
		return snap, err
	}
	value, err := e.Value()
	if hard(err) {
		return snap, err
	}
	if err == nil {
		snap.Value = value
	}
	return snap, nil
}

func softString(fn func() (string, error)) (string, error) {
	s, err := fn()
	if hard(err) {
		return "", err
	}
	if err != nil {
		return "", nil
	}
	return s, nil
}

func softBool(fn func() (bool, error)) (bool, error) {
	v, err := fn()
	if hard(err) {
		return false, err
	}
	if err != nil {
		return false, nil
	}
	return v, nil
}

func softHWND(fn func() (HWND, error)) (HWND, error) {
	v, err := fn()
	if hard(err) {
		return 0, err
	}
	if err != nil {
		return 0, nil
	}
	return v, nil
}

func softRect(fn func() (Rect, error)) (Rect, error) {
	v, err := fn()
	if hard(err) {
		return Rect{}, err
	}
	if err != nil {
		return Rect{}, nil
	}
	return v, nil
}

func formatLine(depth int, s elementSnapshot) string {
	on := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	return fmt.Sprintf("%s%s name=%q aid=%q class=%q fw=%q hwnd=0x%X enabled=%d offscreen=%d focusable=%d rect=[%d,%d,%d,%d] value=%q\n",
		strings.Repeat(" ", depth*2),
		s.ControlType,
		s.Name,
		s.AutomationID,
		s.ClassName,
		s.FrameworkID,
		uintptr(s.HWND),
		on(s.Enabled),
		on(s.Offscreen),
		on(s.Focusable),
		s.Rect.Left, s.Rect.Top, s.Rect.Width(), s.Rect.Height(),
		s.Value,
	)
}

func dumpSummary(n int, counts map[string]int) string {
	type pair struct {
		name string
		n    int
	}
	pairs := make([]pair, 0, len(counts))
	for name, count := range counts {
		pairs = append(pairs, pair{name, count})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].n != pairs[j].n {
			return pairs[i].n > pairs[j].n
		}
		return pairs[i].name < pairs[j].name
	})
	parts := make([]string, len(pairs))
	for i, p := range pairs {
		parts[i] = fmt.Sprintf("%s=%d", p.name, p.n)
	}
	return fmt.Sprintf("# UIA elements: %d; by type: %s\n", n, strings.Join(parts, ", "))
}

func releaseAll(els []*Element) {
	for _, el := range els {
		_ = el.Release()
	}
}
