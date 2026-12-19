package driver

import (
	"context"
	"image"
	"image/color"
	"image/draw"
	"math"
)

// CaptureOptions controls optional screenshot behavior.
// The zero value keeps the historical capture: the mouse cursor is omitted.
type CaptureOptions struct {
	// IncludeCursor composites the current mouse cursor onto the screenshot.
	IncludeCursor bool
}

// CursorSprite is a cursor bitmap and its hotspot, in sprite pixels.
// Scale is sprite pixels per mouse-space unit. Zero means 1.
type CursorSprite struct {
	Image  image.Image
	HotX   int
	HotY   int
	Scale  float64
	Hidden bool
}

// FallbackCursorSprite is a simple arrow used when the platform cursor
// bitmap cannot be read. Hotspot is the tip at (0,0).
func FallbackCursorSprite() CursorSprite {
	const w, h = 12, 19
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	outline := [][2]int{
		{0, 0}, {0, 1}, {0, 2}, {0, 3}, {0, 4}, {0, 5}, {0, 6}, {0, 7}, {0, 8}, {0, 9}, {0, 10}, {0, 11}, {0, 12}, {0, 13}, {0, 14}, {0, 15}, {0, 16},
		{1, 1}, {1, 15},
		{2, 2}, {2, 14},
		{3, 3}, {3, 13},
		{4, 4}, {4, 12}, {4, 13},
		{5, 5}, {5, 11}, {5, 14},
		{6, 6}, {6, 10}, {6, 15},
		{7, 7}, {7, 9}, {7, 16},
		{8, 8}, {8, 17},
		{9, 18},
		{1, 16}, {2, 15}, {3, 14},
	}
	fill := [][2]int{
		{1, 2}, {1, 3}, {1, 4}, {1, 5}, {1, 6}, {1, 7}, {1, 8}, {1, 9}, {1, 10}, {1, 11}, {1, 12}, {1, 13}, {1, 14},
		{2, 3}, {2, 4}, {2, 5}, {2, 6}, {2, 7}, {2, 8}, {2, 9}, {2, 10}, {2, 11}, {2, 12}, {2, 13},
		{3, 4}, {3, 5}, {3, 6}, {3, 7}, {3, 8}, {3, 9}, {3, 10}, {3, 11}, {3, 12},
		{4, 5}, {4, 6}, {4, 7}, {4, 8}, {4, 9}, {4, 10}, {4, 11},
		{5, 6}, {5, 7}, {5, 8}, {5, 9}, {5, 10},
		{6, 7}, {6, 8}, {6, 9},
		{7, 8},
	}
	black := color.RGBA{A: 255}
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for _, p := range fill {
		img.SetRGBA(p[0], p[1], white)
	}
	for _, p := range outline {
		img.SetRGBA(p[0], p[1], black)
	}
	return CursorSprite{Image: img, HotX: 0, HotY: 0, Scale: 1}
}

// OverlayCursor draws sprite onto a copy of dst.
// screen is the mouse-space rectangle covered by dst. Cursor coordinates are
// mouse-space. The sprite is scaled so one mouse-space unit maps to the same
// number of screenshot pixels as the capture frame.
func OverlayCursor(dst image.Image, screen Rect, cursorX, cursorY int, sprite CursorSprite) *image.RGBA {
	out := cloneRGBA(dst)
	if sprite.Hidden || sprite.Image == nil || screen.Width <= 0 || screen.Height <= 0 {
		return out
	}
	sb := sprite.Image.Bounds()
	if sb.Dx() <= 0 || sb.Dy() <= 0 {
		return out
	}

	imgW := out.Bounds().Dx()
	imgH := out.Bounds().Dy()
	scaleX := float64(imgW) / float64(screen.Width)
	scaleY := float64(imgH) / float64(screen.Height)
	spriteScale := sprite.Scale
	if spriteScale <= 0 {
		spriteScale = 1
	}
	drawScaleX := scaleX / spriteScale
	drawScaleY := scaleY / spriteScale

	tipX := mouseToImage(cursorX, screen.X, screen.Width, imgW)
	tipY := mouseToImage(cursorY, screen.Y, screen.Height, imgH)
	originX := out.Bounds().Min.X + tipX - int(math.Round(float64(sprite.HotX)*drawScaleX))
	originY := out.Bounds().Min.Y + tipY - int(math.Round(float64(sprite.HotY)*drawScaleY))

	dw := int(math.Max(1, math.Round(float64(sb.Dx())*drawScaleX)))
	dh := int(math.Max(1, math.Round(float64(sb.Dy())*drawScaleY)))
	scaled := scaleNearest(sprite.Image, dw, dh)

	dest := image.Rect(originX, originY, originX+dw, originY+dh)
	draw.Draw(out, dest, scaled, image.Point{}, draw.Over)
	return out
}

func mouseToImage(cursor, origin, screenSize, imageSize int) int {
	if screenSize <= 0 || imageSize <= 0 {
		return 0
	}
	p := float64(cursor - origin)
	mapped := math.Round((p+0.5)*float64(imageSize)/float64(screenSize) - 0.5)
	return int(mapped)
}

func cloneRGBA(src image.Image) *image.RGBA {
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

func scaleNearest(src image.Image, dw, dh int) *image.RGBA {
	sb := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	if sb.Dx() <= 0 || sb.Dy() <= 0 || dw <= 0 || dh <= 0 {
		return dst
	}
	for y := 0; y < dh; y++ {
		sy := sb.Min.Y + y*sb.Dy()/dh
		for x := 0; x < dw; x++ {
			sx := sb.Min.X + x*sb.Dx()/dw
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return dst
}

type cursorPositioner interface {
	CursorPosition(ctx context.Context) (int, int, error)
}

// applyCursorOption composites the live cursor when opts.IncludeCursor is set.
// A hidden cursor leaves the screenshot unchanged. If the platform bitmap
// cannot be read, a fallback arrow is drawn at the cursor position.
func applyCursorOption(ctx context.Context, loc cursorPositioner, img image.Image, screen Rect, opts CaptureOptions) (image.Image, error) {
	if !opts.IncludeCursor || img == nil {
		return img, nil
	}
	x, y, err := loc.CursorPosition(ctx)
	if err != nil {
		return nil, err
	}
	sprite, err := currentCursorSprite()
	if err != nil || sprite.Image == nil {
		sprite = FallbackCursorSprite()
	}
	if sprite.Hidden {
		return img, nil
	}
	return OverlayCursor(img, screen, x, y, sprite), nil
}

// captureDisplayWithCursor captures a display and optionally draws the cursor.
func captureDisplayWithCursor(ctx context.Context, loc cursorPositioner, list func(context.Context) ([]Display, error), capture func(context.Context, int) (image.Image, error), displayIndex int, opts CaptureOptions) (image.Image, error) {
	img, err := capture(ctx, displayIndex)
	if err != nil || !opts.IncludeCursor {
		return img, err
	}
	displays, err := list(ctx)
	if err != nil {
		return nil, err
	}
	if displayIndex < 0 || displayIndex >= len(displays) {
		return nil, ErrInvalidArgument
	}
	return applyCursorOption(ctx, loc, img, displays[displayIndex].Bounds, opts)
}
