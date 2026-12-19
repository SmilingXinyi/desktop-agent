package driver

// Display describes a physical monitor.
type Display struct {
	Index   int  `json:"index"`
	Bounds  Rect `json:"bounds"`
	Primary bool `json:"primary"`
}

// CaptureRequest selects what to capture.
type CaptureRequest struct {
	// Mode is one of: display, rect, window.
	Mode string `json:"mode"`
	// DisplayIndex is used when Mode == "display".
	DisplayIndex int `json:"display_index,omitempty"`
	// Rect is used when Mode == "rect".
	Rect *Rect `json:"rect,omitempty"`
	// WindowID is used when Mode == "window".
	WindowID WindowID `json:"window_id,omitempty"`
	// Format is png or jpeg (handled by server layer).
	Format string `json:"format,omitempty"`
	// Quality is jpeg quality 1-100.
	Quality int `json:"quality,omitempty"`
	// IncludeCursor composites the current mouse cursor onto the screenshot.
	IncludeCursor bool `json:"include_cursor,omitempty"`
}
