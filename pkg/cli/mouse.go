package cli

import (
	"context"
	"flag"
	"fmt"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/pointer"
)

func (a *App) cmdMouse(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent mouse <position|move|click|click-image|move-image|drag|drag-image|scroll> ...")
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
		smooth := fs.Bool("smooth", false, "slide linearly to the target instead of teleporting")
		if err := fs.Parse(rest); err != nil {
			return ExitUsage
		}
		return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
			if err := drv.MouseMove(ctx, *x, *y, *smooth); err != nil {
				return err
			}
			fmt.Fprintf(a.opts.Stdout, "moved to %d,%d smooth=%v\n", *x, *y, *smooth)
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
				if err := drv.MouseMove(ctx, *x, *y, false); err != nil {
					return err
				}
			}
			if err := drv.MouseClick(ctx, driver.MouseButton(*button), *double); err != nil {
				return err
			}
			fmt.Fprintf(a.opts.Stdout, "clicked %s double=%v\n", *button, *double)
			return nil
		})
	case "click-image":
		return a.cmdMouseClickImage(rest)
	case "move-image":
		return a.cmdMouseMoveImage(rest)
	case "drag-image":
		return a.cmdMouseDragImage(rest)
	case "drag":
		fs := flag.NewFlagSet("mouse drag", flag.ContinueOnError)
		fs.SetOutput(a.opts.Stderr)
		fromX := fs.Int("from-x", 0, "start x")
		fromY := fs.Int("from-y", 0, "start y")
		toX := fs.Int("to-x", 0, "end x")
		toY := fs.Int("to-y", 0, "end y")
		button := fs.String("button", "left", "left|right|center")
		if err := fs.Parse(rest); err != nil {
			return ExitUsage
		}
		// Require explicit end coordinates via flags present in args.
		if !hasFlag(rest, "to-x") || !hasFlag(rest, "to-y") {
			fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent mouse drag --from-x N --from-y N --to-x N --to-y N [--button left]")
			return ExitUsage
		}
		return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
			if err := drv.MouseDrag(ctx, *fromX, *fromY, *toX, *toY, driver.MouseButton(*button)); err != nil {
				return err
			}
			fmt.Fprintf(a.opts.Stdout, "dragged %s from %d,%d to %d,%d\n", *button, *fromX, *fromY, *toX, *toY)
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

func (a *App) cmdMouseClickImage(args []string) int {
	fs := flag.NewFlagSet("mouse click-image", flag.ContinueOnError)
	fs.SetOutput(a.opts.Stderr)
	x := fs.Int("x", 0, "screenshot x in pixels")
	y := fs.Int("y", 0, "screenshot y in pixels")
	button := fs.String("button", "left", "left|right|center")
	double := fs.Bool("double", false, "double click")
	ff := addFrameFlags(fs)
	viewW := fs.Int("view-width", 0, "optional resized image width the coordinates refer to")
	viewH := fs.Int("view-height", 0, "optional resized image height the coordinates refer to")
	if err := fs.Parse(args); err != nil {
		return ExitUsage
	}
	frame, ok := a.frameFromFlags(ff, args)
	if !ok {
		return ExitUsage
	}
	return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
		mapped, err := frame.WithView(*viewW, *viewH)
		if err != nil {
			return err
		}
		sx, sy, err := pointer.Click(ctx, drv, mapped, *x, *y, driver.MouseButton(*button), *double)
		if err != nil {
			return err
		}
		if a.opts.JSON {
			return writeJSON(a.opts.Stdout, pointer.PointResult{OK: true, ScreenX: sx, ScreenY: sy, Frame: mapped})
		}
		fmt.Fprintf(a.opts.Stdout, "clicked %s at screen %d,%d (image %d,%d)\n", *button, sx, sy, *x, *y)
		return nil
	})
}

func (a *App) cmdMouseMoveImage(args []string) int {
	fs := flag.NewFlagSet("mouse move-image", flag.ContinueOnError)
	fs.SetOutput(a.opts.Stderr)
	x := fs.Int("x", 0, "screenshot x in pixels")
	y := fs.Int("y", 0, "screenshot y in pixels")
	smooth := fs.Bool("smooth", false, "slide linearly to the mapped point")
	ff := addFrameFlags(fs)
	viewW := fs.Int("view-width", 0, "optional resized image width the coordinates refer to")
	viewH := fs.Int("view-height", 0, "optional resized image height the coordinates refer to")
	if err := fs.Parse(args); err != nil {
		return ExitUsage
	}
	frame, ok := a.frameFromFlags(ff, args)
	if !ok {
		return ExitUsage
	}
	return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
		mapped, err := frame.WithView(*viewW, *viewH)
		if err != nil {
			return err
		}
		sx, sy, err := pointer.Move(ctx, drv, mapped, *x, *y, *smooth)
		if err != nil {
			return err
		}
		if a.opts.JSON {
			return writeJSON(a.opts.Stdout, pointer.PointResult{OK: true, ScreenX: sx, ScreenY: sy, Frame: mapped})
		}
		fmt.Fprintf(a.opts.Stdout, "moved to screen %d,%d (image %d,%d) smooth=%v\n", sx, sy, *x, *y, *smooth)
		return nil
	})
}

