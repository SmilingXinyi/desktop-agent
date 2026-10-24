package mcp

import (
	"context"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/pointer"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type clickImageIn struct {
	X          int            `json:"x" jsonschema:"x in pixels of the latest screenshot (top-left is 0,0)"`
	Y          int            `json:"y" jsonschema:"y in pixels of the latest screenshot (top-left is 0,0)"`
	Button     string         `json:"button,omitempty" jsonschema:"mouse button: left, right, or center (default left)"`
	Double     bool           `json:"double,omitempty" jsonschema:"double-click when true"`
	ViewWidth  int            `json:"view_width,omitempty" jsonschema:"resized image width the coordinates refer to; omit to use the raw capture"`
	ViewHeight int            `json:"view_height,omitempty" jsonschema:"resized image height the coordinates refer to; omit to use the raw capture"`
	Frame      *pointer.Frame `json:"frame,omitempty" jsonschema:"optional capture frame; when omitted the latest capture_screen frame is used"`
}

type moveImageIn struct {
	X          int            `json:"x" jsonschema:"x in pixels of the latest screenshot (top-left is 0,0)"`
	Y          int            `json:"y" jsonschema:"y in pixels of the latest screenshot (top-left is 0,0)"`
	Smooth     bool           `json:"smooth,omitempty" jsonschema:"when true, slide linearly to the mapped point"`
	ViewWidth  int            `json:"view_width,omitempty" jsonschema:"resized image width the coordinates refer to; omit to use the raw capture"`
	ViewHeight int            `json:"view_height,omitempty" jsonschema:"resized image height the coordinates refer to; omit to use the raw capture"`
	Frame      *pointer.Frame `json:"frame,omitempty" jsonschema:"optional capture frame; when omitted the latest capture_screen frame is used"`
}

type dragImageIn struct {
	FromX      int            `json:"from_x" jsonschema:"drag start x in screenshot pixels"`
	FromY      int            `json:"from_y" jsonschema:"drag start y in screenshot pixels"`
	ToX        int            `json:"to_x" jsonschema:"drag end x in screenshot pixels"`
	ToY        int            `json:"to_y" jsonschema:"drag end y in screenshot pixels"`
	Button     string         `json:"button,omitempty" jsonschema:"mouse button: left, right, or center (default left)"`
	ViewWidth  int            `json:"view_width,omitempty" jsonschema:"resized image width the coordinates refer to; omit to use the raw capture"`
	ViewHeight int            `json:"view_height,omitempty" jsonschema:"resized image height the coordinates refer to; omit to use the raw capture"`
	Frame      *pointer.Frame `json:"frame,omitempty" jsonschema:"optional capture frame; when omitted the latest capture_screen frame is used"`
}

func (s *Server) registerImageTools() {
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "click_image",
		Description: "Click a point given in pixels of the latest capture_screen image (top-left is 0,0). Maps DPI scale and capture origin to mouse coordinates. Does not use raw screen coordinates.",
	}, s.toolClickImage)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "move_image",
		Description: "Move the cursor to a point given in pixels of the latest capture_screen image (top-left is 0,0). Maps DPI scale and capture origin to mouse coordinates.",
	}, s.toolMoveImage)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "drag_image",
		Description: "Drag between two points given in pixels of the latest capture_screen image (top-left is 0,0). Maps DPI scale and capture origin to mouse coordinates.",
	}, s.toolDragImage)
}

func (s *Server) toolClickImage(ctx context.Context, _ *mcp.CallToolRequest, in clickImageIn) (*mcp.CallToolResult, pointer.PointResult, error) {
	req := pointer.ClickInput{
		X: in.X, Y: in.Y,
		Button:     driver.MouseButton(in.Button),
		Double:     in.Double,
		ViewWidth:  in.ViewWidth,
		ViewHeight: in.ViewHeight,
		Frame:      in.Frame,
	}
	if remote, ok := s.drv.(pointer.ImagePointer); ok {
		out, err := remote.ClickImage(ctx, req)
		return nil, out, err
	}
	frame, err := pointer.Resolve(&s.frames, in.Frame, in.ViewWidth, in.ViewHeight)
	if err != nil {
		return nil, pointer.PointResult{}, err
	}
	sx, sy, err := pointer.Click(ctx, s.drv, frame, in.X, in.Y, driver.MouseButton(in.Button), in.Double)
	if err != nil {
		return nil, pointer.PointResult{}, err
	}
	return nil, pointer.PointResult{OK: true, ScreenX: sx, ScreenY: sy, Frame: frame}, nil
}

func (s *Server) toolMoveImage(ctx context.Context, _ *mcp.CallToolRequest, in moveImageIn) (*mcp.CallToolResult, pointer.PointResult, error) {
	req := pointer.MoveInput{
		X: in.X, Y: in.Y,
		Smooth:     in.Smooth,
		ViewWidth:  in.ViewWidth,
		ViewHeight: in.ViewHeight,
		Frame:      in.Frame,
	}
	if remote, ok := s.drv.(pointer.ImagePointer); ok {
		out, err := remote.MoveImage(ctx, req)
		return nil, out, err
	}
	frame, err := pointer.Resolve(&s.frames, in.Frame, in.ViewWidth, in.ViewHeight)
	if err != nil {
		return nil, pointer.PointResult{}, err
	}
	sx, sy, err := pointer.Move(ctx, s.drv, frame, in.X, in.Y, in.Smooth)
	if err != nil {
		return nil, pointer.PointResult{}, err
	}
	return nil, pointer.PointResult{OK: true, ScreenX: sx, ScreenY: sy, Frame: frame}, nil
}

func (s *Server) toolDragImage(ctx context.Context, _ *mcp.CallToolRequest, in dragImageIn) (*mcp.CallToolResult, pointer.DragResult, error) {
	req := pointer.DragInput{
		FromX: in.FromX, FromY: in.FromY,
		ToX: in.ToX, ToY: in.ToY,
		Button:     driver.MouseButton(in.Button),
		ViewWidth:  in.ViewWidth,
		ViewHeight: in.ViewHeight,
		Frame:      in.Frame,
	}
	if remote, ok := s.drv.(pointer.ImagePointer); ok {
		out, err := remote.DragImage(ctx, req)
		return nil, out, err
	}
	frame, err := pointer.Resolve(&s.frames, in.Frame, in.ViewWidth, in.ViewHeight)
	if err != nil {
		return nil, pointer.DragResult{}, err
	}
	x1, y1, x2, y2, err := pointer.Drag(ctx, s.drv, frame, in.FromX, in.FromY, in.ToX, in.ToY, driver.MouseButton(in.Button))
	if err != nil {
		return nil, pointer.DragResult{}, err
	}
	return nil, pointer.DragResult{
		OK:          true,
		FromScreenX: x1, FromScreenY: y1,
		ToScreenX: x2, ToScreenY: y2,
		Frame: frame,
	}, nil
}
