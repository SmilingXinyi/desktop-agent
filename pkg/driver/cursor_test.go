package driver

import (
	"image"
	"image/color"
	"testing"
)

func TestOverlayCursorPlacesHotspot(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 40, 40))
	fill := color.RGBA{R: 10, G: 20, B: 30, A: 255}
	for y := 0; y < 40; y++ {
		for x := 0; x < 40; x++ {
			dst.SetRGBA(x, y, fill)
		}
	}
	sprite := CursorSprite{
		Image: solidSprite(4, 4, color.RGBA{R: 255, A: 255}),
		HotX:  1,
		HotY:  1,
		Scale: 1,
	}
	screen := Rect{X: 0, Y: 0, Width: 40, Height: 40}
	out := OverlayCursor(dst, screen, 10, 12, sprite)

	// Hotspot lands on the cursor pixel, so the sprite origin is (9,11).
	got := out.RGBAAt(9, 11)
	if got.R != 255 || got.G != 0 {
		t.Fatalf("hotspot pixel=%v", got)
	}
	if out.RGBAAt(8, 11) != fill {
		t.Fatalf("pixel left of sprite changed: %v", out.RGBAAt(8, 11))
	}
	if dst.RGBAAt(9, 11) != fill {
		t.Fatal("OverlayCursor mutated the source image")
	}
}

func TestOverlayCursorMapsRetinaScale(t *testing.T) {
	// Mouse space 20x10, bitmap 40x20 (2x). Cursor at mouse (5,4) maps to image (10,8).
	dst := image.NewRGBA(image.Rect(0, 0, 40, 20))
	sprite := CursorSprite{
		Image: solidSprite(2, 2, color.RGBA{G: 255, A: 255}),
		HotX:  0,
		HotY:  0,
		Scale: 1,
	}
	screen := Rect{X: 0, Y: 0, Width: 20, Height: 10}
	out := OverlayCursor(dst, screen, 5, 4, sprite)
	tipX := mouseToImage(5, 0, 20, 40)
	tipY := mouseToImage(4, 0, 10, 20)
	if out.RGBAAt(tipX, tipY).G != 255 {
		t.Fatalf("expected cursor at image (%d,%d), got %v", tipX, tipY, out.RGBAAt(tipX, tipY))
	}
	// Sprite is scaled 2x, so it covers 4x4 image pixels from the tip.
	if out.RGBAAt(tipX+3, tipY+3).G != 255 {
		t.Fatalf("expected scaled sprite at (%d,%d), got %v", tipX+3, tipY+3, out.RGBAAt(tipX+3, tipY+3))
	}
}

func TestOverlayCursorHonorsWindowOrigin(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 30, 20))
	sprite := CursorSprite{
		Image: solidSprite(1, 1, color.RGBA{B: 255, A: 255}),
		Scale: 1,
	}
	screen := Rect{X: 100, Y: 50, Width: 30, Height: 20}
	out := OverlayCursor(dst, screen, 104, 53, sprite)
	if out.RGBAAt(4, 3).B != 255 {
		t.Fatalf("expected cursor at (4,3), got %v", out.RGBAAt(4, 3))
	}
}

func TestOverlayCursorSkipsHidden(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	dst.SetRGBA(0, 0, color.RGBA{R: 1, A: 255})
	out := OverlayCursor(dst, Rect{Width: 8, Height: 8}, 0, 0, CursorSprite{
		Image:  solidSprite(2, 2, color.RGBA{R: 255, A: 255}),
		Hidden: true,
	})
	if out.RGBAAt(0, 0).R != 1 {
		t.Fatalf("hidden cursor was drawn: %v", out.RGBAAt(0, 0))
	}
}

func solidSprite(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}
