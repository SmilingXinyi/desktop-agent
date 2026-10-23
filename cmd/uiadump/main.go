// Command uiadump lists Win32 windows and drives UI Automation on windows/amd64.
//
// Build:
//
//	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o uiadump.exe ./cmd/uiadump
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/SmilingXinyi/desktop-agent/pkg/uia"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("uiadump", flag.ContinueOnError)
	fs.SetOutput(stderr)
	class := fs.String("class", "", "case-insensitive substring of the Win32 class name")
	process := fs.String("process", "", "case-insensitive substring of the process image name (for example thunder)")
	title := fs.String("title", "", "case-insensitive substring of the window title")
	visible := fs.Bool("visible", false, "only list visible windows")
	children := fs.Bool("children", false, "also list direct Win32 child windows")
	hwndFlag := fs.String("hwnd", "", "target window handle, decimal or 0x-hex")
	dump := fs.Bool("dump", false, "print the UI Automation tree of the target window")
	depth := fs.Int("depth", 60, "maximum dump depth; values <= 0 use 60; values above 128 are clamped")
	maxNodes := fs.Int("max", 20000, "maximum elements Dump will visit; values <= 0 use 20000; values above 100000 are clamped")
	viewName := fs.String("view", "raw", "tree view: raw or control")
	invoke := fs.String("invoke", "", "invoke by name, or invoke the element selected by -path / -runtime-id / -at")
	controlName := fs.String("control", "", "control type for -invoke / -set-value (Button, Edit, ...)")
	exact := fs.Bool("exact", false, "match -invoke / -set-name against the full Name")
	normalize := fs.Bool("normalize", true, "strip private-use icon glyphs and trim whitespace before name match; raw names are still printed")
	pathFlag := fs.String("path", "", "sibling-index path from the window, such as 0/2/1")
	runtimeFlag := fs.String("runtime-id", "", "runtime id such as 42.7.1")
	atFlag := fs.String("at", "", "screen point x,y in physical pixels (ElementFromPoint)")
	jsonOut := fs.Bool("json", false, "print the selected element as JSON")
	setName := fs.String("set-name", "", "Name substring of the element to SetValue (optional)")
	setValue := fs.String("set-value", "", "text passed to ValuePattern.SetValue; presence of the flag enables the write")
	fs.Usage = func() {
		fmt.Fprintf(stderr, "usage: uiadump [flags]\n\n")
		fmt.Fprintf(stderr, "List top-level windows, dump a UI Automation tree, invoke an element, or set an Edit value.\n")
		fmt.Fprintf(stderr, "Chromium/Electron apps must be started with --force-renderer-accessibility.\n")
		fmt.Fprintf(stderr, "Run uiadump in the interactive user session, not session 0.\n\n")
		fs.PrintDefaults()
		fmt.Fprintf(stderr, "\nexamples:\n")
		fmt.Fprintf(stderr, "  uiadump -process thunder -class Chrome_WidgetWin_0\n")
		fmt.Fprintf(stderr, "  uiadump -process thunder -title 迅雷 -visible -dump\n")
		fmt.Fprintf(stderr, "  uiadump -process thunder -title 迅雷 -visible -invoke \"新建任务\" -control Button\n")
		fmt.Fprintf(stderr, "  uiadump -hwnd 0x301E0 -set-name \"添加多个下载链接\" -set-value \"https://example.com/a.zip\"\n")
		fmt.Fprintf(stderr, "  uiadump -hwnd 0x40128 -path 3/0/0/0/13/0/2/0/2/0 -invoke -\n")
		fmt.Fprintf(stderr, "  uiadump -at 580,520 -json\n")
		fmt.Fprintf(stderr, "  uiadump -hwnd 0x40128 -runtime-id 42.7.1 -invoke -\n")
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "unexpected arguments: %s\n", strings.Join(fs.Args(), " "))
		fs.Usage()
		return 2
	}

	sawSet := false
	sawControl := false
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "set-value":
			sawSet = true
		case "control":
			sawControl = true
		}
	})
	view := uia.ViewRaw
	switch strings.ToLower(*viewName) {
	case "raw", "":
		view = uia.ViewRaw
	case "control":
		view = uia.ViewControl
	default:
		fmt.Fprintf(stderr, "unknown -view %q (want raw or control)\n", *viewName)
		return 2
	}
	var control uia.ControlType
	if sawControl {
		var err error
		control, err = uia.ParseControlType(*controlName)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
	}

	var (
		path     []int
		hasPath  bool
		rid      []int32
		px, py   int32
		hasPoint bool
	)
	if strings.TrimSpace(*pathFlag) != "" {
		var err error
		path, err = uia.ParseIndexPath(*pathFlag)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		hasPath = true
	}
	if strings.TrimSpace(*runtimeFlag) != "" {
		var err error
		rid, err = uia.ParseRuntimeID(*runtimeFlag)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
	}
	if strings.TrimSpace(*atFlag) != "" {
		var err error
		px, py, err = uia.ParsePoint(*atFlag)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		hasPoint = true
	}
	direct := hasPoint || hasPath || len(rid) > 0

	uia.PrepareConsole()
	if sid, interactive, err := uia.InteractiveSession(); err == nil && !interactive {
		fmt.Fprintf(stderr, "warning: session %d is not an interactive desktop; UI Automation cannot see the logged-on user's windows\n", sid)
	}

	// A screen point does not need a window. Path and runtime id do.
	needsWindow := *dump || hasPath || len(rid) > 0 || ((*invoke != "" || sawSet) && !hasPoint)
	action := *dump || *invoke != "" || sawSet || direct
	filtered := *hwndFlag != "" || *class != "" || *process != "" || *title != "" || *visible
	var targets []uia.Window
	var err error
	if needsWindow || !action || filtered {
		filter := uia.WindowFilter{
			Class:       *class,
			Title:       *title,
			Process:     *process,
			VisibleOnly: *visible,
		}
		if *hwndFlag != "" {
			var hwnd uia.HWND
			hwnd, err = uia.ParseHWND(*hwndFlag)
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 2
			}
			var w uia.Window
			w, err = uia.DescribeWindow(hwnd)
			if err != nil {
				fmt.Fprintln(stderr, err)
				if errors.Is(err, uia.ErrNotFound) || errors.Is(err, uia.ErrUnsupported) {
					return 2
				}
				return 1
			}
			targets = []uia.Window{w}
		} else {
			targets, err = uia.FindWindows(filter)
			if err != nil {
				fmt.Fprintln(stderr, err)
				if errors.Is(err, uia.ErrUnsupported) {
					return 2
				}
				return 1
			}
		}
	}
	if needsWindow {
		if len(targets) == 0 {
			fmt.Fprintln(stderr, "no window matches the filter")
			return 2
		}
		if action && len(targets) != 1 {
			fmt.Fprintf(stderr, "%d windows match; pass -hwnd:\n", len(targets))
			printWindows(stderr, targets, *children)
			return 2
		}
		printWindows(stdout, targets, *children)
		if !action {
			return 0
		}
	} else if !action {
		if len(targets) == 0 {
			fmt.Fprintln(stderr, "no window matches the filter")
			return 2
		}
		printWindows(stdout, targets, *children)
		return 0
	} else if filtered {
		printWindows(stdout, targets, *children)
	}

	if *invoke != "" && sawSet {
		fmt.Fprintln(stderr, "note: -invoke and -set-value both run against this window; the new-task dialog is a separate top-level window, so set its edit in a second run")
	}

	client, err := uia.New()
	if err != nil {
		fmt.Fprintln(stderr, err)
		if errors.Is(err, uia.ErrUnsupported) {
			return 2
		}
		return 1
	}
	defer client.Close()

	var el *uia.Element
	if needsWindow {
		el, err = client.FromHandle(targets[0].HWND)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		defer el.Release()
	}

	if *dump {
		text, err := uia.Dump(el, uia.DumpOptions{MaxDepth: *depth, MaxCount: *maxNodes, View: view})
		fmt.Fprint(stdout, text)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if strings.Contains(targets[0].Class, "Chrome_WidgetWin") && elementCount(text) < 20 {
			fmt.Fprintln(stderr, "note: this Chromium/Electron window has almost no UI Automation tree; start the target process with --force-renderer-accessibility")
		}
	}

	if direct {
		found, err := selectElement(client, el, view, hasPoint, px, py, rid, hasPath, path, *maxNodes)
		if err != nil {
			fmt.Fprintln(stderr, err)
			if errors.Is(err, uia.ErrNotFound) {
				return 2
			}
			return 1
		}
		defer found.Release()
		if err := printSelected(stdout, client, el, found, view, *jsonOut); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if *invoke != "" {
			if err := found.Invoke(); err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			fmt.Fprintln(stdout, "Invoked via InvokePattern")
		}
		if sawSet {
			if err := found.SetValue(*setValue); err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			fmt.Fprintln(stdout, "SetValue ok")
		}
		return 0
	}

	if *invoke != "" {
		found, err := el.FindFirst(uia.ScopeSubtree, uia.Condition{
			Name:        *invoke,
			Exact:       *exact,
			Normalize:   *normalize,
			ControlType: control,
		})
		if err != nil {
			fmt.Fprintf(stderr, "invoke %q: %v\n", *invoke, err)
			if errors.Is(err, uia.ErrNotFound) {
				return 2
			}
			return 1
		}
		defer found.Release()
		if err := printSelected(stdout, client, el, found, view, *jsonOut); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := found.Invoke(); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintln(stdout, "Invoked via InvokePattern")
	}

	if sawSet {
		setControl := uia.ControlEdit
		if sawControl {
			setControl = control
		}
		found, err := el.FindFirst(uia.ScopeSubtree, uia.Condition{
			Name:        *setName,
			Exact:       *exact,
			Normalize:   *normalize,
			ControlType: setControl,
		})
		if err != nil {
			fmt.Fprintf(stderr, "set-value %q: %v\n", *setName, err)
			if errors.Is(err, uia.ErrNotFound) {
				return 2
			}
			return 1
		}
		defer found.Release()
		if err := printSelected(stdout, client, el, found, view, *jsonOut); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := found.SetValue(*setValue); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintln(stdout, "SetValue ok")
	}
	return 0
}

