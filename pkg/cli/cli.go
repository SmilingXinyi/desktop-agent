// Package cli implements the desktop-agent command-line interface.
//
// Commands map one-to-one onto Driver capabilities for local verification:
//
//	desktop-agent serve
//	desktop-agent windows list|get|focus|lock|unlock|locked
//	desktop-agent screen displays|scale|capture
//	desktop-agent mouse position|move|click|click-image|move-image|drag|drag-image|scroll
//	desktop-agent keyboard tap|shortcut|type
//	desktop-agent app open
//	desktop-agent exec
//	desktop-agent uia windows|dump|find|invoke|set|at
package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
)

// Exit codes.
const (
	ExitOK          = 0
	ExitUsage       = 2
	ExitUnavailable = 3
	ExitFailed      = 1
)

// Options customizes CLI execution (tests inject Driver / IO).
type Options struct {
	Stdout       io.Writer
	Stderr       io.Writer
	NewDriver    func() driver.Driver
	ServeFunc    func(ctx context.Context, args []string) error
	JSON         bool
	CaptureQuiet bool
}

// App is a CLI application instance.
type App struct {
	opts Options
}

// New creates an App with defaults.
func New(opts Options) *App {
	if opts.Stdout == nil {
		opts.Stdout = os.Stdout
	}
	if opts.Stderr == nil {
		opts.Stderr = os.Stderr
	}
	if opts.NewDriver == nil {
		opts.NewDriver = driver.New
	}
	return &App{opts: opts}
}

// Run parses args (without program name) and executes a command.
func (a *App) Run(args []string) int {
	// Reset per-invocation global flags so prior --json/--quiet do not stick.
	a.opts.JSON = false
	a.opts.CaptureQuiet = false
	args = stripGlobalFlags(args, &a.opts)
	if len(args) == 0 {
		a.printUsage()
		return ExitUsage
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "help", "-h", "--help":
		a.printUsage()
		return ExitOK
	case "version":
		fmt.Fprintln(a.opts.Stdout, "desktop-agent "+Version)
		return ExitOK
	case "serve":
		return a.cmdServe(rest)
	case "inspect", "doctor", "check":
		return a.cmdInspect(rest)
	case "setup":
		return a.cmdSetup(rest)
	case "windows", "window", "win":
		return a.cmdWindows(rest)
	case "screen":
		return a.cmdScreen(rest)
	case "mouse":
		return a.cmdMouse(rest)
	case "keyboard", "key":
		return a.cmdKeyboard(rest)
	case "app", "apps":
		return a.cmdApp(rest)
	case "uia":
		return a.cmdUIA(rest)
	case "exec", "system":
		if cmd == "system" {
			if len(rest) == 0 || (rest[0] != "exec" && rest[0] != "run") {
				fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent system exec ...")
				return ExitUsage
			}
			rest = rest[1:]
		}
		return a.cmdExec(rest)
	default:
		fmt.Fprintf(a.opts.Stderr, "unknown command %q\n\n", cmd)
		a.printUsage()
		return ExitUsage
	}
}

// Execute is a convenience wrapper used by main.
func Execute(args []string) int {
	return New(Options{}).Run(args)
}

