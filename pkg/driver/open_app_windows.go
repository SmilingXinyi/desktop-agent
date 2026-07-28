//go:build windows

package driver

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"syscall"
)

func openApp(_ context.Context, opts OpenAppOptions) error {
	if err := opts.Validate(); err != nil {
		return err
	}
	switch {
	case opts.URI != "":
		return shellOpen(opts.URI, "", opts.Args)
	case opts.Path != "":
		// Detach via `start` so the HTTP/request context cannot kill the app.
		// /D sets cwd to the exe directory (many launchers need sibling DLLs/configs).
		dir := filepath.Dir(opts.Path)
		if dir == "." || dir == "" {
			dir = ""
		}
		return shellOpen(opts.Path, dir, opts.Args)
	default:
		return shellOpen(opts.Name, "", opts.Args)
	}
}

// shellOpen uses `cmd /c start` so App Paths / associations resolve and the
// launched process is detached from this agent process.
func shellOpen(target, workDir string, args []string) error {
	cmd := exec.Command("cmd", windowsStartCmdline(target, workDir, args)...)
	hideConsoleWindow(cmd)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("driver: open %q: %w", target, err)
	}
	// Reap the short-lived cmd helper; do not Wait in-line (start returns quickly).
	go func() { _ = cmd.Wait() }()
	return nil
}

func hideConsoleWindow(cmd *exec.Cmd) {
	// Only hide the cmd.exe console helper — start launches the real app visible.
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
