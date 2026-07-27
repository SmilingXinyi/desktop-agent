package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	mcpserver "github.com/SmilingXinyi/desktop-agent/pkg/server/mcp"
	"github.com/SmilingXinyi/desktop-agent/pkg/utils/dpi"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	// stdout is reserved for MCP JSON-RPC; keep logs on stderr.
	log.SetOutput(os.Stderr)
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("desktop-agent-mcp: ")

	// Windows: enable Per-Monitor DPI awareness before any desktop APIs.
	dpi.Enable()

	drv := driver.New()
	defer func() { _ = drv.Close() }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := mcpserver.New(drv)
	log.Printf("starting stdio MCP server platform=%s version=%s", drv.Platform(), mcpserver.Version)
	if err := srv.Run(ctx, &mcp.StdioTransport{}); err != nil && err != context.Canceled {
		log.Fatal(err)
	}
}
