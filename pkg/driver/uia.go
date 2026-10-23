package driver

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/SmilingXinyi/desktop-agent/pkg/uia"
)

const uiaFindCap = 200

// UIAWindows lists Win32 windows. Filters are class, process, title
// (case-insensitive substrings) and optional visibility. This is not ListWindows.
func (b *base) UIAWindows(ctx context.Context, query UIAWindowQuery) ([]UIAWindow, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	wins, err := uia.FindWindows(windowFilter(query))
	if err != nil {
		return nil, mapUIA(err)
	}
	out := make([]UIAWindow, 0, len(wins))
	for _, w := range wins {
		out = append(out, convWindow(w))
	}
	return out, nil
}

// UIADump returns a structured UI Automation tree for one window.
func (b *base) UIADump(ctx context.Context, req UIADumpRequest) (UIADump, error) {
	view, err := parseUIAView(req.View)
	if err != nil {
		return UIADump{}, err
	}
	v, err := b.uiaCall(ctx, func(c *uia.Client) (any, error) {
		win, root, err := openUIAWindow(c, UIASelector{
			HWND: req.HWND, Class: req.Class, Process: req.Process, Title: req.Title, Visible: req.Visible,
		})
		if err != nil {
			return UIADump{}, err
		}
		defer func() { _ = root.Release() }()
		node, n, trunc, err := uia.Snapshot(root, uia.DumpOptions{
			MaxDepth: req.Depth,
			MaxCount: req.Max,
			View:     view,
		})
		dump := UIADump{
			Window:    convWindow(win),
			View:      viewName(view),
			Count:     n,
			Truncated: trunc,
			Root:      convNode(node),
		}
		return dump, err
	})
	if err != nil {
		return UIADump{}, err
	}
	return v.(UIADump), nil
}

// UIAFind searches one window. Each element includes a selector that can be
// passed back to UIAInvoke or UIASetValue.
func (b *base) UIAFind(ctx context.Context, sel UIASelector) (UIAFindResult, error) {
	view, err := parseUIAView(sel.View)
	if err != nil {
		return UIAFindResult{}, err
	}
	v, err := b.uiaCall(ctx, func(c *uia.Client) (any, error) {
		win, root, err := openUIAWindow(c, sel)
		if err != nil {
			return UIAFindResult{}, err
		}
		defer func() { _ = root.Release() }()
		els, err := locateAll(c, root, sel, view)
		if err != nil {
			releaseEls(els)
			return UIAFindResult{}, err
		}
		trunc := false
		if len(els) > uiaFindCap {
			trunc = true
			releaseEls(els[uiaFindCap:])
			els = els[:uiaFindCap]
		}
		paths, err := root.IndexPaths(view, els, 0)
		if err != nil {
			releaseEls(els)
			return UIAFindResult{}, err
		}
		out := make([]UIAElement, 0, len(els))
		for i, el := range els {
			info, err := el.Info()
			if err != nil {
				releaseEls(els)
				return UIAFindResult{}, err
			}
			info.Window = win
			info.Path = paths[i]
			out = append(out, convInfo(info, viewName(view)))
		}
		releaseEls(els)
		return UIAFindResult{
			Window:    convWindow(win),
			Count:     len(out),
			Truncated: trunc,
			Elements:  out,
		}, nil
	})
	if err != nil {
		return UIAFindResult{}, err
	}
	return v.(UIAFindResult), nil
}

// UIAInvoke invokes the element selected by sel.
func (b *base) UIAInvoke(ctx context.Context, sel UIASelector) (UIAElement, error) {
	return b.uiaAct(ctx, sel, func(el *uia.Element) error { return el.Invoke() })
}

// UIASetValue writes value through ValuePattern. An empty value clears the control.
func (b *base) UIASetValue(ctx context.Context, sel UIASelector, value string) (UIAElement, error) {
	return b.uiaAct(ctx, sel, func(el *uia.Element) error { return el.SetValue(value) })
}

// UIAElementAt returns the element at screen point (x, y) in physical pixels.
func (b *base) UIAElementAt(ctx context.Context, x, y int) (UIAElement, error) {
	v, err := b.uiaCall(ctx, func(c *uia.Client) (any, error) {
		el, err := c.ElementFromPoint(int32(x), int32(y))
		if err != nil {
			return UIAElement{}, missElement(err)
		}
		defer func() { _ = el.Release() }()
		info, err := c.Inspect(el, nil, uia.ViewRaw)
		if err != nil {
			return UIAElement{}, err
		}
		return convInfo(info, viewName(uia.ViewRaw)), nil
	})
	if err != nil {
		return UIAElement{}, err
	}
	return v.(UIAElement), nil
}

