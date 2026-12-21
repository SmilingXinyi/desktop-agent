package cli

import (
	"context"
	"flag"
	"fmt"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
)

func (a *App) cmdWindows(args []string) int {
	// `desktop-agent windows` with no subcommand defaults to list.
	if len(args) == 0 {
		args = []string{"list"}
	}
	sub, rest := args[0], args[1:]
	// Treat unknown first tokens that look like flags as list filters.
	if len(sub) > 0 && sub[0] == '-' {
		rest = args
		sub = "list"
	}
	switch sub {
	case "list", "ls":
		return a.cmdWindowsList(rest)
	case "get", "info":
		if len(rest) < 1 {
			fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent windows get <id>")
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
			fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent windows focus <id>")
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
			fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent windows lock <id>")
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

func (a *App) cmdWindowsList(args []string) int {
	fs := flag.NewFlagSet("windows list", flag.ContinueOnError)
	fs.SetOutput(a.opts.Stderr)
	contains := fs.String("contains", "", "case-insensitive substring match on title or owner")
	title := fs.String("title", "", "exact title match")
	owner := fs.String("owner", "", "exact owner/app match")
	pid := fs.Int("pid", 0, "filter by process id")
	if err := fs.Parse(args); err != nil {
		return ExitUsage
	}
	filter := driver.WindowFilter{
		Contains:   *contains,
		TitleExact: *title,
		OwnerExact: *owner,
		PID:        *pid,
	}
	return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
		list, err := drv.ListWindows(ctx)
		if err != nil {
			return err
		}
		list = driver.FilterWindows(list, filter)
		if a.opts.JSON {
			return writeJSON(a.opts.Stdout, map[string]any{
				"count":   len(list),
				"windows": list,
			})
		}
		if len(list) == 0 {
			fmt.Fprintln(a.opts.Stdout, "(no windows)")
			return nil
		}
		writeWindowsTable(a.opts.Stdout, list)
		return nil
	})
}
