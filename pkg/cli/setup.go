package cli

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/SmilingXinyi/desktop-agent/pkg/utils/permission"
)

func (a *App) cmdSetup(args []string) int {
	fs := flag.NewFlagSet("setup", flag.ContinueOnError)
	fs.SetOutput(a.opts.Stderr)
	noOpen := fs.Bool("no-open", false, "do not open System Settings privacy panes")
	dir := fs.String("dir", "", "directory containing dta / dta-mcp binaries (default: executable dir)")
	if err := fs.Parse(args); err != nil {
		return ExitUsage
	}

	fmt.Fprintln(a.opts.Stdout, "dta setup")
	fmt.Fprintf(a.opts.Stdout, "  goos=%s\n", runtime.GOOS)

	target := strings.TrimSpace(*dir)
	if target == "" {
		if exe, err := os.Executable(); err == nil {
			target = filepath.Dir(exe)
		} else {
			target, _ = os.Getwd()
		}
	}

	bins := discoverSetupBinaries(target)
	if len(bins) == 0 {
		fmt.Fprintf(a.opts.Stderr, "warning: no dta / dta-mcp binaries found under %s\n", target)
	} else {
		fmt.Fprintln(a.opts.Stdout, "==> clear Gatekeeper quarantine")
		for _, b := range bins {
			_ = os.Chmod(b, 0o755)
			if err := clearQuarantine(b); err != nil {
				fmt.Fprintf(a.opts.Stderr, "  quarantine %s: %v\n", filepath.Base(b), err)
			} else {
				fmt.Fprintf(a.opts.Stdout, "  ok %s\n", filepath.Base(b))
			}
		}
		_ = clearQuarantine(target)
		if runtime.GOOS == "darwin" {
			fmt.Fprintln(a.opts.Stdout, "==> ad-hoc codesign")
			for _, b := range bins {
				if err := adhocSign(b); err != nil {
					fmt.Fprintf(a.opts.Stderr, "  codesign %s: %v\n", filepath.Base(b), err)
				} else {
					fmt.Fprintf(a.opts.Stdout, "  signed %s\n", filepath.Base(b))
				}
			}
		}
	}

	if !*noOpen {
		fmt.Fprintln(a.opts.Stdout, "==> open Privacy & Security panes")
		if err := permission.OpenPrivacyPanes(); err != nil {
			fmt.Fprintf(a.opts.Stderr, "  %v\n", err)
			fmt.Fprintln(a.opts.Stderr, "  open manually: System Settings → Privacy & Security → Accessibility / Screen Recording")
		} else {
			fmt.Fprintln(a.opts.Stdout, "  opened Accessibility + Screen Recording")
			fmt.Fprintln(a.opts.Stdout, "  enable toggles for dta / dta-mcp, then quit and relaunch")
		}
	}

	rep := permission.Check()
	fmt.Fprintf(a.opts.Stdout, "==> permission check platform=%s ok=%v\n", rep.Platform, rep.OK)
	for _, it := range rep.Items {
		fmt.Fprintf(a.opts.Stdout, "  - %s granted=%v required=%v tip=%s\n", it.Name, it.Granted, it.Required, it.PlatformTip)
	}
	if !rep.OK {
		fmt.Fprintln(a.opts.Stdout, "after granting access, re-run: dta setup && dta inspect")
		return ExitUnavailable
	}
	fmt.Fprintln(a.opts.Stdout, "permissions look ready; next: dta inspect")
	return ExitOK
}

func discoverSetupBinaries(dir string) []string {
	var out []string
	for _, name := range []string{
		"dta", "dta-mcp",
		"dta.exe", "dta-mcp.exe",
		"desktop-agent", "desktop-agent-mcp",
		"desktop-agent.exe", "desktop-agent-mcp.exe",
		"agent", "mcp", "agent.exe", "mcp.exe",
	} {
		p := filepath.Join(dir, name)
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			out = append(out, p)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		n := e.Name()
		if strings.HasPrefix(n, "dta-darwin-") || strings.HasPrefix(n, "dta-mcp-darwin-") ||
			strings.HasPrefix(n, "dta-windows-") || strings.HasPrefix(n, "dta-mcp-windows-") ||
			strings.HasPrefix(n, "desktop-agent-darwin-") || strings.HasPrefix(n, "desktop-agent-mcp-darwin-") ||
			strings.HasPrefix(n, "desktop-agent-windows-") || strings.HasPrefix(n, "desktop-agent-mcp-windows-") ||
			strings.HasPrefix(n, "agent-darwin-") || strings.HasPrefix(n, "mcp-darwin-") ||
			strings.HasPrefix(n, "agent-windows-") || strings.HasPrefix(n, "mcp-windows-") {
			out = append(out, filepath.Join(dir, n))
		}
	}
	return out
}

func clearQuarantine(path string) error {
	if runtime.GOOS != "darwin" {
		return nil
	}
	// xattr -dr works for files and directories.
	cmd := exec.Command("xattr", "-dr", "com.apple.quarantine", path)
	cmd.Stdout = nil
	cmd.Stderr = nil
	_ = cmd.Run() // not an error if attribute absent
	return nil
}

func adhocSign(path string) error {
	cmd := exec.Command("codesign", "--force", "--sign", "-", path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
