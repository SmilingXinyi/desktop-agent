package driver

import "image"

// WindowID is a stable identifier for a top-level window.
// Format is platform-specific (e.g. "hwnd:12345" or "cg:67890").
type WindowID string

// Window describes a top-level application window.
type Window struct {
	ID       WindowID `json:"id"`
	Title    string   `json:"title"`
	Owner    string   `json:"owner,omitempty"`
	PID      int      `json:"pid"`
	Bounds   Rect     `json:"bounds"`
	Focused  bool     `json:"focused,omitempty"`
	Visible  bool     `json:"visible"`
	OnScreen bool     `json:"on_screen"`
}

// Rect is an axis-aligned rectangle in screen coordinates (physical pixels).
type Rect struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// ToImageRect converts Rect to image.Rectangle.
func (r Rect) ToImageRect() image.Rectangle {
	return image.Rect(r.X, r.Y, r.X+r.Width, r.Y+r.Height)
}

// FromImageRect converts image.Rectangle to Rect.
func FromImageRect(r image.Rectangle) Rect {
	return Rect{
		X:      r.Min.X,
		Y:      r.Min.Y,
		Width:  r.Dx(),
		Height: r.Dy(),
	}
}
