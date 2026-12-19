// Package mcp exposes desktop-agent Driver capabilities as an MCP server.
package mcp

import (
	"context"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/pointer"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Version is reported in MCP Implementation metadata.
var Version = "dev"

// Server wraps an mcp.Server bound to a Driver.
type Server struct {
	drv    driver.Driver
	server *mcp.Server
	// frames remembers the latest local capture. Remote drivers map on the agent instead.
	frames pointer.Session
}

// New creates an MCP server that maps tools onto drv.
func New(drv driver.Driver) *Server {
	s := &Server{
		drv: drv,
		server: mcp.NewServer(&mcp.Implementation{
			Name:    "desktop-agent",
			Version: Version,
		}, &mcp.ServerOptions{
			Instructions: serverInstructions,
		}),
	}
	s.registerTools()
	return s
}

// serverInstructions is shown to MCP clients (e.g. Cursor) so models know
// which machine tools affect.
const serverInstructions = `Desktop automation tools (windows, screen capture, mouse, keyboard, open apps, exec commands).

Backend is fixed when this MCP process starts (exclusive, no runtime switch):
- Without --remote / DESKTOP_AGENT_REMOTE: LOCAL mode — tools control the machine running this mcp binary (screenshots are of that local desktop).
- With --remote <agent-http-url>: REMOTE mode — every tool call is proxied to that agent serve HTTP API only. There is no fallback to the local desktop if remote fails.
- capture_screen always captures whichever backend was selected above. If --remote points at 127.0.0.1 on the same machine as mcp, you will see this machine's screen because that is the remote target. Pass include_cursor=true to draw the mouse cursor onto the screenshot.
- open_app launches apps/files/URIs on the selected backend desktop.
- exec_command runs argv/shell commands on the selected backend host (use detach=true for shutdown).
- click_image, move_image, and drag_image take pixels of the latest capture_screen image (top-left is 0,0). They map DPI scale and capture origin onto mouse coordinates. mouse_move, mouse_click, and mouse_drag still use raw mouse coordinates.
- uia_list_windows, uia_dump, uia_find, uia_invoke, uia_set_value, and uia_element_at drive Windows UI Automation. They work on windows/amd64, including a CGO_ENABLED=0 binary, and return ErrUnsupported elsewhere. Chromium/Electron targets must be started with --force-renderer-accessibility. The agent must run in the interactive user session, not session 0.
- UI Automation names are returned raw (icon fonts may include private-use glyphs such as U+E65F). Name search strips those glyphs unless normalize is false. Reuse a result's selector (path or runtime_id) to click unnamed icon buttons. uia_element_at uses ElementFromPoint and can hit a transparent overlay (for example Xunlei suspension-renderer) instead of the control underneath; prefer path or runtime_id for unnamed buttons. uia_dump depth above 128 and max above 100000 are clamped (0 uses 60 and 20000).
`

// MCP returns the underlying SDK server (for tests).
func (s *Server) MCP() *mcp.Server { return s.server }

// Run serves MCP over the given transport until the client disconnects or ctx is cancelled.
func (s *Server) Run(ctx context.Context, t mcp.Transport) error {
	return s.server.Run(ctx, t)
}

func (s *Server) registerTools() {
	s.registerWindowTools()
	s.registerScreenTools()
	s.registerMouseTools()
	s.registerImageTools()
	s.registerKeyboardTools()
	s.registerAppTools()
	s.registerSystemTools()
	s.registerUIATools()
}
