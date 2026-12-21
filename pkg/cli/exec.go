package cli

import (
	"context"
	"flag"
	"fmt"
	"strings"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
)

func (a *App) cmdExec(args []string) int {
	fs := flag.NewFlagSet("exec", flag.ContinueOnError)
	fs.SetOutput(a.opts.Stderr)
	shell := fs.String("shell", "", "run via platform shell (cmd /C or sh -c)")
	dir := fs.String("dir", "", "working directory")
	timeout := fs.Int("timeout-ms", 0, "wait timeout in ms (0 = 30s default)")
	detach := fs.Bool("detach", false, "start without waiting (e.g. shutdown)")
	if err := fs.Parse(args); err != nil {
		return ExitUsage
	}
	rest := fs.Args()

	opts := driver.ExecOptions{
		Shell:     *shell,
		Dir:       *dir,
		TimeoutMs: *timeout,
		Detach:    *detach,
	}
	switch {
	case *shell != "" && len(rest) > 0:
		fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent exec --shell \"...\" OR desktop-agent exec [--detach] [--] <command> [args...]")
		return ExitUsage
	case *shell != "":
		// shell mode
	case len(rest) == 0:
		fmt.Fprintln(a.opts.Stderr, "usage: desktop-agent exec --shell \"...\" OR desktop-agent exec [--detach] [--] <command> [args...]")
		return ExitUsage
	default:
		opts.Command = rest[0]
		if len(rest) > 1 {
			opts.Args = rest[1:]
		}
	}

	return a.withDriver(func(ctx context.Context, drv driver.Driver) error {
		res, err := drv.Exec(ctx, opts)
		if err != nil {
			return err
		}
		if a.opts.JSON {
			return writeJSON(a.opts.Stdout, res)
		}
		if res.Detached {
			fmt.Fprintf(a.opts.Stdout, "detached pid=%d\n", res.PID)
			return nil
		}
		if res.Stdout != "" {
			fmt.Fprint(a.opts.Stdout, res.Stdout)
			if !strings.HasSuffix(res.Stdout, "\n") {
				fmt.Fprintln(a.opts.Stdout)
			}
		}
		if res.Stderr != "" {
			fmt.Fprint(a.opts.Stderr, res.Stderr)
			if !strings.HasSuffix(res.Stderr, "\n") {
				fmt.Fprintln(a.opts.Stderr)
			}
		}
		if res.TimedOut {
			return fmt.Errorf("exec timed out")
		}
		if res.ExitCode != 0 {
			return fmt.Errorf("exit code %d", res.ExitCode)
		}
		return nil
	})
}
