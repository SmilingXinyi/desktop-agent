//go:build windows

package driver

import (
	"context"
	"fmt"
	"os/exec"
	"syscall"
)

func openApp(ctx context.Context, opts OpenAppOptions) error {
	if err := opts.Validate(); err != nil {
		return err
	}
	switch {
	case opts.URI != "":
		return shellOpen(ctx, opts.URI, nil)
	case opts.Path != "":
		cmd := exec.CommandContext(ctx, opts.Path, opts.Args...)
		hideWindow(cmd)
		if err := cmd.Start(); err != nil {
			return fmt.Errorf("driver: open path %q: %w", opts.Path, err)
		}
		return nil
	default:
		return shellOpen(ctx, opts.Name, opts.Args)
	}
}

// shellOpen uses `cmd /c start` so App Paths / associations resolve.
func shellOpen(ctx context.Context, target string, args []string) error {
	// start "" <target> [args...]  — empty title avoids treating the first arg as a window title.
	cmdline := append([]string{"/C", "start", "", target}, args...)
	cmd := exec.CommandContext(ctx, "cmd", cmdline...)
	hideWindow(cmd)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("driver: open %q: %w", target, err)
	}
	return nil
}

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
