// Command uiadump lists Win32 windows and drives UI Automation on windows/amd64.
//
// Build:
//
//	GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o uiadump.exe ./cmd/uiadump
package main

import (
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
	depth := fs.Int("depth", 60, "maximum dump depth; values <= 0 use 60")
	maxNodes := fs.Int("max", 20000, "maximum elements Dump will visit; values <= 0 use 20000")
	viewName := fs.String("view", "raw", "tree view: raw or control")
	invoke := fs.String("invoke", "", "invoke the first element whose Name contains this text")
	controlName := fs.String("control", "", "control type for -invoke / -set-value (Button, Edit, ...)")
	exact := fs.Bool("exact", false, "match -invoke / -set-name against the full Name")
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

	uia.PrepareConsole()
	if sid, interactive, err := uia.InteractiveSession(); err == nil && !interactive {
		fmt.Fprintf(stderr, "warning: session %d is not an interactive desktop; UI Automation cannot see the logged-on user's windows\n", sid)
	}

	filter := uia.WindowFilter{
		Class:       *class,
		Title:       *title,
		Process:     *process,
		VisibleOnly: *visible,
	}
	var targets []uia.Window
	var err error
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

	action := *dump || *invoke != "" || sawSet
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

	el, err := client.FromHandle(targets[0].HWND)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer el.Release()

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

	if *invoke != "" {
		found, err := el.FindFirst(uia.ScopeSubtree, uia.Condition{
			Name:        *invoke,
			Exact:       *exact,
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
		line, err := uia.Format(found)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprint(stdout, "invoke: "+line)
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
		line, err := uia.Format(found)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprint(stdout, "set-value: "+line)
		if err := found.SetValue(*setValue); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintln(stdout, "SetValue ok")
	}
	return 0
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
