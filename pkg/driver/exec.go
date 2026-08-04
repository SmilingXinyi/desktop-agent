package driver

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"
)

const (
	defaultExecTimeout = 30 * time.Second
	maxExecTimeout     = 10 * time.Minute
	maxExecOutputBytes = 1 << 20 // 1 MiB per stream
)

// ExecOptions describes a command to run on the agent host.
// Provide exactly one of Command (argv form) or Shell (shell string form).
type ExecOptions struct {
	// Command is the executable name or path (argv[0]).
	Command string `json:"command,omitempty"`
	// Args are arguments for Command (ignored when Shell is set).
	Args []string `json:"args,omitempty"`
	// Shell runs the string via the platform shell (cmd /C or sh -c).
	Shell string `json:"shell,omitempty"`
	// Dir is an optional working directory.
	Dir string `json:"dir,omitempty"`
	// TimeoutMs caps how long to wait when Detach is false.
	// 0 means default (30s). Ignored when Detach is true.
	TimeoutMs int `json:"timeout_ms,omitempty"`
	// Detach starts the process and returns without waiting (useful for shutdown).
	Detach bool `json:"detach,omitempty"`
}

// ExecResult is the outcome of Exec.
type ExecResult struct {
	OK       bool   `json:"ok"`
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout,omitempty"`
	Stderr   string `json:"stderr,omitempty"`
	TimedOut bool   `json:"timed_out,omitempty"`
	Detached bool   `json:"detached,omitempty"`
	PID      int    `json:"pid,omitempty"`
}

// Validate ensures Command or Shell is set (exactly one).
func (o ExecOptions) Validate() error {
	hasCmd := o.Command != ""
	hasShell := o.Shell != ""
	switch {
	case !hasCmd && !hasShell:
		return fmt.Errorf("%w: exec requires command or shell", ErrInvalidArgument)
	case hasCmd && hasShell:
		return fmt.Errorf("%w: exec accepts only one of command or shell", ErrInvalidArgument)
	case o.TimeoutMs < 0:
		return fmt.Errorf("%w: timeout_ms must be >= 0", ErrInvalidArgument)
	}
	return nil
}

// runExec executes opts on the local machine. Works without CGO.
func runExec(ctx context.Context, opts ExecOptions) (ExecResult, error) {
	if err := opts.Validate(); err != nil {
		return ExecResult{}, err
	}

	cmd, err := buildExecCmd(opts)
	if err != nil {
		return ExecResult{}, err
	}
	if opts.Dir != "" {
		cmd.Dir = opts.Dir
	}
	prepareExecCmd(cmd)

	if opts.Detach {
		if err := cmd.Start(); err != nil {
			return ExecResult{}, fmt.Errorf("driver: exec start: %w", err)
		}
		pid := 0
		if cmd.Process != nil {
			pid = cmd.Process.Pid
		}
		// Reap in background so the process can exit without becoming a zombie.
		go func() { _ = cmd.Wait() }()
		return ExecResult{OK: true, Detached: true, PID: pid, ExitCode: -1}, nil
	}

	timeout := defaultExecTimeout
	if opts.TimeoutMs > 0 {
		timeout = time.Duration(opts.TimeoutMs) * time.Millisecond
		if timeout > maxExecTimeout {
			timeout = maxExecTimeout
		}
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd = withContext(cmd, runCtx)

	var stdout, stderr limitedBuffer
	stdout.limit = maxExecOutputBytes
	stderr.limit = maxExecOutputBytes
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err = cmd.Run()
	res := ExecResult{
		OK:     true,
		Stdout: stdout.String(),
		Stderr: stderr.String(),
	}
	if cmd.Process != nil {
		res.PID = cmd.Process.Pid
	}
	if runCtx.Err() != nil && (errors.Is(runCtx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded)) {
		res.TimedOut = true
		res.ExitCode = -1
		res.OK = false
		return res, nil
	}
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			res.ExitCode = ee.ExitCode()
			res.OK = false
			return res, nil
		}
		return ExecResult{}, fmt.Errorf("driver: exec: %w", err)
	}
	res.ExitCode = 0
	return res, nil
}

func buildExecCmd(opts ExecOptions) (*exec.Cmd, error) {
	if opts.Shell != "" {
		return shellCommand(opts.Shell), nil
	}
	return exec.Command(opts.Command, opts.Args...), nil
}

// withContext rebinds an already-configured Cmd to ctx for cancellation.
func withContext(cmd *exec.Cmd, ctx context.Context) *exec.Cmd {
	out := exec.CommandContext(ctx, cmd.Path, cmd.Args[1:]...)
	out.Dir = cmd.Dir
	out.Env = cmd.Env
	out.Stdout = cmd.Stdout
	out.Stderr = cmd.Stderr
	out.Stdin = cmd.Stdin
	out.SysProcAttr = cmd.SysProcAttr
	return out
}

// limitedBuffer captures output up to limit bytes.
type limitedBuffer struct {
	buf   bytes.Buffer
	limit int
	trunc bool
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	remain := b.limit - b.buf.Len()
	if remain <= 0 {
		b.trunc = true
		return len(p), nil
	}
	if len(p) > remain {
		_, _ = b.buf.Write(p[:remain])
		b.trunc = true
		return len(p), nil
	}
	return b.buf.Write(p)
}

func (b *limitedBuffer) String() string {
	s := b.buf.String()
	if b.trunc {
		return s + "\n...[truncated]..."
	}
	return s
}
