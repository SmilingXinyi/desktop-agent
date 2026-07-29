package mcp

import (
	"context"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type mousePositionOut struct {
	X int `json:"x" jsonschema:"cursor x in physical pixels"`
	Y int `json:"y" jsonschema:"cursor y in physical pixels"`
}

type mouseMoveIn struct {
	X      int  `json:"x" jsonschema:"target x in physical pixels"`
	Y      int  `json:"y" jsonschema:"target y in physical pixels"`
	Smooth bool `json:"smooth,omitempty" jsonschema:"when true, slide linearly to the target instead of teleporting"`
}

type mouseClickIn struct {
	Button string `json:"button,omitempty" jsonschema:"mouse button: left, right, or center (default left)"`
	Double bool   `json:"double,omitempty" jsonschema:"double-click when true"`
}

type mouseDragIn struct {
	FromX  int    `json:"from_x" jsonschema:"drag start x"`
	FromY  int    `json:"from_y" jsonschema:"drag start y"`
	ToX    int    `json:"to_x" jsonschema:"drag end x"`
	ToY    int    `json:"to_y" jsonschema:"drag end y"`
	Button string `json:"button,omitempty" jsonschema:"mouse button: left, right, or center (default left)"`
}

type mouseScrollIn struct {
	DX int `json:"dx,omitempty" jsonschema:"horizontal scroll delta"`
	DY int `json:"dy,omitempty" jsonschema:"vertical scroll delta (negative scrolls up)"`
}

func (s *Server) registerMouseTools() {
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mouse_position",
		Description: "Get the current cursor position in physical pixels",
	}, s.toolMousePosition)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mouse_move",
		Description: "Move the mouse cursor to absolute physical-pixel coordinates (optional linear smooth slide)",
	}, s.toolMouseMove)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mouse_click",
		Description: "Click a mouse button at the current cursor position",
	}, s.toolMouseClick)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mouse_drag",
		Description: "Drag from (from_x,from_y) to (to_x,to_y) with a mouse button",
	}, s.toolMouseDrag)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "mouse_scroll",
		Description: "Scroll the mouse wheel by dx/dy deltas",
	}, s.toolMouseScroll)
}

func (s *Server) toolMousePosition(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, mousePositionOut, error) {
	x, y, err := s.drv.CursorPosition(ctx)
	if err != nil {
		return nil, mousePositionOut{}, err
	}
	return nil, mousePositionOut{X: x, Y: y}, nil
}

func (s *Server) toolMouseMove(ctx context.Context, _ *mcp.CallToolRequest, in mouseMoveIn) (*mcp.CallToolResult, okOut, error) {
	if err := s.drv.MouseMove(ctx, in.X, in.Y, in.Smooth); err != nil {
		return nil, okOut{}, err
	}
	return nil, okOut{OK: true}, nil
}

func (s *Server) toolMouseClick(ctx context.Context, _ *mcp.CallToolRequest, in mouseClickIn) (*mcp.CallToolResult, okOut, error) {
	if err := s.drv.MouseClick(ctx, driver.MouseButton(in.Button), in.Double); err != nil {
		return nil, okOut{}, err
	}
	return nil, okOut{OK: true}, nil
}

func (s *Server) toolMouseDrag(ctx context.Context, _ *mcp.CallToolRequest, in mouseDragIn) (*mcp.CallToolResult, okOut, error) {
	if err := s.drv.MouseDrag(ctx, in.FromX, in.FromY, in.ToX, in.ToY, driver.MouseButton(in.Button)); err != nil {
		return nil, okOut{}, err
	}
	return nil, okOut{OK: true}, nil
}

func (s *Server) toolMouseScroll(ctx context.Context, _ *mcp.CallToolRequest, in mouseScrollIn) (*mcp.CallToolResult, okOut, error) {
	if err := s.drv.MouseScroll(ctx, in.DX, in.DY); err != nil {
		return nil, okOut{}, err
	}
	return nil, okOut{OK: true}, nil
}
