package cli

import (
	"context"
	"fmt"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
)

func (a *App) cmdWindows(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(a.opts.Stderr, "usage: agent windows <list|get|focus|lock|unlock|locked> ...")
		return ExitUsage
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "list", "ls":
		return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
			list, err := drv.ListWindows(ctx)
			if err != nil {
				return err
			}
			if a.opts.JSON {
				return writeJSON(a.opts.Stdout, map[string]any{"windows": list})
			}
			writeWindowsTable(a.opts.Stdout, list)
			return nil
		})
	case "get", "info":
		if len(rest) < 1 {
			fmt.Fprintln(a.opts.Stderr, "usage: agent windows get <id>")
			return ExitUsage
		}
		id := driver.WindowID(rest[0])
		return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
			win, err := drv.GetWindow(ctx, id)
			if err != nil {
				return err
			}
			if a.opts.JSON {
				return writeJSON(a.opts.Stdout, win)
			}
			fmt.Fprintf(a.opts.Stdout, "id:\t%s\n", win.ID)
			fmt.Fprintf(a.opts.Stdout, "title:\t%s\n", win.Title)
			fmt.Fprintf(a.opts.Stdout, "owner:\t%s\n", win.Owner)
			fmt.Fprintf(a.opts.Stdout, "pid:\t%d\n", win.PID)
			fmt.Fprintf(a.opts.Stdout, "bounds:\t%+v\n", win.Bounds)
			fmt.Fprintf(a.opts.Stdout, "focused:\t%v\n", win.Focused)
			fmt.Fprintf(a.opts.Stdout, "visible:\t%v\n", win.Visible)
			fmt.Fprintf(a.opts.Stdout, "on_screen:\t%v\n", win.OnScreen)
			return nil
		})
	case "focus", "select":
		if len(rest) < 1 {
			fmt.Fprintln(a.opts.Stderr, "usage: agent windows focus <id>")
			return ExitUsage
		}
		id := driver.WindowID(rest[0])
		return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
			if err := drv.FocusWindow(ctx, id); err != nil {
				return err
			}
			fmt.Fprintf(a.opts.Stdout, "focused %s\n", id)
			return nil
		})
	case "lock":
		if len(rest) < 1 {
			fmt.Fprintln(a.opts.Stderr, "usage: agent windows lock <id>")
			return ExitUsage
		}
		id := driver.WindowID(rest[0])
		return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
			if err := drv.LockWindow(ctx, id); err != nil {
				return err
			}
			fmt.Fprintf(a.opts.Stdout, "locked %s\n", id)
			return nil
		})
	case "unlock":
		return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
			if err := drv.UnlockWindow(ctx); err != nil {
				return err
			}
			fmt.Fprintln(a.opts.Stdout, "unlocked")
			return nil
		})
	case "locked":
		return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
			win, err := drv.LockedWindow(ctx)
			if err != nil {
				return err
			}
			if a.opts.JSON {
				return writeJSON(a.opts.Stdout, win)
			}
			fmt.Fprintf(a.opts.Stdout, "%s\t%s\n", win.ID, win.Title)
			return nil
		})
	default:
		fmt.Fprintf(a.opts.Stderr, "unknown windows subcommand %q\n", sub)
		return ExitUsage
	}
}
