package mcp

import (
	"context"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type uiaWindowIn struct {
	Class   string `json:"class,omitempty" jsonschema:"case-insensitive substring of the Win32 class name"`
	Process string `json:"process,omitempty" jsonschema:"case-insensitive substring of the process image name, for example thunder"`
	Title   string `json:"title,omitempty" jsonschema:"case-insensitive substring of the window title"`
	Visible *bool  `json:"visible,omitempty" jsonschema:"when set, keep only windows with this visibility"`
}

type uiaSelectorIn struct {
	HWND      uint64  `json:"hwnd,omitempty" jsonschema:"Win32 window handle as a decimal integer. Pass this when several windows match"`
	Class     string  `json:"class,omitempty" jsonschema:"case-insensitive substring of the Win32 class name"`
	Process   string  `json:"process,omitempty" jsonschema:"case-insensitive substring of the process image name, for example thunder"`
	Title     string  `json:"title,omitempty" jsonschema:"case-insensitive substring of the window title"`
	Visible   *bool   `json:"visible,omitempty" jsonschema:"when set, keep only windows with this visibility"`
	View      string  `json:"view,omitempty" jsonschema:"tree used by path and runtime_id: raw (default) or control"`
	Path      []int   `json:"path,omitempty" jsonschema:"sibling-index path from the window element, for example [0,2,1]. An empty array is the window itself. Raw and control views number children differently"`
	RuntimeID []int32 `json:"runtime_id,omitempty" jsonschema:"UI Automation runtime id copied from a previous find, dump, or element_at result"`
	X         *int    `json:"x,omitempty" jsonschema:"screen x in physical pixels. Together with y, selects the element at that point"`
	Y         *int    `json:"y,omitempty" jsonschema:"screen y in physical pixels. Together with x, selects the element at that point"`
	Name      string  `json:"name,omitempty" jsonschema:"element name to match. Returned names are raw and may include private-use icon glyphs"`
	Exact     bool    `json:"exact,omitempty" jsonschema:"when true, the whole name must match; otherwise name is a substring"`
	Normalize *bool   `json:"normalize,omitempty" jsonschema:"when omitted or true, strip private-use icon glyphs (for example U+E65F) and trim whitespace before comparing names"`
	Control   string  `json:"control,omitempty" jsonschema:"control type name such as Button or Edit. Empty matches any type"`
}

type uiaDumpIn struct {
	uiaWindowIn
	HWND  uint64 `json:"hwnd,omitempty" jsonschema:"Win32 window handle as a decimal integer"`
	Depth int    `json:"depth,omitempty" jsonschema:"maximum tree depth. 0 uses 60. Values above 128 are clamped to 128"`
	Max   int    `json:"max,omitempty" jsonschema:"maximum elements to visit. 0 uses 20000. Values above 100000 are clamped to 100000"`
	View  string `json:"view,omitempty" jsonschema:"raw (default) or control"`
}

type uiaSetIn struct {
	uiaSelectorIn
	Value string `json:"value" jsonschema:"text written with ValuePattern.SetValue. An empty string clears the control"`
}

type uiaPointIn struct {
	X int `json:"x" jsonschema:"screen x in physical pixels"`
	Y int `json:"y" jsonschema:"screen y in physical pixels"`
}

func (s *Server) registerUIATools() {
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "uia_list_windows",
		Description: "List Win32 windows for UI Automation (class, process, title, visible). Separate from list_windows. Windows amd64 only, including a CGO_ENABLED=0 build. Chromium/Electron must be started with --force-renderer-accessibility, and the agent must run in the interactive user session.",
	}, s.toolUIAListWindows)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "uia_dump",
		Description: "Dump one window's UI Automation tree as JSON. Names are raw. Each node has a sibling-index path and runtime_id that can be passed to uia_invoke or uia_set_value. view is raw or control.",
	}, s.toolUIADump)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "uia_find",
		Description: "Find UI Automation elements by name, control type, index path, runtime id, or screen point. Name matching strips private-use icon glyphs unless normalize is false. Each result includes a selector to reuse.",
	}, s.toolUIAFind)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "uia_invoke",
		Description: "Invoke a UI Automation element (InvokePattern). Target it with the selector returned by uia_find or uia_dump: path, runtime_id, or x,y. Name match ignores private-use icon glyphs by default.",
	}, s.toolUIAInvoke)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "uia_set_value",
		Description: "Write text into a UI Automation element with ValuePattern.SetValue. Target it the same way as uia_invoke. An empty value clears the control.",
	}, s.toolUIASetValue)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "uia_element_at",
		Description: "Return the UI Automation element at a screen point (ElementFromPoint), including name, patterns, runtime_id, and a selector. ElementFromPoint is desktop-global: a transparent overlay window (for example Xunlei suspension-renderer) can be hit instead of the control under it. For an unnamed button, prefer path or runtime_id from uia_find or uia_dump.",
	}, s.toolUIAElementAt)
}

