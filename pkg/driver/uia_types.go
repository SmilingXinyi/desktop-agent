package driver

// UIA types are the JSON contract shared by HTTP, MCP, and the CLI.
// Rectangles and points are physical pixels. Names are the raw UI Automation
// Name property, including private-use icon glyphs.

// UIARect is a bounding rectangle in physical pixels.
type UIARect struct {
	Left   int32 `json:"left"`
	Top    int32 `json:"top"`
	Right  int32 `json:"right"`
	Bottom int32 `json:"bottom"`
	Width  int32 `json:"width"`
	Height int32 `json:"height"`
}

// UIAWindow is one Win32 top-level window from the UI Automation window list.
// This is separate from Window, which is the existing desktop window list.
type UIAWindow struct {
	HWND    uint64  `json:"hwnd"`
	Title   string  `json:"title"`
	Class   string  `json:"class"`
	PID     uint32  `json:"pid"`
	Process string  `json:"process"`
	Visible bool    `json:"visible"`
	Rect    UIARect `json:"rect"`
}

// UIAWindowQuery filters the Win32 window list. Empty strings match anything.
// Visible, when non-nil, keeps only windows with that visibility.
type UIAWindowQuery struct {
	Class   string `json:"class,omitempty"`
	Process string `json:"process,omitempty"`
	Title   string `json:"title,omitempty"`
	Visible *bool  `json:"visible,omitempty"`
}

// UIASelector identifies a window and an element inside it.
// Element targeting, when more than one is set, uses this order:
// point (x and y), runtime_id, path, then name / control type.
// Path indexes are sibling indexes from the window element in View
// (raw unless View is "control"). An empty path is the window element.
// A nil path means "no path". RuntimeID is the UI Automation runtime id.
type UIASelector struct {
	HWND      uint64  `json:"hwnd,omitempty"`
	Class     string  `json:"class,omitempty"`
	Process   string  `json:"process,omitempty"`
	Title     string  `json:"title,omitempty"`
	Visible   *bool   `json:"visible,omitempty"`
	View      string  `json:"view,omitempty"`
	Path      []int   `json:"path"`
	RuntimeID []int32 `json:"runtime_id,omitempty"`
	X         *int    `json:"x,omitempty"`
	Y         *int    `json:"y,omitempty"`
	Name      string  `json:"name,omitempty"`
	Exact     bool    `json:"exact,omitempty"`
	// Normalize strips private-use icon glyphs and trims whitespace before
	// comparing Name. Nil means true. Raw names are still returned.
	Normalize *bool  `json:"normalize,omitempty"`
	Control   string `json:"control,omitempty"`
}

// UIAElement is one matched element plus a selector the caller can send back
// to invoke or set value without searching by name again.
type UIAElement struct {
	Name         string      `json:"name"`
	ControlType  string      `json:"control_type"`
	AutomationID string      `json:"aid"`
	ClassName    string      `json:"class"`
	Rect         UIARect     `json:"rect"`
	Enabled      bool        `json:"enabled"`
	Patterns     []string    `json:"patterns"`
	RuntimeID    []int32     `json:"runtime_id,omitempty"`
	Path         []int       `json:"path"`
	Selector     UIASelector `json:"selector"`
}

// UIANode is one node of a structured UI Automation tree.
type UIANode struct {
	Depth        int       `json:"depth"`
	Name         string    `json:"name"`
	ControlType  string    `json:"control_type"`
	AutomationID string    `json:"aid,omitempty"`
	ClassName    string    `json:"class,omitempty"`
	Rect         UIARect   `json:"rect"`
	Enabled      bool      `json:"enabled"`
	Patterns     []string  `json:"patterns,omitempty"`
	RuntimeID    []int32   `json:"runtime_id,omitempty"`
	Path         []int     `json:"path"`
	Children     []UIANode `json:"children,omitempty"`
}

// UIADumpRequest selects a window and how far to walk its tree.
type UIADumpRequest struct {
	HWND    uint64 `json:"hwnd,omitempty"`
	Class   string `json:"class,omitempty"`
	Process string `json:"process,omitempty"`
	Title   string `json:"title,omitempty"`
	Visible *bool  `json:"visible,omitempty"`
	Depth   int    `json:"depth,omitempty"`
	Max     int    `json:"max,omitempty"`
	View    string `json:"view,omitempty"`
}

// UIADump is a structured tree. Names are raw.
type UIADump struct {
	Window    UIAWindow `json:"window"`
	View      string    `json:"view"`
	Count     int       `json:"count"`
	Truncated bool      `json:"truncated,omitempty"`
	Root      UIANode   `json:"root"`
}

// UIAFindResult is the element search result.
type UIAFindResult struct {
	Window    UIAWindow    `json:"window"`
	Count     int          `json:"count"`
	Truncated bool         `json:"truncated,omitempty"`
	Elements  []UIAElement `json:"elements"`
}

// UIASetValueRequest writes a ValuePattern value on the selected element.
// Value may be empty, which clears the control.
type UIASetValueRequest struct {
	UIASelector
	Value string `json:"value"`
}