func (b *base) uiaAct(ctx context.Context, sel UIASelector, act func(*uia.Element) error) (UIAElement, error) {
	view, err := parseUIAView(sel.View)
	if err != nil {
		return UIAElement{}, err
	}
	v, err := b.uiaCall(ctx, func(c *uia.Client) (any, error) {
		var win uia.Window
		var root *uia.Element
		var el *uia.Element
		var err error
		if sel.X != nil || sel.Y != nil {
			el, err = locateOne(c, nil, sel, view)
			if err != nil {
				return UIAElement{}, err
			}
			defer func() { _ = el.Release() }()
			info, err := c.Inspect(el, nil, view)
			if err != nil {
				return UIAElement{}, err
			}
			if err := act(el); err != nil {
				return UIAElement{}, err
			}
			return convInfo(info, viewName(view)), nil
		}
		win, root, err = openUIAWindow(c, sel)
		if err != nil {
			return UIAElement{}, err
		}
		defer func() { _ = root.Release() }()
		el, err = locateOne(c, root, sel, view)
		if err != nil {
			return UIAElement{}, err
		}
		defer func() { _ = el.Release() }()
		info, err := c.Inspect(el, root, view)
		if err != nil {
			return UIAElement{}, err
		}
		info.Window = win
		if err := act(el); err != nil {
			return UIAElement{}, err
		}
		return convInfo(info, viewName(view)), nil
	})
	if err != nil {
		return UIAElement{}, err
	}
	return v.(UIAElement), nil
}

func openUIAWindow(c *uia.Client, sel UIASelector) (uia.Window, *uia.Element, error) {
	var wins []uia.Window
	var err error
	if sel.HWND != 0 {
		w, err := uia.DescribeWindow(uia.HWND(sel.HWND))
		if err != nil {
			return uia.Window{}, nil, err
		}
		wins = []uia.Window{w}
	} else {
		wins, err = uia.FindWindows(windowFilter(UIAWindowQuery{
			Class: sel.Class, Process: sel.Process, Title: sel.Title, Visible: sel.Visible,
		}))
		if err != nil {
			return uia.Window{}, nil, err
		}
	}
	if len(wins) == 0 {
		return uia.Window{}, nil, fmt.Errorf("uia: no window matches: %w", uia.ErrNotFound)
	}
	if len(wins) != 1 {
		return uia.Window{}, nil, ambiguousWindows(wins)
	}
	el, err := c.FromHandle(wins[0].HWND)
	if err != nil {
		return uia.Window{}, nil, err
	}
	return wins[0], el, nil
}

func ambiguousWindows(wins []uia.Window) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%d windows match; pass hwnd:", len(wins))
	for i, w := range wins {
		if i == 8 {
			fmt.Fprintf(&b, " ...")
			break
		}
		fmt.Fprintf(&b, " 0x%X", uintptr(w.HWND))
	}
	return fmt.Errorf("%w: %s", ErrInvalidArgument, b.String())
}

func locateOne(c *uia.Client, root *uia.Element, sel UIASelector, view uia.View) (*uia.Element, error) {
	if sel.X != nil || sel.Y != nil {
		if sel.X == nil || sel.Y == nil {
			return nil, fmt.Errorf("%w: x and y are both required", ErrInvalidArgument)
		}
		el, err := c.ElementFromPoint(int32(*sel.X), int32(*sel.Y))
		return el, missElement(err)
	}
	if root == nil {
		return nil, fmt.Errorf("%w: a window is required", ErrInvalidArgument)
	}
	if len(sel.RuntimeID) > 0 {
		el, err := root.FindRuntimeID(view, sel.RuntimeID, 0)
		return el, missElement(err)
	}
	if sel.Path != nil {
		el, err := root.AtPath(view, sel.Path)
		return el, missElement(err)
	}
	if sel.Name != "" || sel.Control != "" {
		cond, err := conditionOf(sel)
		if err != nil {
			return nil, err
		}
		el, err := root.FindFirst(uia.ScopeSubtree, cond)
		return el, missElement(err)
	}
	return nil, fmt.Errorf("%w: selector needs path, runtime_id, point, or name", ErrInvalidArgument)
}

