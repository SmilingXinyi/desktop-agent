package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
)

func (a *App) cmdKeyboard(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent keyboard <tap|shortcut|type> ...")
		return ExitUsage
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "tap":
		key, mods, err := parseKeyTapArgs(rest)
		if err != nil {
			fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent keyboard tap <key> [--mod ctrl,shift]")
			return ExitUsage
		}
		return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
			if err := drv.KeyTap(ctx, key, mods...); err != nil {
				return err
			}
			fmt.Fprintf(a.opts.Stdout, "tapped %s mods=%v\n", key, mods)
			return nil
		})
	case "shortcut", "hotkey", "chord":
		if len(rest) < 1 {
			fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent keyboard shortcut <chord>   # e.g. ctrl+shift+s")
			return ExitUsage
		}
		chord := strings.Join(rest, " ")
		return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
			key, mods, err := driver.ParseShortcut(chord)
			if err != nil {
				return err
			}
			if err := drv.KeyTap(ctx, key, mods...); err != nil {
				return err
			}
			if a.opts.JSON {
				return writeJSON(a.opts.Stdout, map[string]any{
					"ok": true, "keys": chord, "key": key, "modifiers": mods,
				})
			}
			fmt.Fprintf(a.opts.Stdout, "shortcut %s → key=%s mods=%v\n", chord, key, mods)
			return nil
		})
	case "type", "typewrite":
		if len(rest) < 1 {
			fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent keyboard type <text>")
			return ExitUsage
		}
		text := strings.Join(rest, " ")
		return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
			if err := drv.TypeText(ctx, text); err != nil {
				return err
			}
			fmt.Fprintf(a.opts.Stdout, "typed %d chars\n", len(text))
			return nil
		})
	default:
		fmt.Fprintf(a.opts.Stderr, "unknown keyboard subcommand %q\n", sub)
		return ExitUsage
	}
}

func parseKeyTapArgs(args []string) (string, []string, error) {
	var (
		key  string
		mods []string
	)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--mod" || arg == "-mod":
			if i+1 >= len(args) {
				return "", nil, errUsage
			}
			i++
			for _, m := range strings.Split(args[i], ",") {
				m = strings.TrimSpace(m)
				if m != "" {
					mods = append(mods, m)
				}
			}
		case strings.HasPrefix(arg, "--mod="):
			for _, m := range strings.Split(strings.TrimPrefix(arg, "--mod="), ",") {
				m = strings.TrimSpace(m)
				if m != "" {
					mods = append(mods, m)
				}
			}
		case strings.HasPrefix(arg, "-"):
			return "", nil, errUsage
		default:
			if key != "" {
				return "", nil, errUsage
			}
			key = arg
		}
	}
	if key == "" {
		return "", nil, errUsage
	}
	return key, mods, nil
}
