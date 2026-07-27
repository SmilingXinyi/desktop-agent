// Package mcp exposes desktop-agent Driver capabilities as an MCP server.
package mcp

import (
	"context"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Version is reported in MCP Implementation metadata.
var Version = "dev"

// Server wraps an mcp.Server bound to a Driver.
type Server struct {
	drv    driver.Driver
	server *mcp.Server
}

// New creates an MCP server that maps tools onto drv.
func New(drv driver.Driver) *Server {
	s := &Server{
		drv: drv,
		server: mcp.NewServer(&mcp.Implementation{
			Name:    "desktop-agent",
			Version: Version,
		}, nil),
	}
	s.registerTools()
	return s
}

// MCP returns the underlying SDK server (for tests).
func (s *Server) MCP() *mcp.Server { return s.server }

// Run serves MCP over the given transport until the client disconnects or ctx is cancelled.
func (s *Server) Run(ctx context.Context, t mcp.Transport) error {
	return s.server.Run(ctx, t)
}

func (s *Server) registerTools() {
	s.registerMetaTools()
	s.registerWindowTools()
	s.registerScreenTools()
	s.registerMouseTools()
	s.registerKeyboardTools()
}
