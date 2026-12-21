package cli

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"strconv"
	"strings"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/utils/dpi"
)

func (a *App) cmdScreen(args []string) int {
	if len(args) == 0 {
		fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent screen <displays|scale|capture> ...")
		return ExitUsage
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "displays", "list":
		return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
			list, err := drv.ListDisplays(ctx)
			if err != nil {
				return err
			}
			scale := dpi.DefaultInfo()
			if a.opts.JSON {
				return writeJSON(a.opts.Stdout, map[string]any{"displays": list, "scale": scale})
			}
			writeDisplaysTable(a.opts.Stdout, list)
			fmt.Fprintf(a.opts.Stdout, "scale: factor=%.2f dpi=%.0f (%s coords)\n", scale.Factor, scale.DPI, scale.Coords)
			return nil
		})
	case "scale", "dpi":
		info := dpi.DefaultInfo()
		if a.opts.JSON {
			if err := writeJSON(a.opts.Stdout, map[string]any{
				"factor":    info.Factor,
				"dpi":       info.DPI,
				"coords":    info.Coords,
				"awareness": info.Awareness,
				"dpi_aware": info.Aware,
			}); err != nil {
				fmt.Fprintln(a.opts.Stderr, err)
				return ExitFailed
			}
			return ExitOK
		}
		fmt.Fprintf(a.opts.Stdout, "factor=%.2f dpi=%.0f coords=%s awareness=%s dpi_aware=%v\n",
			info.Factor, info.DPI, info.Coords, info.Awareness, info.Aware)
		return ExitOK
	case "capture", "shot":
		return a.cmdScreenCapture(rest)
	default:
		fmt.Fprintf(a.opts.Stderr, "unknown screen subcommand %q\n", sub)
		return ExitUsage
	}
}

func (a *App) cmdScreenCapture(args []string) int {
	fs := flag.NewFlagSet("screen capture", flag.ContinueOnError)
	fs.SetOutput(a.opts.Stderr)
	display := fs.Int("display", -1, "display index to capture")
	windowID := fs.String("window", "", "window id to capture")
	rectStr := fs.String("rect", "", "rect as x,y,w,h")
	outPath := fs.String("o", "", "output file path (png/jpg)")
	format := fs.String("format", "png", "png|jpeg")
	quality := fs.Int("quality", 85, "jpeg quality")
	includeCursor := fs.Bool("cursor", false, "draw the mouse cursor onto the screenshot")
	if err := fs.Parse(args); err != nil {
		return ExitUsage
	}

	modes := 0
	if *display >= 0 {
		modes++
	}
	if *windowID != "" {
		modes++
	}
	if *rectStr != "" {
		modes++
	}
	if modes == 0 {
		*display = 0 // default: primary desktop
	}
	if modes > 1 {
		fmt.Fprintln(a.opts.Stderr, "error: use only one of --display, --window, --rect")
		return ExitUsage
	}
	if *outPath == "" {
		fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent screen capture (--display N|--window ID|--rect x,y,w,h) -o file.png")
		return ExitUsage
	}

	return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
		var (
			img image.Image
			err error
		)
		opts := driver.CaptureOptions{IncludeCursor: *includeCursor}
		switch {
		case *windowID != "":
			img, err = drv.CaptureWindow(ctx, driver.WindowID(*windowID), opts)
		case *rectStr != "":
			r, perr := parseRect(*rectStr)
			if perr != nil {
				return perr
			}
			img, err = drv.CaptureRect(ctx, r.ToImageRect(), opts)
		default:
			img, err = drv.CaptureDisplay(ctx, *display, opts)
		}
		if err != nil {
			return err
		}
		if err := saveImage(*outPath, img, *format, *quality); err != nil {
			return err
		}
		if !a.opts.CaptureQuiet {
			b := img.Bounds()
			fmt.Fprintf(a.opts.Stdout, "saved %s (%dx%d)\n", *outPath, b.Dx(), b.Dy())
		}
		return nil
	})
}

func parseRect(s string) (driver.Rect, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 4 {
		return driver.Rect{}, fmt.Errorf("%w: rect must be x,y,w,h", driver.ErrInvalidArgument)
	}
	vals := make([]int, 4)
	for i, p := range parts {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return driver.Rect{}, fmt.Errorf("%w: invalid rect component %q", driver.ErrInvalidArgument, p)
		}
		vals[i] = n
	}
	return driver.Rect{X: vals[0], Y: vals[1], Width: vals[2], Height: vals[3]}, nil
}

func saveImage(path string, img image.Image, format string, quality int) error {
	var buf bytes.Buffer
	switch strings.ToLower(format) {
	case "jpg", "jpeg":
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
			return err
		}
	default:
		if err := png.Encode(&buf, img); err != nil {
			return err
		}
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
