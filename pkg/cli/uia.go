package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/uia"
)

func (a *App) cmdUIA(args []string) int {
	if len(args) == 0 {
		a.printUIAUsage()
		return ExitUsage
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "windows", "list", "ls":
		return a.cmdUIAWindows(rest)
	case "dump":
		return a.cmdUIADump(rest)
	case "find":
		return a.cmdUIAFind(rest)
	case "invoke":
		return a.cmdUIAInvoke(rest)
	case "set":
		return a.cmdUIASet(rest)
	case "at":
		return a.cmdUIAAt(rest)
	default:
		fmt.Fprintf(a.opts.Stderr, "unknown uia command %q\n\n", sub)
		a.printUIAUsage()
		return ExitUsage
	}
}

func (a *App) printUIAUsage() {
	fmt.Fprint(a.opts.Stderr, strings.TrimSpace(`
UI Automation (windows/amd64, including CGO_ENABLED=0):

  desktop-agent uia windows [--class s] [--process s] [--title s] [--visible true|false]
  desktop-agent uia dump    [--hwnd 0x..] [--class s] [--process s] [--title s] [--visible true|false]
                    [--depth n] [--max n] [--view raw|control]
  desktop-agent uia find    [--hwnd|--class|--process|--title|--visible]
                    [--name s] [--exact] [--normalize] [--control Button]
                    [--path 0/2/1] [--runtime-id 42.7.1] [--x n --y n] [--view raw|control]
  desktop-agent uia invoke  (same element selectors as find)
  desktop-agent uia set     --value text (same element selectors as find)
  desktop-agent uia at      --x n --y n

Name matching strips private-use icon glyphs unless --normalize=false.
Raw names are still printed. --path and --runtime-id come from a previous find or dump.
uia at uses ElementFromPoint. A transparent overlay (for example Xunlei
suspension-renderer) can be hit instead of the control under it. For an
unnamed button, prefer --path or --runtime-id.
`)+"\n")
}

func (a *App) withUIA(fn func(context.Context, driver.Driver) error) int {
	drv := a.opts.NewDriver()
	defer func() { _ = drv.Close() }()
	if err := fn(context.Background(), drv); err != nil {
		return a.finishUIA(err)
	}
	return ExitOK
}

func (a *App) finishUIA(err error) int {
	if err == nil {
		return ExitOK
	}
	if errors.Is(err, driver.ErrUnsupported) {
		fmt.Fprintf(a.opts.Stderr, "error: %v\n\n", err)
		fmt.Fprintln(a.opts.Stderr, "UI Automation runs on windows/amd64, including a CGO_ENABLED=0 build.")
		fmt.Fprintln(a.opts.Stderr, "This platform cannot host the COM client.")
		return ExitUnavailable
	}
	return a.fail(err)
}

func (a *App) cmdUIAWindows(args []string) int {
	fs := flag.NewFlagSet("uia windows", flag.ContinueOnError)
	fs.SetOutput(a.opts.Stderr)
	class := fs.String("class", "", "case-insensitive substring of the Win32 class")
	process := fs.String("process", "", "case-insensitive substring of the process name")
	title := fs.String("title", "", "case-insensitive substring of the window title")
	visible := fs.String("visible", "", "true or false; omit to ignore visibility")
	if err := fs.Parse(args); err != nil {
		return ExitUsage
	}
	vis, err := parseVisibleFlag(*visible)
	if err != nil {
		fmt.Fprintln(a.opts.Stderr, err)
		return ExitUsage
	}
	return a.withUIA(func(ctx context.Context, drv driver.Driver) error {
		list, err := drv.UIAWindows(ctx, driver.UIAWindowQuery{
			Class: *class, Process: *process, Title: *title, Visible: vis,
		})
		if err != nil {
			return err
		}
		if a.opts.JSON {
			return writeJSON(a.opts.Stdout, map[string]any{"count": len(list), "windows": list})
		}
		if len(list) == 0 {
			fmt.Fprintln(a.opts.Stdout, "no windows")
			return nil
		}
		for _, w := range list {
			fmt.Fprintln(a.opts.Stdout, formatUIAWindow(w))
		}
		return nil
	})
}

