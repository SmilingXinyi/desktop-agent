package mcp

import (
	"context"
	"fmt"
	"image"
	"strings"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/pointer"
	"github.com/SmilingXinyi/desktop-agent/pkg/utils/dpi"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type listDisplaysOut struct {
	Displays []driver.Display `json:"displays" jsonschema:"available displays"`
	Scale    dpi.Info         `json:"scale" jsonschema:"desktop DPI scale info"`
}

type screenScaleOut struct {
	Factor    float64 `json:"factor" jsonschema:"physical = logical * factor"`
	DPI       float64 `json:"dpi" jsonschema:"effective DPI (factor * 96)"`
	Coords    string  `json:"coords" jsonschema:"coordinate space (physical)"`
	Awareness string  `json:"awareness,omitempty" jsonschema:"DPI awareness mode"`
	DPIAware  bool    `json:"dpi_aware" jsonschema:"whether process DPI awareness is enabled"`
	Platform  string  `json:"platform" jsonschema:"runtime OS platform"`
}

type captureScreenIn struct {
	Mode          string       `json:"mode,omitempty" jsonschema:"capture mode: display, rect, or window (default display)"`
	DisplayIndex  int          `json:"display_index,omitempty" jsonschema:"display index when mode=display"`
	Rect          *driver.Rect `json:"rect,omitempty" jsonschema:"screen rectangle when mode=rect (physical pixels)"`
	WindowID      string       `json:"window_id,omitempty" jsonschema:"window id when mode=window"`
	IncludeCursor bool         `json:"include_cursor,omitempty" jsonschema:"draw the mouse cursor onto the screenshot"`
}

func (s *Server) registerScreenTools() {
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "list_displays",
		Description: "List displays with bounds and desktop DPI scale",
	}, s.toolListDisplays)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "screen_scale",
		Description: "Return desktop DPI scale factor (coordinates are physical pixels)",
	}, s.toolScreenScale)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "capture_screen",
		Description: "Capture a screenshot (display, rect, or window) as PNG from the active MCP backend: local desktop if mcp was started without --remote, or the remote agent serve desktop if --remote was set. Never falls back across backends. Set include_cursor=true to draw the mouse cursor onto the image.",
	}, s.toolCaptureScreen)
}

func (s *Server) toolListDisplays(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, listDisplaysOut, error) {
	list, err := s.drv.ListDisplays(ctx)
	if err != nil {
		return nil, listDisplaysOut{}, err
	}
	return nil, listDisplaysOut{
		Displays: list,
		Scale:    s.scaleInfo(ctx),
	}, nil
}

func (s *Server) toolScreenScale(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, screenScaleOut, error) {
	info := s.scaleInfo(ctx)
	return nil, screenScaleOut{
		Factor:    info.Factor,
		DPI:       info.DPI,
		Coords:    info.Coords,
		Awareness: info.Awareness,
		DPIAware:  info.Aware,
		Platform:  s.drv.Platform(),
	}, nil
}

// scaleProvider is implemented by remote HTTP drivers.
type scaleProvider interface {
	ScreenScale(ctx context.Context) (dpi.Info, error)
}

func (s *Server) scaleInfo(ctx context.Context) dpi.Info {
	if p, ok := s.drv.(scaleProvider); ok {
		if info, err := p.ScreenScale(ctx); err == nil {
			return info
		}
	}
	return dpi.DefaultInfo()
}

func (s *Server) toolCaptureScreen(ctx context.Context, _ *mcp.CallToolRequest, in captureScreenIn) (*mcp.CallToolResult, any, error) {
	mode := strings.ToLower(strings.TrimSpace(in.Mode))
	if mode == "" {
		mode = "display"
	}
	screen, err := pointer.ScreenRect(ctx, s.drv, mode, in.DisplayIndex, in.Rect, driver.WindowID(in.WindowID))
	if err != nil {
		return nil, nil, err
	}

	var img image.Image
	opts := driver.CaptureOptions{IncludeCursor: in.IncludeCursor}
	switch mode {
	case "display":
		img, err = s.drv.CaptureDisplay(ctx, in.DisplayIndex, opts)
	case "rect":
		img, err = s.drv.CaptureRect(ctx, screen.ToImageRect(), opts)
	case "window":
		img, err = s.drv.CaptureWindow(ctx, driver.WindowID(in.WindowID), opts)
	default:
		return nil, nil, fmt.Errorf("%w: mode must be display|rect|window", driver.ErrInvalidArgument)
	}
	if err != nil {
		return nil, nil, err
	}
	frame, err := pointer.FrameFromImage(img, screen)
	if err != nil {
		return nil, nil, err
	}
	// Remote agents store the frame themselves. Keep a local copy too so a
	// local driver can click without a second capture.
	s.frames.Store(frame)

	pngBytes, err := encodePNG(img)
	if err != nil {
		return nil, nil, err
	}
	// Return image via content only (Out=any/nil). Several MCP clients drop
	// ImageContent when structuredContent is also present (Go SDK auto-fills
	// structuredContent from a typed Out value).
	b := img.Bounds()
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("screenshot png mode=%s size=%dx%d bytes=%d\nframe %s", mode, b.Dx(), b.Dy(), len(pngBytes), frame.Summary()),
			},
			&mcp.ImageContent{
				Data:     pngBytes,
				MIMEType: "image/png",
			},
		},
	}, nil, nil
}
