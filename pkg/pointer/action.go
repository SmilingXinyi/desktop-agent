package pointer

import (
	"context"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
)

// ClickInput is a click expressed in screenshot pixels.
type ClickInput struct {
	X, Y       int
	Button     driver.MouseButton
	Double     bool
	ViewWidth  int
	ViewHeight int
	// Frame overrides the server's latest capture when non-nil.
	Frame *Frame
}

// MoveInput is a move expressed in screenshot pixels.
type MoveInput struct {
	X, Y       int
	Smooth     bool
	ViewWidth  int
	ViewHeight int
	Frame      *Frame
}

// DragInput is a drag expressed in screenshot pixels.
type DragInput struct {
	FromX, FromY int
	ToX, ToY     int
	Button       driver.MouseButton
	ViewWidth    int
	ViewHeight   int
	Frame        *Frame
}

// PointResult is where an image point landed in mouse coordinates.
type PointResult struct {
	OK      bool  `json:"ok"`
	ScreenX int   `json:"screen_x"`
	ScreenY int   `json:"screen_y"`
	Frame   Frame `json:"frame"`
}

// DragResult is where an image drag landed in mouse coordinates.
type DragResult struct {
	OK          bool  `json:"ok"`
	FromScreenX int   `json:"from_screen_x"`
	FromScreenY int   `json:"from_screen_y"`
	ToScreenX   int   `json:"to_screen_x"`
	ToScreenY   int   `json:"to_screen_y"`
	Frame       Frame `json:"frame"`
}

// ImagePointer forwards screenshot-pixel pointer actions to a backend that
// owns the capture frame (the remote agent). Local drivers do not implement
// this; callers map with their own Session instead.
type ImagePointer interface {
	ClickImage(ctx context.Context, in ClickInput) (PointResult, error)
	MoveImage(ctx context.Context, in MoveInput) (PointResult, error)
	DragImage(ctx context.Context, in DragInput) (DragResult, error)
}

// Click maps an image point and clicks there.
func Click(ctx context.Context, drv driver.Driver, frame Frame, x, y int, button driver.MouseButton, double bool) (int, int, error) {
	sx, sy, err := frame.ToScreen(x, y)
	if err != nil {
		return 0, 0, err
	}
	if button == "" {
		button = driver.MouseLeft
	}
	if err := drv.MouseMove(ctx, sx, sy, false); err != nil {
		return 0, 0, err
	}
	if err := drv.MouseClick(ctx, button, double); err != nil {
		return 0, 0, err
	}
	return sx, sy, nil
}

// Move maps an image point and moves the cursor there.
func Move(ctx context.Context, drv driver.Driver, frame Frame, x, y int, smooth bool) (int, int, error) {
	sx, sy, err := frame.ToScreen(x, y)
	if err != nil {
		return 0, 0, err
	}
	if err := drv.MouseMove(ctx, sx, sy, smooth); err != nil {
		return 0, 0, err
	}
	return sx, sy, nil
}

// Drag maps both image endpoints and drags between the mouse-space points.
func Drag(ctx context.Context, drv driver.Driver, frame Frame, fromX, fromY, toX, toY int, button driver.MouseButton) (int, int, int, int, error) {
	sx1, sy1, err := frame.ToScreen(fromX, fromY)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	sx2, sy2, err := frame.ToScreen(toX, toY)
	if err != nil {
		return 0, 0, 0, 0, err
	}
	if button == "" {
		button = driver.MouseLeft
	}
	if err := drv.MouseDrag(ctx, sx1, sy1, sx2, sy2, button); err != nil {
		return 0, 0, 0, 0, err
	}
	return sx1, sy1, sx2, sy2, nil
}
