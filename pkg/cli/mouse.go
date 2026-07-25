package cli

import (
	"context"
	"flag"
	"fmt"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
)

func (a *App) cmdMouse(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(a.opts.Stderr, "usage: agent mouse <position|move|click|scroll> ...")
		return ExitUsage
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "position", "pos":
		return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
			x, y, err := drv.CursorPosition(ctx)
			if err != nil {
				return err
			}
			if a.opts.JSON {
				return writeJSON(a.opts.Stdout, map[string]int{"x": x, "y": y})
			}
			fmt.Fprintf(a.opts.Stdout, "%d %d\n", x, y)
			return nil
		})
	case "move":
		fs := flag.NewFlagSet("mouse move", flag.ContinueOnError)
		fs.SetOutput(a.opts.Stderr)
		x := fs.Int("x", 0, "x coordinate")
		y := fs.Int("y", 0, "y coordinate")
		if err := fs.Parse(rest); err != nil {
			return ExitUsage
		}
		return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
			if err := drv.MouseMove(ctx, *x, *y); err != nil {
				return err
			}
			fmt.Fprintf(a.opts.Stdout, "moved to %d,%d\n", *x, *y)
			return nil
		})
	case "click":
		fs := flag.NewFlagSet("mouse click", flag.ContinueOnError)
		fs.SetOutput(a.opts.Stderr)
		button := fs.String("button", "left", "left|right|center")
		double := fs.Bool("double", false, "double click")
		x := fs.Int("x", 0, "optional x before click")
		y := fs.Int("y", 0, "optional y before click")
		hasXY := fs.Bool("xy", false, "move to --x/--y before click")
		if err := fs.Parse(rest); err != nil {
			return ExitUsage
		}
		return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
			if *hasXY {
				if err := drv.MouseMove(ctx, *x, *y); err != nil {
					return err
				}
			}
			if err := drv.MouseClick(ctx, driver.MouseButton(*button), *double); err != nil {
				return err
			}
			fmt.Fprintf(a.opts.Stdout, "clicked %s double=%v\n", *button, *double)
			return nil
		})
	case "scroll":
		fs := flag.NewFlagSet("mouse scroll", flag.ContinueOnError)
		fs.SetOutput(a.opts.Stderr)
		dx := fs.Int("dx", 0, "horizontal scroll")
		dy := fs.Int("dy", 0, "vertical scroll")
		if err := fs.Parse(rest); err != nil {
			return ExitUsage
		}
		return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
			if err := drv.MouseScroll(ctx, *dx, *dy); err != nil {
				return err
			}
			fmt.Fprintf(a.opts.Stdout, "scrolled dx=%d dy=%d\n", *dx, *dy)
			return nil
		})
	default:
		fmt.Fprintf(a.opts.Stderr, "unknown mouse subcommand %q\n", sub)
		return ExitUsage
	}
}