func (a *App) cmdUIADump(args []string) int {
	fs := flag.NewFlagSet("uia dump", flag.ContinueOnError)
	fs.SetOutput(a.opts.Stderr)
	req, err := addWindowFlags(fs)
	depth := fs.Int("depth", 0, "maximum depth (0 uses 60; values above 128 are clamped)")
	maxNodes := fs.Int("max", 0, "maximum elements (0 uses 20000; values above 100000 are clamped)")
	if err != nil {
		fmt.Fprintln(a.opts.Stderr, err)
		return ExitUsage
	}
	if err := fs.Parse(args); err != nil {
		return ExitUsage
	}
	dumpReq, err := req.buildDump(*depth, *maxNodes)
	if err != nil {
		fmt.Fprintln(a.opts.Stderr, err)
		return ExitUsage
	}
	return a.withUIA(func(ctx context.Context, drv driver.Driver) error {
		dump, err := drv.UIADump(ctx, dumpReq)
		if err != nil {
			return err
		}
		if a.opts.JSON {
			return writeJSON(a.opts.Stdout, dump)
		}
		fmt.Fprintln(a.opts.Stdout, formatUIAWindow(dump.Window))
		writeUIATree(a.opts.Stdout, dump.Root)
		fmt.Fprintf(a.opts.Stdout, "# UIA elements: %d view=%s\n", dump.Count, dump.View)
		if dump.Truncated {
			fmt.Fprintln(a.opts.Stdout, "# truncated")
		}
		return nil
	})
}

func (a *App) cmdUIAFind(args []string) int {
	return a.cmdUIASelect(args, "uia find", func(ctx context.Context, drv driver.Driver, sel driver.UIASelector) error {
		found, err := drv.UIAFind(ctx, sel)
		if err != nil {
			return err
		}
		if a.opts.JSON {
			return writeJSON(a.opts.Stdout, found)
		}
		fmt.Fprintln(a.opts.Stdout, formatUIAWindow(found.Window))
		for _, el := range found.Elements {
			writeUIAElement(a.opts.Stdout, el)
		}
		fmt.Fprintf(a.opts.Stdout, "# matches: %d\n", found.Count)
		return nil
	})
}

func (a *App) cmdUIAInvoke(args []string) int {
	return a.cmdUIASelect(args, "uia invoke", func(ctx context.Context, drv driver.Driver, sel driver.UIASelector) error {
		el, err := drv.UIAInvoke(ctx, sel)
		if err != nil {
			return err
		}
		if a.opts.JSON {
			return writeJSON(a.opts.Stdout, el)
		}
		fmt.Fprint(a.opts.Stdout, "invoke: ")
		writeUIAElement(a.opts.Stdout, el)
		fmt.Fprintln(a.opts.Stdout, "Invoked via InvokePattern")
		return nil
	})
}

func (a *App) cmdUIASet(args []string) int {
	fs := flag.NewFlagSet("uia set", flag.ContinueOnError)
	fs.SetOutput(a.opts.Stderr)
	flags := addSelectorFlags(fs)
	value := fs.String("value", "", "text passed to ValuePattern.SetValue; empty clears")
	if err := fs.Parse(args); err != nil {
		return ExitUsage
	}
	saw := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "value" {
			saw = true
		}
	})
	if !saw {
		fmt.Fprintln(a.opts.Stderr, "uia set requires --value (use --value \"\" to clear)")
		return ExitUsage
	}
	sel, err := flags.selector()
	if err != nil {
		fmt.Fprintln(a.opts.Stderr, err)
		return ExitUsage
	}
	return a.withUIA(func(ctx context.Context, drv driver.Driver) error {
		el, err := drv.UIASetValue(ctx, sel, *value)
		if err != nil {
			return err
		}
		if a.opts.JSON {
			return writeJSON(a.opts.Stdout, el)
		}
		fmt.Fprint(a.opts.Stdout, "set-value: ")
		writeUIAElement(a.opts.Stdout, el)
		fmt.Fprintln(a.opts.Stdout, "SetValue ok")
		return nil
	})
}

