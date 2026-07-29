//go:build cgo

package driver

import (
	"context"
	"fmt"
	"image"

	"github.com/go-vgo/robotgo"
	"github.com/kbinani/screenshot"
)

// robotgoOps implements mouse/keyboard/screen helpers shared by platform drivers.
type robotgoOps struct{}

func (robotgoOps) listDisplays(_ context.Context) ([]Display, error) {
	n := screenshot.NumActiveDisplays()
	if n <= 0 {
		return nil, fmt.Errorf("driver: no active displays")
	}
	out := make([]Display, 0, n)
	for i := 0; i < n; i++ {
		b := screenshot.GetDisplayBounds(i)
		out = append(out, Display{
			Index:   i,
			Bounds:  FromImageRect(b),
			Primary: i == 0,
		})
	}
	return out, nil
}

func (robotgoOps) captureDisplay(_ context.Context, displayIndex int) (image.Image, error) {
	n := screenshot.NumActiveDisplays()
	if displayIndex < 0 || displayIndex >= n {
		return nil, ErrInvalidArgument
	}
	return screenshot.CaptureDisplay(displayIndex)
}

func (robotgoOps) captureRect(_ context.Context, rect image.Rectangle) (image.Image, error) {
	if rect.Dx() <= 0 || rect.Dy() <= 0 {
		return nil, ErrInvalidArgument
	}
	return screenshot.CaptureRect(rect)
}

func (robotgoOps) mouseMove(ctx context.Context, x, y int, smooth bool) error {
	if !smooth {
		robotgo.Move(x, y)
		return nil
	}
	fromX, fromY := robotgo.Location()
	for _, p := range LinearMovePoints(fromX, fromY, x, y) {
		if err := ctx.Err(); err != nil {
			return err
		}
		robotgo.Move(p.X, p.Y)
		robotgo.MilliSleep(1)
	}
	robotgo.Move(x, y)
	return nil
}

func (robotgoOps) mouseClick(_ context.Context, button MouseButton, double bool) error {
	name, err := NormalizeMouseButton(button)
	if err != nil {
		return err
	}
	return robotgo.Click(name, double)
}

func (robotgoOps) mouseDown(_ context.Context, button MouseButton) error {
	name, err := NormalizeMouseButton(button)
	if err != nil {
		return err
	}
	return robotgo.Toggle(name, "down")
}

func (robotgoOps) mouseUp(_ context.Context, button MouseButton) error {
	name, err := NormalizeMouseButton(button)
	if err != nil {
		return err
	}
	return robotgo.Toggle(name, "up")
}

func (robotgoOps) mouseDrag(_ context.Context, fromX, fromY, toX, toY int, button MouseButton) error {
	name, err := NormalizeMouseButton(button)
	if err != nil {
		return err
	}
	robotgo.Move(fromX, fromY)
	if err := robotgo.Toggle(name, "down"); err != nil {
		return err
	}
	robotgo.MoveSmooth(toX, toY)
	return robotgo.Toggle(name, "up")
}

func (robotgoOps) mouseScroll(_ context.Context, dx, dy int) error {
	if dx != 0 {
		robotgo.Scroll(dx, 0)
	}
	if dy != 0 {
		robotgo.Scroll(0, dy)
	}
	return nil
}

func (robotgoOps) cursorPosition(_ context.Context) (int, int, error) {
	x, y := robotgo.Location()
	return x, y, nil
}

func (robotgoOps) keyTap(_ context.Context, key string, modifiers ...string) error {
	if key == "" {
		return ErrInvalidArgument
	}
	args := make([]any, 0, len(modifiers))
	for _, m := range modifiers {
		args = append(args, m)
	}
	return robotgo.KeyTap(key, args...)
}

func (robotgoOps) keyToggle(_ context.Context, key string, down bool) error {
	if key == "" {
		return ErrInvalidArgument
	}
	state := "up"
	if down {
		state = "down"
	}
	return robotgo.KeyToggle(key, state)
}

func (robotgoOps) typeText(_ context.Context, text string) error {
	robotgo.TypeStr(text)
	return nil
}

func (robotgoOps) focusPID(pid int) error {
	if pid <= 0 {
		return ErrInvalidArgument
	}
	return robotgo.ActivePid(pid)
}

func (robotgoOps) boundsByPID(pid int) (Rect, error) {
	x, y, w, h := robotgo.GetBounds(pid)
	if w <= 0 || h <= 0 {
		return Rect{}, ErrNotFound
	}
	return Rect{X: x, Y: y, Width: w, Height: h}, nil
}
