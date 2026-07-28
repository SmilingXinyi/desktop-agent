//go:build darwin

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
	var cmd *exec.Cmd
	switch {
	case opts.URI != "":
		args := []string{opts.URI}
		if len(opts.Args) > 0 {
			args = append(args, opts.Args...)
		}
		cmd = exec.CommandContext(ctx, "open", args...)
	case opts.Path != "":
		args := []string{opts.Path}
		if len(opts.Args) > 0 {
			args = append(args, append([]string{"--"}, opts.Args...)...)
		}
		cmd = exec.CommandContext(ctx, "open", args...)
	default:
		args := []string{"-a", opts.Name}
		if len(opts.Args) > 0 {
			args = append(args, append([]string{"--"}, opts.Args...)...)
		}
		cmd = exec.CommandContext(ctx, "open", args...)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("driver: open app: %w", err)
	}
	return nil
}
