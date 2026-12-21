package mcp_test

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver/fake"
	mcpserver "github.com/SmilingXinyi/desktop-agent/pkg/server/mcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestHTTPDefaultAddrBindsAllInterfaces(t *testing.T) {
	if got := mcpserver.HTTPAddr(mcpserver.DefaultHTTPPort); got != "0.0.0.0:8765" {
		t.Fatalf("HTTPAddr = %s", got)
	}
}

func TestHTTPListenListsTools(t *testing.T) {
	drv := &fake.Driver{PlatformName: "fake", Windows: fake.SampleWindows()}
	srv := mcpserver.New(drv)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	httpSrv := &http.Server{Handler: srv.HTTPHandler("")}
	go func() { _ = httpSrv.Serve(ln) }()
	defer httpSrv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "v0.0.1"}, nil)
	cs, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint:             "http://" + ln.Addr().String() + mcpserver.HTTPPath,
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer cs.Close()

	tools, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(tools.Tools) == 0 {
		t.Fatal("expected tools over HTTP MCP")
	}
}

func TestHTTPRequiresBearerToken(t *testing.T) {
	srv := mcpserver.New(&fake.Driver{PlatformName: "fake"})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	httpSrv := &http.Server{Handler: srv.HTTPHandler("secret")}
	go func() { _ = httpSrv.Serve(ln) }()
	defer httpSrv.Close()

	url := "http://" + ln.Addr().String() + mcpserver.HTTPPath
	resp, err := http.Post(url, "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status=%d", resp.StatusCode)
	}

	health, err := http.Get("http://" + ln.Addr().String() + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	defer health.Body.Close()
	if health.StatusCode != http.StatusOK {
		t.Fatalf("health status=%d", health.StatusCode)
	}
}
