package pointer

import (
	"context"
	"fmt"
	"strings"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
)

// ScreenRect returns the mouse-space rectangle covered by a capture request.
// An empty mode means the whole display at displayIndex.
func ScreenRect(ctx context.Context, drv driver.Driver, mode string, displayIndex int, rect *driver.Rect, windowID driver.WindowID) (driver.Rect, error) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "display":
		list, err := drv.ListDisplays(ctx)
		if err != nil {
			return driver.Rect{}, err
		}
		if displayIndex < 0 || displayIndex >= len(list) {
			return driver.Rect{}, fmt.Errorf("%w: display index", driver.ErrInvalidArgument)
		}
		b := list[displayIndex].Bounds
		if b.Width <= 0 || b.Height <= 0 {
			return driver.Rect{}, fmt.Errorf("%w: display bounds", driver.ErrInvalidArgument)
		}
		return b, nil
	case "rect":
		if rect == nil || rect.Width <= 0 || rect.Height <= 0 {
			return driver.Rect{}, fmt.Errorf("%w: rect is required", driver.ErrInvalidArgument)
		}
		return *rect, nil
	case "window":
		if windowID == "" {
			return driver.Rect{}, fmt.Errorf("%w: window_id is required", driver.ErrInvalidArgument)
		}
		w, err := drv.GetWindow(ctx, windowID)
		if err != nil {
			return driver.Rect{}, err
		}
		if w.Bounds.Width <= 0 || w.Bounds.Height <= 0 {
			return driver.Rect{}, fmt.Errorf("%w: window bounds", driver.ErrInvalidArgument)
		}
		return w.Bounds, nil
	default:
		return driver.Rect{}, fmt.Errorf("%w: mode must be display|rect|window", driver.ErrInvalidArgument)
	}
}
