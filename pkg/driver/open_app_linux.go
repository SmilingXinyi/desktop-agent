//go:build linux

package driver

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
)

func openApp(_ context.Context, opts OpenAppOptions) error {
	if err := opts.Validate(); err != nil {
		return err
	}
	switch {
	case opts.URI != "":
		return startDetached("xdg-open", opts.URI)
	case opts.Path != "":
		if len(opts.Args) == 0 {
			// Prefer association handler for documents; fall back to direct exec.
			if err := startDetached("xdg-open", opts.Path); err == nil {
				return nil
			}
		}
		cmd := exec.Command(opts.Path, opts.Args...)
		cmd.Dir = filepath.Dir(opts.Path)
		if err := startCmd(cmd, opts.Path); err != nil {
			return err
		}
		return nil
	default:
		path, err := exec.LookPath(opts.Name)
		if err != nil {
			// Desktop entry launch as a best-effort fallback.
			if err2 := startDetached("gtk-launch", opts.Name); err2 == nil {
				return nil
			}
			return fmt.Errorf("driver: open app %q: %w", opts.Name, err)
		}
		cmd := exec.Command(path, opts.Args...)
		if err := startCmd(cmd, opts.Name); err != nil {
			return err
		}
		return nil
	}
}

func startDetached(bin string, arg string) error {
	return startCmd(exec.Command(bin, arg), arg)
}

func startCmd(cmd *exec.Cmd, label string) error {
	// Do not use CommandContext: cancelling the HTTP request must not kill the launched app.
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("driver: open %q: %w", label, err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