func (a *App) printUsage() {
	fmt.Fprint(a.opts.Stderr, strings.TrimSpace(`
desktop-agent — local desktop automation CLI

Usage:
  desktop-agent <command> [flags]

Commands:
  inspect               Full-pipeline inspection (alias: doctor, check)
  setup                 macOS: clear quarantine, open Privacy panes, check grants
  serve                 Start HTTP / WebSocket / gRPC servers
  windows list          List top-level windows ([--contains] [--title] [--owner] [--pid])
  windows get <id>      Get window info
  windows focus <id>    Focus / select a window
  windows lock <id>     Lock a window as control target
  windows unlock        Unlock current target
  windows locked        Show locked window
  screen displays       List displays (includes desktop scale)
  screen scale          Show desktop DPI / scale factor
  screen capture        Capture display / window / rect (--display|--window|--rect [--cursor])
  mouse position        Print cursor position
  mouse move            Move cursor (--x --y [--smooth])
  mouse click           Click (--button --double [--x --y])
  mouse click-image     Click a screenshot pixel (--x --y plus capture frame flags)
  mouse move-image      Move to a screenshot pixel (--x --y plus capture frame flags)
  mouse drag            Drag (--from-x --from-y --to-x --to-y [--button])
  mouse drag-image      Drag between screenshot pixels (frame flags required)
  mouse scroll          Scroll (--dx --dy)
  keyboard tap <key>    Tap a key ([--mod ctrl,shift])
  keyboard shortcut     Fire a chord (e.g. ctrl+shift+s)
  keyboard type <text>  Type text
  app open              Launch an app/file/URI (--name|--path|--uri)
  exec                  Run a host command (--shell | [--] cmd args...) [--detach]
  uia windows           List Win32 windows for UI Automation (--class --process --title --visible)
  uia dump              Dump one window's UI Automation tree (--hwnd --view raw|control)
  uia find              Find elements (--name --control --path --runtime-id --x --y)
  uia invoke            Invoke an element (same selectors as find)
  uia set               Set a value (--value, same selectors as find)
  uia at                Element at a screen point (--x --y). A transparent overlay can be hit; prefer path or runtime-id for unnamed buttons
  version               Print version
  help                  Show this help

Global flags:
  --json                Emit machine-readable JSON for query commands

Examples:
  desktop-agent setup
  desktop-agent inspect --out ./inspect-out
  desktop-agent windows list --json
  desktop-agent windows list --contains chrome
  desktop-agent windows focus win:1
  desktop-agent screen capture --display 0 -o desktop.png
  desktop-agent screen capture --window win:1 -o window.png
  desktop-agent mouse move --x 100 --y 200
  desktop-agent mouse move --x 100 --y 200 --smooth
  desktop-agent mouse click-image --x 1440 --y 900 --image-width 2880 --image-height 1800 --origin-x 0 --origin-y 0 --screen-width 1440 --screen-height 900
  desktop-agent mouse drag --from-x 100 --from-y 100 --to-x 400 --to-y 300
  desktop-agent keyboard type "hello"
  desktop-agent keyboard shortcut ctrl+shift+s
  desktop-agent app open --name notepad
  desktop-agent app open --uri https://example.com
  desktop-agent exec --shell "echo hello"
  desktop-agent exec --detach -- shutdown /s /t 0
  desktop-agent uia windows --process thunder --title 迅雷 --visible true --json
  desktop-agent uia invoke --process thunder --title 迅雷 --visible true --name 新建任务 --control Button
  desktop-agent uia at --x 100 --y 200
`)+"\n")
}

func stripGlobalFlags(args []string, opts *Options) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--json":
			opts.JSON = true
		case "--quiet":
			opts.CaptureQuiet = true
		default:
			out = append(out, args[i])
		}
	}
	return out
}

func (a *App) withDriver(fn func(context.Context, driver.Driver) error) int {
	drv := a.opts.NewDriver()
	defer func() { _ = drv.Close() }()
	ctx := context.Background()
	if err := fn(ctx, drv); err != nil {
		return a.fail(err)
	}
	return ExitOK
}

func (a *App) fail(err error) int {
	if err == nil {
		return ExitOK
	}
	fmt.Fprintf(a.opts.Stderr, "error: %v\n", err)
	switch {
	case errors.Is(err, driver.ErrUnsupported):
		// Correct the mistaken idea that stub/nocgo builds expose the full pipeline.
		fmt.Fprintln(a.opts.Stderr, "")
		fmt.Fprintln(a.opts.Stderr, "Full desktop pipeline is not available in this binary.")
		fmt.Fprintln(a.opts.Stderr, "Common mistake: using a CGO_ENABLED=0 / *-nocgo stub build.")
		fmt.Fprintln(a.opts.Stderr, "Fix:")
		fmt.Fprintln(a.opts.Stderr, "  1) Use a native release asset for your OS (name WITHOUT -nocgo), or")
		fmt.Fprintln(a.opts.Stderr, "  2) Rebuild: CGO_ENABLED=1 go build -o bin/desktop-agent ./cmd/agent")
		fmt.Fprintln(a.opts.Stderr, "Then verify with: desktop-agent inspect")
		return ExitUnavailable
	case errors.Is(err, errUsage):
		return ExitUsage
	default:
		return ExitFailed
	}
}

var errUsage = errors.New("usage")
