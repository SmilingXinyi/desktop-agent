package main

import (
	"fmt"

	mcpserver "github.com/SmilingXinyi/desktop-agent/pkg/server/mcp"
)

// options is the parsed dta-mcp command line.
type options struct {
	remote      string
	token       string
	port        int
	httpMode    bool
	daemon      bool
	daemonChild bool
}

func (o options) httpEnabled() bool {
	return o.httpMode || o.port > 0 || o.daemon || o.daemonChild
}

func (o options) listenPort() int {
	if o.port > 0 {
		return o.port
	}
	return mcpserver.DefaultHTTPPort
}

func (o options) validate() error {
	if o.port < 0 || o.port > 65535 {
		return fmt.Errorf("invalid --port %d", o.port)
	}
	return nil
}
