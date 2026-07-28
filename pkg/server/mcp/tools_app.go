package mcp

import (
	"context"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type openAppIn struct {
	Name string   `json:"name,omitempty" jsonschema:"application name such as notepad, TextEdit, Google Chrome (mutually exclusive with path/uri)"`
	Path string   `json:"path,omitempty" jsonschema:"executable path, .app bundle, or file path (mutually exclusive with name/uri)"`
	URI  string   `json:"uri,omitempty" jsonschema:"URL or URI to open, e.g. https://example.com (mutually exclusive with name/path)"`
	Args []string `json:"args,omitempty" jsonschema:"optional arguments passed to the launched application"`
}

type openAppOut struct {
	OK     bool   `json:"ok"`
	Target string `json:"target"`
}

func (s *Server) registerAppTools() {
	mcp.AddTool(s.server, &mcp.Tool{
		Name: "open_app",
		Description: "Open/launch an application, file, or URI on the active desktop backend. " +
			"Provide exactly one of name, path, or uri. Examples: name=notepad, name=TextEdit, " +
			"path=/Applications/Safari.app, uri=https://example.com",
	}, s.toolOpenApp)
}

func (s *Server) toolOpenApp(ctx context.Context, _ *mcp.CallToolRequest, in openAppIn) (*mcp.CallToolResult, openAppOut, error) {
	opts := driver.OpenAppOptions{Name: in.Name, Path: in.Path, URI: in.URI, Args: in.Args}
	if err := s.drv.OpenApp(ctx, opts); err != nil {
		return nil, openAppOut{}, err
	}
	return nil, openAppOut{OK: true, Target: opts.Target()}, nil
}
