package mcp

import (
	"context"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type keyTapIn struct {
	Key       string   `json:"key" jsonschema:"key name, e.g. enter, a, escape"`
	Modifiers []string `json:"modifiers,omitempty" jsonschema:"modifier keys such as ctrl, alt, shift, cmd"`
}

type fireShortcutIn struct {
	Keys string `json:"keys" jsonschema:"shortcut chord to fire, e.g. ctrl+c, ctrl+shift+s, cmd+s, alt+f4"`
}

type typeTextIn struct {
	Text string `json:"text" jsonschema:"text to type via the keyboard"`
}

type shortcutOut struct {
	OK        bool     `json:"ok"`
	Keys      string   `json:"keys"`
	Key       string   `json:"key"`
	Modifiers []string `json:"modifiers,omitempty"`
}

func (s *Server) registerKeyboardTools() {
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "key_tap",
		Description: "Tap a key, optionally with modifiers",
	}, s.toolKeyTap)

	mcp.AddTool(s.server, &mcp.Tool{
		Name: "fire_shortcut",
		Description: "Fire a keyboard shortcut/hotkey chord such as ctrl+c, ctrl+shift+s, cmd+s, or alt+f4. " +
			"Prefer this over key_tap when the caller has a single chord string.",
	}, s.toolFireShortcut)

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

func (s *Server) toolFireShortcut(ctx context.Context, _ *mcp.CallToolRequest, in fireShortcutIn) (*mcp.CallToolResult, shortcutOut, error) {
	key, mods, err := driver.ParseShortcut(in.Keys)
	if err != nil {
		return nil, shortcutOut{}, err
	}
	if err := s.drv.KeyTap(ctx, key, mods...); err != nil {
		return nil, shortcutOut{}, err
	}
	return nil, shortcutOut{OK: true, Keys: in.Keys, Key: key, Modifiers: mods}, nil
}

func (s *Server) toolTypeText(ctx context.Context, _ *mcp.CallToolRequest, in typeTextIn) (*mcp.CallToolResult, okOut, error) {
	if err := s.drv.TypeText(ctx, in.Text); err != nil {
		return nil, okOut{}, err
	}
	return nil, okOut{OK: true}, nil
}
