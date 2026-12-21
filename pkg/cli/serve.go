package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"

	"github.com/SmilingXinyi/desktop-agent/config"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	grpcserver "github.com/SmilingXinyi/desktop-agent/pkg/server/grpc"
	httpserver "github.com/SmilingXinyi/desktop-agent/pkg/server/http"
	wsserver "github.com/SmilingXinyi/desktop-agent/pkg/server/ws"
	"github.com/SmilingXinyi/desktop-agent/pkg/utils/dpi"
	"github.com/SmilingXinyi/desktop-agent/pkg/utils/permission"
)

func (a *App) cmdServe(args []string) int {
	if a.opts.ServeFunc != nil {
		if err := a.opts.ServeFunc(context.Background(), args); err != nil {
			return a.fail(err)
		}
		return ExitOK
	}
	if err := runServe(args, a.opts.NewDriver); err != nil {
		return a.fail(err)
	}
	return ExitOK
}

func runServe(args []string, newDriver func() driver.Driver) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	configPath := fs.String("config", "config/config.example.yaml", "path to config yaml")
	httpAddr := fs.String("http", "", "override HTTP listen address")
	grpcAddr := fs.String("grpc", "", "override gRPC listen address")
	token := fs.String("token", "", "override auth token")
	if err := fs.Parse(args); err != nil {
		return errUsage
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		return err
	}
	if *httpAddr != "" {
		cfg.Server.HTTPAddr = *httpAddr
	}
	if *grpcAddr != "" {
		cfg.Server.GRPCAddr = *grpcAddr
	}
	if *token != "" {
		cfg.Security.Token = *token
	}

	if msg := unauthenticatedListenWarning(cfg.Security.Token, cfg.Server.HTTPAddr, cfg.Server.GRPCAddr); msg != "" {
		log.Print(msg)
	}

	scale := dpi.Default()
	log.Printf("dta starting goos=%s dpi_factor=%.2f", runtime.GOOS, scale.Factor)
	for _, item := range permission.Check().Items {
		log.Printf("permission %s granted=%v required=%v tip=%s", item.Name, item.Granted, item.Required, item.PlatformTip)
	}

	drv := newDriver()
	defer func() { _ = drv.Close() }()
	log.Printf("driver platform=%s", drv.Platform())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	httpSrv := httpserver.New(cfg, drv)
	wsSrv := wsserver.New(cfg, drv)
	httpSrv.Mount(wsSrv.Path(), wsSrv.Handler())

	errCh := make(chan error, 2)
	go func() {
		log.Printf("HTTP/WS listening on %s (ws %s)", cfg.Server.HTTPAddr, cfg.Server.WSPath)
		if err := httpSrv.Start(ctx); err != nil {
			errCh <- fmt.Errorf("http: %w", err)
		}
	}()
	go func() {
		log.Printf("gRPC listening on %s", cfg.Server.GRPCAddr)
		if err := grpcserver.Start(ctx, cfg, drv); err != nil && !errors.Is(err, context.Canceled) {
			errCh <- fmt.Errorf("grpc: %w", err)
		}
	}()

	select {
	case <-ctx.Done():
		log.Printf("shutting down...")
		return nil
	case err := <-errCh:
		return err
	}
}

// listenAddrIsLoopback reports whether addr binds only a loopback interface.
// An empty host (":8080") listens on all interfaces.
func listenAddrIsLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func unauthenticatedListenWarning(token, httpAddr, grpcAddr string) string {
	if token != "" {
		return ""
	}
	if listenAddrIsLoopback(httpAddr) && listenAddrIsLoopback(grpcAddr) {
		return ""
	}
	return fmt.Sprintf("warning: token is empty and listen address is not loopback (http=%s grpc=%s); anyone who can reach these ports can control the desktop. Set --token and restrict network access. gRPC currently has no token check.", httpAddr, grpcAddr)
}