func selectElement(client *uia.Client, root *uia.Element, view uia.View, hasPoint bool, x, y int32, rid []int32, hasPath bool, path []int, max int) (*uia.Element, error) {
	switch {
	case hasPoint:
		return client.ElementFromPoint(x, y)
	case len(rid) > 0:
		return root.FindRuntimeID(view, rid, max)
	case hasPath:
		return root.AtPath(view, path)
	default:
		return nil, errors.New("uia: no selector")
	}
}

func printSelected(w io.Writer, client *uia.Client, root, el *uia.Element, view uia.View, asJSON bool) error {
	info, err := client.Inspect(el, root, view)
	if err != nil {
		return err
	}
	if asJSON {
		payload := map[string]any{
			"name":         info.Name,
			"control_type": info.ControlType,
			"aid":          info.AutomationID,
			"class":        info.ClassName,
			"enabled":      info.Enabled,
			"patterns":     info.Patterns,
			"runtime_id":   info.RuntimeID,
			"path":         info.Path,
			"rect": map[string]int32{
				"left": info.Rect.Left, "top": info.Rect.Top,
				"right": info.Rect.Right, "bottom": info.Rect.Bottom,
				"width": info.Rect.Width(), "height": info.Rect.Height(),
			},
		}
		if info.Window.HWND != 0 {
			payload["hwnd"] = uint64(info.Window.HWND)
		}
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(payload)
	}
	line, err := uia.Format(el)
	if err != nil {
		return err
	}
	fmt.Fprint(w, line)
	fmt.Fprintf(w, "  path=%s runtime_id=%s\n", uia.FormatIndexPath(info.Path), uia.FormatRuntimeID(info.RuntimeID))
	return nil
}

func printWindows(w io.Writer, wins []uia.Window, children bool) {
	for _, win := range wins {
		fmt.Fprintln(w, win.String())
		if !children {
			continue
		}
		kids, err := uia.ChildWindows(win.HWND)
		if err != nil {
			fmt.Fprintf(w, "  children: %v\n", err)
			continue
		}
		for _, kid := range kids {
			fmt.Fprintf(w, "  %s\n", kid.String())
		}
	}
}

func elementCount(dump string) int {
	const prefix = "# UIA elements: "
	i := strings.LastIndex(dump, prefix)
	if i < 0 {
		return -1
	}
	var n int
	if _, err := fmt.Sscanf(dump[i+len(prefix):], "%d", &n); err != nil {
		return -1
	}
	return n
}