func (a *App) cmdUIAAt(args []string) int {
	fs := flag.NewFlagSet("uia at", flag.ContinueOnError)
	fs.SetOutput(a.opts.Stderr)
	x := fs.Int("x", 0, "screen x in physical pixels")
	y := fs.Int("y", 0, "screen y in physical pixels")
	if err := fs.Parse(args); err != nil {
		return ExitUsage
	}
	sawX, sawY := false, false
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "x":
			sawX = true
		case "y":
			sawY = true
		}
	})
	if !sawX || !sawY {
		fmt.Fprintln(a.opts.Stderr, "uia at requires --x and --y")
		return ExitUsage
	}
	return a.withUIA(func(ctx context.Context, drv driver.Driver) error {
		el, err := drv.UIAElementAt(ctx, *x, *y)
		if err != nil {
			return err
		}
		if a.opts.JSON {
			return writeJSON(a.opts.Stdout, el)
		}
		fmt.Fprint(a.opts.Stdout, "at: ")
		writeUIAElement(a.opts.Stdout, el)
		return nil
	})
}

func (a *App) cmdUIASelect(args []string, name string, fn func(context.Context, driver.Driver, driver.UIASelector) error) int {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(a.opts.Stderr)
	flags := addSelectorFlags(fs)
	if err := fs.Parse(args); err != nil {
		return ExitUsage
	}
	sel, err := flags.selector()
	if err != nil {
		fmt.Fprintln(a.opts.Stderr, err)
		return ExitUsage
	}
	return a.withUIA(func(ctx context.Context, drv driver.Driver) error {
		return fn(ctx, drv, sel)
	})
}

type windowFlags struct {
	hwnd, class, process, title, visible, view *string
}

type selectorFlags struct {
	windowFlags
	name, control, path, runtimeID *string
	exact, normalize               *bool
	x, y                           *int
	sawX, sawY                     bool
	fs                             *flag.FlagSet
}

func addWindowFlags(fs *flag.FlagSet) (windowFlags, error) {
	return windowFlags{
		hwnd:    fs.String("hwnd", "", "window handle, decimal or 0x-hex"),
		class:   fs.String("class", "", "case-insensitive substring of the Win32 class"),
		process: fs.String("process", "", "case-insensitive substring of the process name"),
		title:   fs.String("title", "", "case-insensitive substring of the window title"),
		visible: fs.String("visible", "", "true or false; omit to ignore visibility"),
		view:    fs.String("view", "raw", "tree view: raw or control"),
	}, nil
}

func addSelectorFlags(fs *flag.FlagSet) *selectorFlags {
	w, _ := addWindowFlags(fs)
	s := &selectorFlags{
		windowFlags: w,
		name:        fs.String("name", "", "element name; substring unless --exact"),
		control:     fs.String("control", "", "control type such as Button or Edit"),
		path:        fs.String("path", "", "sibling-index path such as 0/2/1"),
		runtimeID:   fs.String("runtime-id", "", "runtime id such as 42.7.1"),
		exact:       fs.Bool("exact", false, "match the whole name"),
		normalize:   fs.Bool("normalize", true, "strip private-use icon glyphs before name match"),
		x:           fs.Int("x", 0, "screen x in physical pixels"),
		y:           fs.Int("y", 0, "screen y in physical pixels"),
		fs:          fs,
	}
	return s
}

func (f windowFlags) query() (driver.UIAWindowQuery, uint64, string, error) {
	vis, err := parseVisibleFlag(*f.visible)
	if err != nil {
		return driver.UIAWindowQuery{}, 0, "", err
	}
	var hwnd uint64
	if strings.TrimSpace(*f.hwnd) != "" {
		h, err := uia.ParseHWND(*f.hwnd)
		if err != nil {
			return driver.UIAWindowQuery{}, 0, "", err
		}
		hwnd = uint64(h)
	}
	return driver.UIAWindowQuery{
		Class: *f.class, Process: *f.process, Title: *f.title, Visible: vis,
	}, hwnd, *f.view, nil
}

