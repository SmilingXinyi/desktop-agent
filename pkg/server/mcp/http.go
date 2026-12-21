package mcp

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	// DefaultHTTPPort is used when HTTP mode starts without --port.
	DefaultHTTPPort = 8765
	// DefaultHTTPHost binds every interface so remote Cursor clients can connect.
	DefaultHTTPHost = "0.0.0.0"
	// HTTPPath is the Streamable HTTP MCP endpoint.
	HTTPPath = "/mcp"
)

// HTTPAddr returns the default listen address for port.
func HTTPAddr(port int) string {
	return fmt.Sprintf("%s:%d", DefaultHTTPHost, port)
}

// HTTPHandler serves Streamable HTTP MCP at /mcp.
// An empty token disables auth. /api/health stays open for liveness checks.
func (s *Server) HTTPHandler(token string) http.Handler {
	mux := http.NewServeMux()
	stream := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return s.server
	}, nil)
	mux.Handle(HTTPPath, stream)
	mux.Handle(HTTPPath+"/", stream)
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})
	return bearerAuth(token, mux)
}

// ListenAndServe serves HTTP MCP until ctx is cancelled.
func (s *Server) ListenAndServe(ctx context.Context, addr, token string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Handler:           s.HTTPHandler(token),
		ReadHeaderTimeout: 5 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ln)
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
		err := <-errCh
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func bearerAuth(token string, next http.Handler) http.Handler {
	if token == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/health" {
			next.ServeHTTP(w, r)
			return
		}
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") || strings.TrimPrefix(auth, "Bearer ") != token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
