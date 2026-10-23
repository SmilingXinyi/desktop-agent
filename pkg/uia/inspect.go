package uia

import (
	"errors"
	"fmt"
)

// ElementInfo is a plain snapshot of one element. Name is the raw property.
// Path is the sibling-index path from the window (or from the root passed to
// Inspect). A nil Path means the path could not be computed; an empty Path
// means the element is that root.
type ElementInfo struct {
	Name         string
	ControlType  string
	AutomationID string
	ClassName    string
	Enabled      bool
	Rect         Rect
	Patterns     []string
	RuntimeID    []int32
	Path         []int
	Window       Window
}

// Node is one element in a structured tree dump. Name is the raw property.
// Path is the sibling-index path from the element Snapshot was called on.
type Node struct {
	Depth        int
	Name         string
	ControlType  string
	AutomationID string
	ClassName    string
	Enabled      bool
	Rect         Rect
	Patterns     []string
	RuntimeID    []int32
	Path         []int
	Children     []Node
}

// Info reads properties, patterns, and the runtime id. It does not compute
// an index path. Inspect adds the path.
func (e *Element) Info() (ElementInfo, error) {
	return readInfo(e)
}

// Inspect reads properties, patterns, and the runtime id of el.
// When root is non-nil, Path is the index path from root in view.
// When root is nil, Inspect walks parents to the nearest Win32 window and
// uses that window element as the path root.
func (c *Client) Inspect(el, root *Element, view View) (ElementInfo, error) {
	info, err := readInfo(el)
	if err != nil {
		return ElementInfo{}, err
	}
	var owned *Element
	if root == nil {
		w, found, err := c.windowOf(el, view)
		if err != nil {
			return ElementInfo{}, err
		}
		info.Window = w
		root = found
		owned = found
	}
	if owned != nil {
		defer func() { _ = owned.Release() }()
	}
	if root == nil {
		return info, nil
	}
	path, err := root.IndexPath(view, el, 0)
	if err == nil {
		info.Path = path
	} else if !errors.Is(err, ErrNotFound) {
		return ElementInfo{}, err
	}
	if info.Window.HWND == 0 {
		h, herr := root.NativeWindowHandle()
		if herr == nil && h != 0 {
			top := AncestorRoot(h)
			if w, werr := DescribeWindow(top); werr == nil {
				info.Window = w
			} else {
				info.Window = Window{HWND: top}
			}
		}
	}
	return info, nil
}

// Snapshot walks the subtree of e and returns a structured tree.
// Count is the number of elements visited. Truncated is set when MaxCount
// stopped the walk. The root element is not released.
func Snapshot(e *Element, opt DumpOptions) (Node, int, bool, error) {
	if e == nil {
		return Node{}, 0, false, ErrReleased
	}
	opt = clampDumpOptions(opt)
	var n int
	var trunc bool
	node, err := snapWalk(e, []int{}, 0, opt, &n, &trunc)
	return node, n, trunc, err
}

func snapWalk(e *Element, path []int, depth int, opt DumpOptions, n *int, trunc *bool) (Node, error) {
	info, err := readInfo(e)
	if err != nil {
		return Node{}, err
	}
	*n++
	node := Node{
		Depth:        depth,
		Name:         info.Name,
		ControlType:  info.ControlType,
		AutomationID: info.AutomationID,
		ClassName:    info.ClassName,
		Enabled:      info.Enabled,
		Rect:         info.Rect,
		Patterns:     info.Patterns,
		RuntimeID:    info.RuntimeID,
		Path:         append([]int{}, path...),
	}
	if depth >= opt.MaxDepth || *n >= opt.MaxCount {
		if *n >= opt.MaxCount {
			*trunc = true
		}
		return node, nil
	}
	kids, err := e.Children(opt.View)
	if err != nil {
		if hard(err) {
			return Node{}, err
		}
		return node, nil
	}
	defer releaseAll(kids)
	for i, kid := range kids {
		if *n >= opt.MaxCount {
			*trunc = true
			break
		}
		next := make([]int, len(path)+1)
		copy(next, path)
		next[len(path)] = i
		child, err := snapWalk(kid, next, depth+1, opt, n, trunc)
		if err != nil {
			return Node{}, err
		}
		node.Children = append(node.Children, child)
	}
	return node, nil
}

func readInfo(el *Element) (ElementInfo, error) {
	var info ElementInfo
	if el == nil {
		return info, ErrReleased
	}
	ct, err := el.ControlType()
	if hard(err) {
		return info, err
	}
	if err != nil || ct == 0 {
		info.ControlType = "?"
	} else {
		info.ControlType = ct.String()
	}
	if info.Name, err = softString(el.Name); err != nil {
		return info, err
	}
	if info.AutomationID, err = softString(el.AutomationID); err != nil {
		return info, err
	}
	if info.ClassName, err = softString(el.ClassName); err != nil {
		return info, err
	}
	if info.Enabled, err = softBool(el.IsEnabled); err != nil {
		return info, err
	}
	if info.Rect, err = softRect(el.Rect); err != nil {
		return info, err
	}
	patterns, err := el.Patterns()
	if hard(err) {
		return info, err
	}
	if err != nil || patterns == nil {
		info.Patterns = []string{}
	} else {
		info.Patterns = patterns
	}
	rid, err := el.RuntimeID()
	if hard(err) {
		return info, err
	}
	if err == nil {
		info.RuntimeID = rid
	}
	return info, nil
}

func (c *Client) windowOf(el *Element, view View) (Window, *Element, error) {
	if c == nil {
		return Window{}, nil, ErrClosed
	}
	var parent *Element
	cur := el
	releaseParent := func() {
		if parent != nil {
			_ = parent.Release()
			parent = nil
		}
	}
	for hop := 0; hop < 64; hop++ {
		h, err := cur.NativeWindowHandle()
		if hard(err) {
			releaseParent()
			return Window{}, nil, err
		}
		if err != nil {
			h = 0
		}
		if h != 0 {
			releaseParent()
			top := AncestorRoot(h)
			w, werr := DescribeWindow(top)
			if werr != nil {
				w = Window{HWND: top}
			}
			root, err := c.FromHandle(top)
			if err != nil {
				return Window{}, nil, err
			}
			return w, root, nil
		}
		next, err := cur.Parent(view)
		releaseParent()
		if err != nil {
			return Window{}, nil, err
		}
		if next == nil {
			root, err := c.Root()
			return Window{}, root, err
		}
		parent = next
		cur = next
	}
	releaseParent()
	return Window{}, nil, fmt.Errorf("uia: parent walk exceeded 64")
}
