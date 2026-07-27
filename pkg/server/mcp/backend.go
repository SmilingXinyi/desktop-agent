package mcp

import (
	"context"
	"fmt"
	"log"

	"github.com/SmilingXinyi/desktop-agent/pkg/utils/dpi"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Backend describes which desktop the MCP tools are controlling.
type Backend struct {
	Mode       string `json:"mode" jsonschema:"local or remote"`
	Endpoint   string `json:"endpoint,omitempty" jsonschema:"remote agent HTTP base URL when mode=remote"`
	Platform   string `json:"platform" jsonschema:"OS platform reported by the driver"`
	MCPVersion string `json:"mcp_version" jsonschema:"desktop-agent MCP server version"`
}

type remoteBackend interface {
	BaseURL() string
	ScreenScale(ctx context.Context) (dpi.Info, error)
}

func (s *Server) backend() Backend {
	b := Backend{
		Mode:       "local",
		Platform:   s.drv.Platform(),
		MCPVersion: Version,
	}
	if r, ok := s.drv.(remoteBackend); ok {
		b.Mode = "remote"
		b.Endpoint = r.BaseURL()
	}
	return b
}

func (s *Server) registerMetaTools() {
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "backend_info",
		Description: "Show whether this MCP controls the local desktop or a remote agent serve endpoint",
	}, s.toolBackendInfo)
}

func (s *Server) toolBackendInfo(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, Backend, error) {
	return nil, s.backend(), nil
}

func (s *Server) scaleInfo(ctx context.Context) (dpi.Info, error) {
	if r, ok := s.drv.(remoteBackend); ok {
		return r.ScreenScale(ctx)
	}
	return dpi.DefaultInfo(), nil
}

func (s *Server) captureNote(mode string, bounds string) string {
	b := s.backend()
	if b.Mode == "remote" {
		return fmt.Sprintf("captured via remote agent %s (platform=%s, mode=%s%s)", b.Endpoint, b.Platform, mode, bounds)
	}
	return fmt.Sprintf("captured via local driver (platform=%s, mode=%s%s)", b.Platform, mode, bounds)
}

func (s *Server) logCapture(mode string) {
	b := s.backend()
	if b.Mode == "remote" {
		log.Printf("capture_screen backend=remote endpoint=%s platform=%s mode=%s", b.Endpoint, b.Platform, mode)
		return
	}
	log.Printf("capture_screen backend=local platform=%s mode=%s", b.Platform, mode)
}
