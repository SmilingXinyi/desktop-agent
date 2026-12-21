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
	// stdout is reserved for MCP JSON-RPC in stdio mode; keep logs on stderr.
	log.SetOutput(os.Stderr)
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("dta-mcp: ")

	fs := flag.NewFlagSet("dta-mcp", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	opts := options{}
	fs.StringVar(&opts.remote, "remote", envOr("DESKTOP_AGENT_REMOTE", ""),
		"exclusive remote mode: agent HTTP base URL (e.g. http://host:8080). When set, ALL tools (including screenshots) use only that server; no local desktop fallback. Empty = local Driver")
	fs.StringVar(&opts.token, "token", envOr("DESKTOP_AGENT_TOKEN", ""),
		"Bearer token for --remote agent, and for HTTP MCP clients (or env DESKTOP_AGENT_TOKEN)")
	fs.IntVar(&opts.port, "port", 0,
		"HTTP listen port on 0.0.0.0. Implies HTTP mode. Default 8765 when --http or --daemon is set")
	fs.BoolVar(&opts.httpMode, "http", false,
		"serve Streamable HTTP MCP on 0.0.0.0 instead of stdio")
	fs.BoolVar(&opts.daemon, "daemon", false,
		"start HTTP MCP in the background and return immediately")
	opts.daemonChild = os.Getenv("DTA_MCP_DAEMON_CHILD") == "1"
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}
	if err := opts.validate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}

	if opts.daemon && !opts.daemonChild {
		if err := startDaemon(os.Args[1:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	if opts.daemonChild {
		if err := redirectDaemonLogs(); err != nil {
			log.Fatal(err)
		}
	}

	drv, mode, err := openDriver(opts.remote, opts.token)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = drv.Close() }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := mcpserver.New(drv)
	if opts.httpEnabled() {
		addr := mcpserver.HTTPAddr(opts.listenPort())
		if opts.token == "" {
			log.Printf("warning: HTTP MCP is listening on %s without --token", addr)
		}
		log.Printf("starting HTTP MCP server mode=%s platform=%s version=%s addr=%s path=%s",
			mode, drv.Platform(), mcpserver.Version, addr, mcpserver.HTTPPath)
		if err := srv.ListenAndServe(ctx, addr, opts.token); err != nil {
			log.Fatal(err)
		}
		return
	}

	log.Printf("starting stdio MCP server mode=%s platform=%s version=%s", mode, drv.Platform(), mcpserver.Version)
	if err := srv.Run(ctx, &mcp.StdioTransport{}); err != nil && err != context.Canceled {
		log.Fatal(err)
	}
}

func redirectDaemonLogs() error {
	logPath, _, err := daemonPaths()
	if err != nil {
		return err
	}
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	log.SetOutput(f)
	return nil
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
