package mcp

import (
	"context"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type execIn struct {
	Command   string   `json:"command,omitempty" jsonschema:"executable name/path (mutually exclusive with shell)"`
	Args      []string `json:"args,omitempty" jsonschema:"arguments for command"`
	Shell     string   `json:"shell,omitempty" jsonschema:"shell script string via cmd /C or sh -c (mutually exclusive with command)"`
	Dir       string   `json:"dir,omitempty" jsonschema:"optional working directory"`
	TimeoutMs int      `json:"timeout_ms,omitempty" jsonschema:"wait timeout in ms when detach is false (0=30s default)"`
	Detach    bool     `json:"detach,omitempty" jsonschema:"start without waiting; use for shutdown/reboot"`
}

type execOut struct {
	OK       bool   `json:"ok"`
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout,omitempty"`
	Stderr   string `json:"stderr,omitempty"`
	TimedOut bool   `json:"timed_out,omitempty"`
	Detached bool   `json:"detached,omitempty"`
	PID      int    `json:"pid,omitempty"`
}

func (s *Server) registerSystemTools() {
	mcp.AddTool(s.server, &mcp.Tool{
		Name: "exec_command",
		Description: "Execute a command on the selected backend host (argv or shell). " +
			"Provide exactly one of command or shell. Non-zero exit codes are returned in the result. " +
			"Set detach=true for fire-and-forget actions such as shutdown.",
	}, s.toolExec)
}

func (s *Server) toolExec(ctx context.Context, _ *mcp.CallToolRequest, in execIn) (*mcp.CallToolResult, execOut, error) {
	res, err := s.drv.Exec(ctx, driver.ExecOptions{
		Command:   in.Command,
		Args:      in.Args,
		Shell:     in.Shell,
		Dir:       in.Dir,
		TimeoutMs: in.TimeoutMs,
		Detach:    in.Detach,
	})
	if err != nil {
		return nil, execOut{}, err
	}
	return nil, execOut{
		OK:       res.OK,
		ExitCode: res.ExitCode,
		Stdout:   res.Stdout,
		Stderr:   res.Stderr,
		TimedOut: res.TimedOut,
		Detached: res.Detached,
		PID:      res.PID,
	}, nil
}
