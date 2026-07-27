package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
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

	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	remoteURL := fs.String("remote", envOr("DESKTOP_AGENT_REMOTE", ""), "remote agent HTTP base URL (e.g. http://host:8080); empty = local Driver")
	token := fs.String("token", envOr("DESKTOP_AGENT_TOKEN", ""), "Bearer token for remote agent (or DESKTOP_AGENT_TOKEN)")
	if err := fs.Parse(normalizeArgs(os.Args[1:])); err != nil {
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
	if strings.TrimSpace(remoteURL) == "" {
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
	if err := drv.Ping(context.Background()); err != nil {
		return nil, "", fmt.Errorf("remote health check failed for %s: %w", drv.BaseURL(), err)
	}
	return drv, "remote:" + drv.BaseURL(), nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// normalizeArgs rewrites "--remote URL" / "--token X" packed into one argv
// (a common MCP config footgun) into separate flag arguments.
func normalizeArgs(args []string) []string {
	out := make([]string, 0, len(args))
	for _, a := range args {
		switch {
		case strings.HasPrefix(a, "--remote ") && !strings.Contains(a, "="):
			out = append(out, "--remote", strings.TrimSpace(strings.TrimPrefix(a, "--remote ")))
		case strings.HasPrefix(a, "--token ") && !strings.Contains(a, "="):
			out = append(out, "--token", strings.TrimSpace(strings.TrimPrefix(a, "--token ")))
		case strings.HasPrefix(a, "-remote ") && !strings.HasPrefix(a, "-remote=") && !strings.Contains(strings.TrimPrefix(a, "-"), "="):
			out = append(out, "-remote", strings.TrimSpace(strings.TrimPrefix(a, "-remote ")))
		default:
			out = append(out, a)
		}
	}
	return out
}