func locateAll(c *uia.Client, root *uia.Element, sel UIASelector, view uia.View) ([]*uia.Element, error) {
	// A direct selector returns that one element. Name and control type search the subtree.
	if sel.X != nil || sel.Y != nil || len(sel.RuntimeID) > 0 || sel.Path != nil {
		el, err := locateOne(c, root, sel, view)
		if err != nil {
			return nil, err
		}
		return []*uia.Element{el}, nil
	}
	cond, err := conditionOf(sel)
	if err != nil {
		return nil, err
	}
	if sel.Name == "" && sel.Control == "" {
		return nil, fmt.Errorf("%w: find needs a name, control, path, runtime_id, or point", ErrInvalidArgument)
	}
	els, err := root.FindAll(uia.ScopeSubtree, cond)
	return els, missElement(err)
}

// missElement labels a missing element without calling it a missing window.
// Other errors, including a missing window, pass through.
func missElement(err error) error {
	if err == nil || !errors.Is(err, uia.ErrNotFound) {
		return err
	}
	return fmt.Errorf("%w: %v", ErrElementNotFound, err)
}

func conditionOf(sel UIASelector) (uia.Condition, error) {
	ct, err := uia.ParseControlType(sel.Control)
	if err != nil {
		return uia.Condition{}, fmt.Errorf("%w: %v", ErrInvalidArgument, err)
	}
	return uia.Condition{
		Name:        sel.Name,
		Exact:       sel.Exact,
		Normalize:   normalizeOn(sel.Normalize),
		ControlType: ct,
	}, nil
}

func normalizeOn(p *bool) bool {
	if p == nil {
		return true
	}
	return *p
}

func parseUIAView(s string) (uia.View, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "raw":
		return uia.ViewRaw, nil
	case "control":
		return uia.ViewControl, nil
	default:
		return 0, fmt.Errorf("%w: view %q (want raw or control)", ErrInvalidArgument, s)
	}
}

func viewName(v uia.View) string {
	if v == uia.ViewControl {
		return "control"
	}
	return "raw"
}

func windowFilter(q UIAWindowQuery) uia.WindowFilter {
	return uia.WindowFilter{
		Class:   q.Class,
		Process: q.Process,
		Title:   q.Title,
		Visible: q.Visible,
	}
}

func convWindow(w uia.Window) UIAWindow {
	return UIAWindow{
		HWND:    uint64(w.HWND),
		Title:   w.Title,
		Class:   w.Class,
		PID:     w.PID,
		Process: w.Process,
		Visible: w.Visible,
		Rect:    convRect(w.Rect),
	}
}

func convRect(r uia.Rect) UIARect {
	return UIARect{
		Left: r.Left, Top: r.Top, Right: r.Right, Bottom: r.Bottom,
		Width: r.Width(), Height: r.Height(),
	}
}

func convNode(n uia.Node) UIANode {
	out := UIANode{
		Depth:        n.Depth,
		Name:         n.Name,
		ControlType:  n.ControlType,
		AutomationID: n.AutomationID,
		ClassName:    n.ClassName,
		Rect:         convRect(n.Rect),
		Enabled:      n.Enabled,
		Patterns:     n.Patterns,
		RuntimeID:    n.RuntimeID,
		Path:         n.Path,
	}
	if out.Path == nil {
		out.Path = []int{}
	}
	if len(n.Children) > 0 {
		out.Children = make([]UIANode, len(n.Children))
		for i := range n.Children {
			out.Children[i] = convNode(n.Children[i])
		}
	}
	return out
}

func convInfo(info uia.ElementInfo, view string) UIAElement {
	sel := UIASelector{
		HWND:      uint64(info.Window.HWND),
		View:      view,
		RuntimeID: info.RuntimeID,
		Path:      info.Path,
	}
	item := UIAElement{
		Name:         info.Name,
		ControlType:  info.ControlType,
		AutomationID: info.AutomationID,
		ClassName:    info.ClassName,
		Rect:         convRect(info.Rect),
		Enabled:      info.Enabled,
		Patterns:     info.Patterns,
		RuntimeID:    info.RuntimeID,
		Path:         info.Path,
		Selector:     sel,
	}
	if item.Patterns == nil {
		item.Patterns = []string{}
	}
	return item
}

func releaseEls(els []*uia.Element) {
	for _, el := range els {
		if el != nil {
			_ = el.Release()
		}
	}
}
