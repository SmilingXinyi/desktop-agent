package mcp

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type keyTapIn struct {
	Key       string   `json:"key" jsonschema:"key name, e.g. enter, a, escape"`
	Modifiers []string `json:"modifiers,omitempty" jsonschema:"modifier keys such as ctrl, alt, shift, cmd"`
}

type typeTextIn struct {
	Text string `json:"text" jsonschema:"text to type via the keyboard"`
}

func (s *Server) registerKeyboardTools() {
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "key_tap",
		Description: "Tap a key, optionally with modifiers",
	}, s.toolKeyTap)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "type_text",
		Description: "Type a unicode text string",
	}, s.toolTypeText)
}

func (s *Server) toolKeyTap(ctx context.Context, _ *mcp.CallToolRequest, in keyTapIn) (*mcp.CallToolResult, okOut, error) {
	if err := s.drv.KeyTap(ctx, in.Key, in.Modifiers...); err != nil {
		return nil, okOut{}, err
	}
	return nil, okOut{OK: true}, nil
}

func (s *Server) toolTypeText(ctx context.Context, _ *mcp.CallToolRequest, in typeTextIn) (*mcp.CallToolResult, okOut, error) {
	if err := s.drv.TypeText(ctx, in.Text); err != nil {
		return nil, okOut{}, err
	}
	return nil, okOut{OK: true}, nil
}
