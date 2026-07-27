package mcp_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/SmilingXinyi/desktop-agent/config"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver/fake"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver/remote"
	httpserver "github.com/SmilingXinyi/desktop-agent/pkg/server/http"
	mcpserver "github.com/SmilingXinyi/desktop-agent/pkg/server/mcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCPCaptureUsesRemoteBackend(t *testing.T) {
	fakeDrv := &fake.Driver{PlatformName: "windows", Windows: fake.SampleWindows()}
	ts := httptest.NewServer(httpserver.New(config.Default(), fakeDrv).Handler())
	t.Cleanup(ts.Close)

	remoteDrv, err := remote.New(remote.Config{BaseURL: ts.URL, HTTPClient: ts.Client()})
	if err != nil {
		t.Fatal(err)
	}
	if err := remoteDrv.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}

	srv := mcpserver.New(remoteDrv)
	ctx := context.Background()
	t1, t2 := mcp.NewInMemoryTransports()
	ss, err := srv.MCP().Connect(ctx, t1, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "v0"}, nil)
	cs, err := client.Connect(ctx, t2, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "backend_info"})
	if err != nil || res.IsError {
		t.Fatalf("backend_info: %v %+v", err, res)
	}
	var backend struct {
		Mode     string `json:"mode"`
		Endpoint string `json:"endpoint"`
		Platform string `json:"platform"`
	}
	mustUnmarshalStructured(t, res, &backend)
	if backend.Mode != "remote" || backend.Endpoint != ts.URL || backend.Platform != "windows" {
		t.Fatalf("backend=%+v", backend)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "capture_screen",
		Arguments: map[string]any{"mode": "display"},
	})
	if err != nil || res.IsError {
		t.Fatalf("capture: %v %+v", err, res)
	}
	var out struct {
		Backend struct {
			Mode     string `json:"mode"`
			Endpoint string `json:"endpoint"`
		} `json:"backend"`
	}
	mustUnmarshalStructured(t, res, &out)
	if out.Backend.Mode != "remote" || out.Backend.Endpoint != ts.URL {
		t.Fatalf("capture backend=%+v", out.Backend)
	}
	foundText, foundImage := false, false
	for _, c := range res.Content {
		switch v := c.(type) {
		case *mcp.TextContent:
			foundText = true
			if v.Text == "" || !contains(v.Text, "remote agent") {
				t.Fatalf("note=%q", v.Text)
			}
		case *mcp.ImageContent:
			foundImage = true
		}
	}
	if !foundText || !foundImage {
		t.Fatalf("text=%v image=%v", foundText, foundImage)
	}
	if len(fakeDrv.CapturedModes) == 0 {
		t.Fatal("remote HTTP did not hit fake CaptureDisplay")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
