package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func daemonPaths() (logPath, pidPath string, err error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", err
	}
	dir := filepath.Join(home, ".dta")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	return filepath.Join(dir, "dta-mcp.log"), filepath.Join(dir, "dta-mcp.pid"), nil
}

func startDaemon(args []string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	logPath, pidPath, err := daemonPaths()
	if err != nil {
		return err
	}
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer logFile.Close()

	childArgs := stripDaemonFlags(args)
	cmd := exec.Command(exe, childArgs...)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.Stdin = nil
	cmd.Env = append(os.Environ(), "DTA_MCP_DAEMON_CHILD=1")
	detach(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	if err := os.WriteFile(pidPath, []byte(fmt.Sprintf("%d\n", cmd.Process.Pid)), 0o644); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "dta-mcp daemon pid=%d log=%s\n", cmd.Process.Pid, logPath)
	return nil
}

func stripDaemonFlags(args []string) []string {
	out := make([]string, 0, len(args))
	for _, arg := range args {
		if arg == "--daemon" || arg == "-daemon" || strings.HasPrefix(arg, "--daemon=") {
			continue
		}
		out = append(out, arg)
	}
	return out
}
