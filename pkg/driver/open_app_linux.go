//go:build linux

package driver

import (
	"context"
	"fmt"
	"os/exec"
)

func openApp(ctx context.Context, opts OpenAppOptions) error {
	if err := opts.Validate(); err != nil {
		return err
	}
	switch {
	case opts.URI != "":
		return start(ctx, "xdg-open", opts.URI)
	case opts.Path != "":
		if len(opts.Args) == 0 {
			// Prefer association handler for documents; fall back to direct exec.
			if err := start(ctx, "xdg-open", opts.Path); err == nil {
				return nil
			}
		}
		cmd := exec.CommandContext(ctx, opts.Path, opts.Args...)
		if err := cmd.Start(); err != nil {
			return fmt.Errorf("driver: open path %q: %w", opts.Path, err)
		}
		return nil
	default:
		path, err := exec.LookPath(opts.Name)
		if err != nil {
			// Desktop entry launch as a best-effort fallback.
			if err2 := start(ctx, "gtk-launch", opts.Name); err2 == nil {
				return nil
			}
			return fmt.Errorf("driver: open app %q: %w", opts.Name, err)
		}
		cmd := exec.CommandContext(ctx, path, opts.Args...)
		if err := cmd.Start(); err != nil {
			return fmt.Errorf("driver: open app %q: %w", opts.Name, err)
		}
		return nil
	}
}

func start(ctx context.Context, bin string, arg string) error {
	cmd := exec.CommandContext(ctx, bin, arg)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("driver: %s %q: %w", bin, arg, err)
	}
	return nil
}