func (f windowFlags) buildDump(depth, maxNodes int) (driver.UIADumpRequest, error) {
	q, hwnd, view, err := f.query()
	if err != nil {
		return driver.UIADumpRequest{}, err
	}
	return driver.UIADumpRequest{
		HWND: hwnd, Class: q.Class, Process: q.Process, Title: q.Title, Visible: q.Visible,
		Depth: depth, Max: maxNodes, View: view,
	}, nil
}

func (f *selectorFlags) selector() (driver.UIASelector, error) {
	f.fs.Visit(func(fl *flag.Flag) {
		switch fl.Name {
		case "x":
			f.sawX = true
		case "y":
			f.sawY = true
		}
	})
	q, hwnd, view, err := f.query()
	if err != nil {
		return driver.UIASelector{}, err
	}
	norm := *f.normalize
	sel := driver.UIASelector{
		HWND: hwnd, Class: q.Class, Process: q.Process, Title: q.Title, Visible: q.Visible,
		View: view, Name: *f.name, Exact: *f.exact, Normalize: &norm, Control: *f.control,
	}
	if strings.TrimSpace(*f.path) != "" {
		p, err := uia.ParseIndexPath(*f.path)
		if err != nil {
			return driver.UIASelector{}, err
		}
		sel.Path = p
	}
	if strings.TrimSpace(*f.runtimeID) != "" {
		id, err := uia.ParseRuntimeID(*f.runtimeID)
		if err != nil {
			return driver.UIASelector{}, err
		}
		sel.RuntimeID = id
	}
	if f.sawX || f.sawY {
		if !f.sawX || !f.sawY {
			return driver.UIASelector{}, errors.New("x and y must be set together")
		}
		x, y := *f.x, *f.y
		sel.X, sel.Y = &x, &y
	}
	return sel, nil
}

func parseVisibleFlag(s string) (*bool, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	v, err := strconv.ParseBool(s)
	if err != nil {
		return nil, fmt.Errorf("visible must be true or false, got %q", s)
	}
	return &v, nil
}

func formatUIAWindow(w driver.UIAWindow) string {
	vis := 0
	if w.Visible {
		vis = 1
	}
	proc := w.Process
	if proc == "" {
		proc = "?"
	}
	return fmt.Sprintf("hwnd=0x%X class=%q title=%q pid=%d(%s) visible=%d rect=%s",
		w.HWND, w.Class, w.Title, w.PID, proc, vis, formatUIARect(w.Rect))
}

func formatUIARect(r driver.UIARect) string {
	return fmt.Sprintf("L=%d T=%d R=%d B=%d (%dx%d)", r.Left, r.Top, r.Right, r.Bottom, r.Width, r.Height)
}

func writeUIAElement(w io.Writer, el driver.UIAElement) {
	fmt.Fprintf(w, "%s name=%q aid=%q class=%q enabled=%v patterns=%s path=%s runtime_id=%s rect=%s\n",
		el.ControlType, el.Name, el.AutomationID, el.ClassName, el.Enabled,
		strings.Join(el.Patterns, ","),
		uia.FormatIndexPath(el.Path),
		uia.FormatRuntimeID(el.RuntimeID),
		formatUIARect(el.Rect))
	fmt.Fprintf(w, "  selector hwnd=0x%X view=%s path=%s runtime_id=%s\n",
		el.Selector.HWND, el.Selector.View,
		uia.FormatIndexPath(el.Selector.Path),
		uia.FormatRuntimeID(el.Selector.RuntimeID))
}

func writeUIATree(w io.Writer, n driver.UIANode) {
	fmt.Fprintf(w, "%s%s name=%q aid=%q class=%q enabled=%v patterns=%s path=%s runtime_id=%s rect=%s\n",
		strings.Repeat("  ", n.Depth),
		n.ControlType, n.Name, n.AutomationID, n.ClassName, n.Enabled,
		strings.Join(n.Patterns, ","),
		uia.FormatIndexPath(n.Path),
		uia.FormatRuntimeID(n.RuntimeID),
		formatUIARect(n.Rect))
	for _, child := range n.Children {
		writeUIATree(w, child)
	}
}
