package cli

import (
	"context"
	"flag"
	"fmt"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
)

func (a *App) cmdApp(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent app <open> ...")
		return ExitUsage
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "open", "launch":
		return a.cmdAppOpen(rest)
	default:
		fmt.Fprintf(a.opts.Stderr, "unknown app subcommand %q\n", sub)
		return ExitUsage
	}
}

func (a *App) cmdAppOpen(args []string) int {
	fs := flag.NewFlagSet("app open", flag.ContinueOnError)
	fs.SetOutput(a.opts.Stderr)
	name := fs.String("name", "", "application name (e.g. notepad, TextEdit)")
	path := fs.String("path", "", "executable / .app / file path")
	uri := fs.String("uri", "", "URL or URI to open")
	if err := fs.Parse(args); err != nil {
		return ExitUsage
	}
	opts := driver.OpenAppOptions{
		Name: *name,
		Path: *path,
		URI:  *uri,
		Args: fs.Args(),
	}
	// Positional fallback: agent app open notepad
	if opts.Name == "" && opts.Path == "" && opts.URI == "" && len(opts.Args) > 0 {
		opts.Name = opts.Args[0]
		opts.Args = opts.Args[1:]
	}
	if err := opts.Validate(); err != nil {
		fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent app open (--name NAME|--path PATH|--uri URI) [args...]")
		return ExitUsage
	}
	return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
		if err := drv.OpenApp(ctx, opts); err != nil {
			return err
		}
		if a.opts.JSON {
			return writeJSON(a.opts.Stdout, map[string]any{"ok": true, "target": opts.Target()})
		}
		fmt.Fprintf(a.opts.Stdout, "opened %s\n", opts.Target())
		return nil
	})
}