func (in uiaSelectorIn) selector() driver.UIASelector {
	return driver.UIASelector{
		HWND: in.HWND, Class: in.Class, Process: in.Process, Title: in.Title, Visible: in.Visible,
		View: in.View, Path: in.Path, RuntimeID: in.RuntimeID, X: in.X, Y: in.Y,
		Name: in.Name, Exact: in.Exact, Normalize: in.Normalize, Control: in.Control,
	}
}

func (s *Server) toolUIAListWindows(ctx context.Context, _ *mcp.CallToolRequest, in uiaWindowIn) (*mcp.CallToolResult, any, error) {
	list, err := s.drv.UIAWindows(ctx, driver.UIAWindowQuery{
		Class: in.Class, Process: in.Process, Title: in.Title, Visible: in.Visible,
	})
	if err != nil {
		return nil, nil, err
	}
	if list == nil {
		list = []driver.UIAWindow{}
	}
	return nil, map[string]any{"count": len(list), "windows": list}, nil
}

func (s *Server) toolUIADump(ctx context.Context, _ *mcp.CallToolRequest, in uiaDumpIn) (*mcp.CallToolResult, any, error) {
	// any: UIANode is recursive, and the MCP SDK rejects cyclic output schemas.
	// The value is still a driver.UIADump JSON object.
	dump, err := s.drv.UIADump(ctx, driver.UIADumpRequest{
		HWND: in.HWND, Class: in.Class, Process: in.Process, Title: in.Title, Visible: in.Visible,
		Depth: in.Depth, Max: in.Max, View: in.View,
	})
	if err != nil {
		return nil, nil, err
	}
	return nil, dump, nil
}

func (s *Server) toolUIAFind(ctx context.Context, _ *mcp.CallToolRequest, in uiaSelectorIn) (*mcp.CallToolResult, driver.UIAFindResult, error) {
	found, err := s.drv.UIAFind(ctx, in.selector())
	if err != nil {
		return nil, driver.UIAFindResult{}, err
	}
	return nil, found, nil
}

func (s *Server) toolUIAInvoke(ctx context.Context, _ *mcp.CallToolRequest, in uiaSelectorIn) (*mcp.CallToolResult, driver.UIAElement, error) {
	el, err := s.drv.UIAInvoke(ctx, in.selector())
	if err != nil {
		return nil, driver.UIAElement{}, err
	}
	return nil, el, nil
}

func (s *Server) toolUIASetValue(ctx context.Context, _ *mcp.CallToolRequest, in uiaSetIn) (*mcp.CallToolResult, driver.UIAElement, error) {
	el, err := s.drv.UIASetValue(ctx, in.uiaSelectorIn.selector(), in.Value)
	if err != nil {
		return nil, driver.UIAElement{}, err
	}
	return nil, el, nil
}

func (s *Server) toolUIAElementAt(ctx context.Context, _ *mcp.CallToolRequest, in uiaPointIn) (*mcp.CallToolResult, driver.UIAElement, error) {
	el, err := s.drv.UIAElementAt(ctx, in.X, in.Y)
	if err != nil {
		return nil, driver.UIAElement{}, err
	}
	return nil, el, nil
}
