package mcp

import (
	"context"
	"fmt"
	"image"
	"strings"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/utils/dpi"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type listDisplaysOut struct {
	Displays []driver.Display `json:"displays" jsonschema:"available displays"`
	Scale    dpi.Info         `json:"scale" jsonschema:"desktop DPI scale info"`
	Backend  Backend          `json:"backend" jsonschema:"local vs remote backend currently in use"`
}

type screenScaleOut struct {
	Factor    float64 `json:"factor" jsonschema:"physical = logical * factor"`
	DPI       float64 `json:"dpi" jsonschema:"effective DPI (factor * 96)"`
	Coords    string  `json:"coords" jsonschema:"coordinate space (physical)"`
	Awareness string  `json:"awareness,omitempty" jsonschema:"DPI awareness mode"`
	DPIAware  bool    `json:"dpi_aware" jsonschema:"whether process DPI awareness is enabled"`
	Platform  string  `json:"platform" jsonschema:"runtime OS platform"`
	Backend   Backend `json:"backend" jsonschema:"local vs remote backend currently in use"`
}

type captureScreenIn struct {
	Mode         string       `json:"mode,omitempty" jsonschema:"capture mode: display, rect, or window (default display)"`
	DisplayIndex int          `json:"display_index,omitempty" jsonschema:"display index when mode=display"`
	Rect         *driver.Rect `json:"rect,omitempty" jsonschema:"screen rectangle when mode=rect (physical pixels)"`
	WindowID     string       `json:"window_id,omitempty" jsonschema:"window id when mode=window"`
}

type captureScreenOut struct {
	MIME    string  `json:"mime" jsonschema:"image mime type"`
	Mode    string  `json:"mode" jsonschema:"capture mode used"`
	Backend Backend `json:"backend" jsonschema:"local vs remote backend that produced this image"`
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
		Description: "Capture a screenshot (display, rect, or window) and return a PNG image. Check backend_info / result.backend to confirm local vs remote.",
	}, s.toolCaptureScreen)
}

func (s *Server) toolListDisplays(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, listDisplaysOut, error) {
	list, err := s.drv.ListDisplays(ctx)
	if err != nil {
		return nil, listDisplaysOut{}, err
	}
	scale, err := s.scaleInfo(ctx)
	if err != nil {
		return nil, listDisplaysOut{}, err
	}
	return nil, listDisplaysOut{
		Displays: list,
		Scale:    scale,
		Backend:  s.backend(),
	}, nil
}

func (s *Server) toolScreenScale(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, screenScaleOut, error) {
	info, err := s.scaleInfo(ctx)
	if err != nil {
		return nil, screenScaleOut{}, err
	}
	return nil, screenScaleOut{
		Factor:    info.Factor,
		DPI:       info.DPI,
		Coords:    info.Coords,
		Awareness: info.Awareness,
		DPIAware:  info.Aware,
		Platform:  s.drv.Platform(),
		Backend:   s.backend(),
	}, nil
}

func (s *Server) toolCaptureScreen(ctx context.Context, _ *mcp.CallToolRequest, in captureScreenIn) (*mcp.CallToolResult, captureScreenOut, error) {
	mode := strings.ToLower(strings.TrimSpace(in.Mode))
	if mode == "" {
		mode = "display"
	}

	var (
		img image.Image
		err error
	)
	switch mode {
	case "display":
		img, err = s.drv.CaptureDisplay(ctx, in.DisplayIndex)
	case "rect":
		if in.Rect == nil {
			return nil, captureScreenOut{}, fmt.Errorf("%w: rect is required when mode=rect", driver.ErrInvalidArgument)
		}
		img, err = s.drv.CaptureRect(ctx, in.Rect.ToImageRect())
	case "window":
		if in.WindowID == "" {
			return nil, captureScreenOut{}, fmt.Errorf("%w: window_id is required when mode=window", driver.ErrInvalidArgument)
		}
		img, err = s.drv.CaptureWindow(ctx, driver.WindowID(in.WindowID))
	default:
		return nil, captureScreenOut{}, fmt.Errorf("%w: mode must be display|rect|window", driver.ErrInvalidArgument)
	}
	if err != nil {
		return nil, captureScreenOut{}, err
	}

	s.logCapture(mode)
	pngBytes, err := encodePNG(img)
	if err != nil {
		return nil, captureScreenOut{}, err
	}
	note := s.captureNote(mode, imageBoundsNote(img))
	return imageResult(pngBytes, note), captureScreenOut{
		MIME:    "image/png",
		Mode:    mode,
		Backend: s.backend(),
	}, nil
}
