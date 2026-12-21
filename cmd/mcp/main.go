package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver/remote"
	mcpserver "github.com/SmilingXinyi/desktop-agent/pkg/server/mcp"
	"github.com/SmilingXinyi/desktop-agent/pkg/utils/dpi"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	// stdout is reserved for MCP JSON-RPC; keep logs on stderr.
	log.SetOutput(os.Stderr)
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("desktop-agent-mcp: ")

	fs := flag.NewFlagSet("desktop-agent-mcp", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	remoteURL := fs.String("remote", envOr("DESKTOP_AGENT_REMOTE", ""),
		"exclusive remote mode: agent HTTP base URL (e.g. http://host:8080). When set, ALL tools (including screenshots) use only that server; no local desktop fallback. Empty = local Driver")
	token := fs.String("token", envOr("DESKTOP_AGENT_TOKEN", ""),
		"Bearer token for --remote agent (or env DESKTOP_AGENT_TOKEN)")
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}

	drv, mode, err := openDriver(*remoteURL, *token)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = drv.Close() }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := mcpserver.New(drv)
	log.Printf("starting stdio MCP server mode=%s platform=%s version=%s", mode, drv.Platform(), mcpserver.Version)
	if err := srv.Run(ctx, &mcp.StdioTransport{}); err != nil && err != context.Canceled {
		log.Fatal(err)
	}
}

func openDriver(remoteURL, token string) (driver.Driver, string, error) {
	if remoteURL == "" {
		// Local desktop control: enable DPI awareness before any desktop APIs.
		dpi.Enable()
		return driver.New(), "local", nil
	}
	drv, err := remote.New(remote.Config{
		BaseURL: remoteURL,
		Token:   token,
	})
	if err != nil {
		return nil, "", fmt.Errorf("remote driver: %w", err)
	}
	return drv, "remote:" + remoteURL, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