func (a *App) cmdMouseDragImage(args []string) int {
	fs := flag.NewFlagSet("mouse drag-image", flag.ContinueOnError)
	fs.SetOutput(a.opts.Stderr)
	fromX := fs.Int("from-x", 0, "start screenshot x")
	fromY := fs.Int("from-y", 0, "start screenshot y")
	toX := fs.Int("to-x", 0, "end screenshot x")
	toY := fs.Int("to-y", 0, "end screenshot y")
	button := fs.String("button", "left", "left|right|center")
	ff := addFrameFlags(fs)
	viewW := fs.Int("view-width", 0, "optional resized image width the coordinates refer to")
	viewH := fs.Int("view-height", 0, "optional resized image height the coordinates refer to")
	if err := fs.Parse(args); err != nil {
		return ExitUsage
	}
	if !hasFlag(args, "from-x") || !hasFlag(args, "from-y") || !hasFlag(args, "to-x") || !hasFlag(args, "to-y") {
		fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent mouse drag-image --from-x N --from-y N --to-x N --to-y N --image-width N --image-height N --origin-x N --origin-y N --screen-width N --screen-height N")
		return ExitUsage
	}
	frame, ok := a.frameFromFlags(ff, args)
	if !ok {
		return ExitUsage
	}
	return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
		mapped, err := frame.WithView(*viewW, *viewH)
		if err != nil {
			return err
		}
		x1, y1, x2, y2, err := pointer.Drag(ctx, drv, mapped, *fromX, *fromY, *toX, *toY, driver.MouseButton(*button))
		if err != nil {
			return err
		}
		if a.opts.JSON {
			return writeJSON(a.opts.Stdout, pointer.DragResult{
				OK:          true,
				FromScreenX: x1, FromScreenY: y1,
				ToScreenX: x2, ToScreenY: y2,
				Frame: mapped,
			})
		}
		fmt.Fprintf(a.opts.Stdout, "dragged %s from screen %d,%d to %d,%d\n", *button, x1, y1, x2, y2)
		return nil
	})
}

type frameFlagSet struct {
	imageW, imageH, originX, originY, screenW, screenH *int
}

func addFrameFlags(fs *flag.FlagSet) frameFlagSet {
	return frameFlagSet{
		imageW:  fs.Int("image-width", 0, "captured image width in pixels"),
		imageH:  fs.Int("image-height", 0, "captured image height in pixels"),
		originX: fs.Int("origin-x", 0, "mouse-space X of the screenshot top-left"),
		originY: fs.Int("origin-y", 0, "mouse-space Y of the screenshot top-left"),
		screenW: fs.Int("screen-width", 0, "mouse-space width covered by the screenshot"),
		screenH: fs.Int("screen-height", 0, "mouse-space height covered by the screenshot"),
	}
}

func (a *App) frameFromFlags(ff frameFlagSet, args []string) (pointer.Frame, bool) {
	required := []string{"image-width", "image-height", "origin-x", "origin-y", "screen-width", "screen-height"}
	for _, name := range required {
		if !hasFlag(args, name) {
			fmt.Fprintf(a.opts.Stderr, "missing --%s\n", name)
			return pointer.Frame{}, false
		}
	}
	frame := pointer.Frame{
		ImageWidth:   *ff.imageW,
		ImageHeight:  *ff.imageH,
		OriginX:      *ff.originX,
		OriginY:      *ff.originY,
		ScreenWidth:  *ff.screenW,
		ScreenHeight: *ff.screenH,
	}
	if err := frame.Validate(); err != nil {
		fmt.Fprintln(a.opts.Stderr, err.Error())
		return pointer.Frame{}, false
	}
	return frame, true
}

func hasFlag(args []string, name string) bool {
	long := "--" + name
	for _, a := range args {
		if a == long || len(a) > len(long)+1 && a[:len(long)+1] == long+"=" {
			return true
		}
	}
	return false
}
