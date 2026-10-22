// Package pointer maps screenshot pixels onto mouse coordinates.
//
// Screenshot bitmaps are often physical pixels, while mouse and window bounds
// use another space (points on macOS, physical pixels on a DPI-aware Windows
// process). A Frame records one capture: the bitmap size and the mouse-space
// rectangle it covers. Callers then click image pixels directly.
package pointer

import (
	"fmt"
	"image"
	"math"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
)

// Header names returned by POST /api/v1/screen/capture.
const (
	HeaderImageWidth   = "X-Capture-Image-Width"
	HeaderImageHeight  = "X-Capture-Image-Height"
	HeaderOriginX      = "X-Capture-Origin-X"
	HeaderOriginY      = "X-Capture-Origin-Y"
	HeaderScreenWidth  = "X-Capture-Screen-Width"
	HeaderScreenHeight = "X-Capture-Screen-Height"
)

// Frame is the mapping from one screenshot's pixel space to mouse coordinates.
// Image size is the bitmap (or a resized view of it). Screen size and origin
// are the mouse-space rectangle that bitmap covers.
type Frame struct {
	ImageWidth   int `json:"image_width" jsonschema:"screenshot width in pixels"`
	ImageHeight  int `json:"image_height" jsonschema:"screenshot height in pixels"`
	OriginX      int `json:"origin_x" jsonschema:"mouse-space X of the screenshot top-left"`
	OriginY      int `json:"origin_y" jsonschema:"mouse-space Y of the screenshot top-left"`
	ScreenWidth  int `json:"screen_width" jsonschema:"mouse-space width covered by the screenshot"`
	ScreenHeight int `json:"screen_height" jsonschema:"mouse-space height covered by the screenshot"`
}

// Validate reports whether both the image and screen rectangles are usable.
func (f Frame) Validate() error {
	if f.ImageWidth <= 0 || f.ImageHeight <= 0 || f.ScreenWidth <= 0 || f.ScreenHeight <= 0 {
		return fmt.Errorf("%w: capture frame requires positive image and screen sizes", driver.ErrInvalidArgument)
	}
	return nil
}

// WithView returns a frame whose coordinate space is a resized view of the
// same screen rectangle. viewW and viewH of 0 keep the captured image size.
// A single non-zero dimension is rejected.
func (f Frame) WithView(viewW, viewH int) (Frame, error) {
	if err := f.Validate(); err != nil {
		return Frame{}, err
	}
	if viewW == 0 && viewH == 0 {
		return f, nil
	}
	if viewW <= 0 || viewH <= 0 {
		return Frame{}, fmt.Errorf("%w: view_width and view_height must both be set", driver.ErrInvalidArgument)
	}
	f.ImageWidth = viewW
	f.ImageHeight = viewH
	return f, nil
}

// ToScreen maps a point in image pixels (top-left is 0,0) to absolute mouse
// coordinates. The mapping is half-pixel aligned so a 1:1 frame is identity,
// then clamped to the captured screen rectangle.
func (f Frame) ToScreen(x, y int) (int, int, error) {
	if err := f.Validate(); err != nil {
		return 0, 0, err
	}
	sx, err := mapAxis(x, f.ImageWidth, f.ScreenWidth, f.OriginX)
	if err != nil {
		return 0, 0, err
	}
	sy, err := mapAxis(y, f.ImageHeight, f.ScreenHeight, f.OriginY)
	if err != nil {
		return 0, 0, err
	}
	return sx, sy, nil
}

// Summary is a single-line description for capture logs and MCP text.
func (f Frame) Summary() string {
	return fmt.Sprintf("image=%dx%d screen=%dx%d origin=%d,%d",
		f.ImageWidth, f.ImageHeight, f.ScreenWidth, f.ScreenHeight, f.OriginX, f.OriginY)
}

// FrameFromImage builds a frame from a captured bitmap and the mouse-space
// rectangle that was captured.
func FrameFromImage(img image.Image, screen driver.Rect) (Frame, error) {
	if img == nil {
		return Frame{}, fmt.Errorf("%w: nil image", driver.ErrInvalidArgument)
	}
	b := img.Bounds()
	f := Frame{
		ImageWidth:   b.Dx(),
		ImageHeight:  b.Dy(),
		OriginX:      screen.X,
		OriginY:      screen.Y,
		ScreenWidth:  screen.Width,
		ScreenHeight: screen.Height,
	}
	if err := f.Validate(); err != nil {
		return Frame{}, err
	}
	return f, nil
}

// mapAxis converts one image-pixel coordinate into mouse space.
// screen = origin + round((p+0.5) * screenSize / imageSize - 0.5)
func mapAxis(p, imageSize, screenSize, origin int) (int, error) {
	if imageSize <= 0 || screenSize <= 0 {
		return 0, fmt.Errorf("%w: frame size", driver.ErrInvalidArgument)
	}
	mapped := math.Round((float64(p)+0.5)*float64(screenSize)/float64(imageSize) - 0.5)
	n := origin + int(mapped)
	min := origin
	max := origin + screenSize - 1
	if n < min {
		return min, nil
	}
	if n > max {
		return max, nil
	}
	return n, nil
}
