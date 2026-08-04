//go:build windows

package driver

import (
	"os/exec"
	"syscall"
)

func shellCommand(script string) *exec.Cmd {
	return exec.Command("cmd", "/C", script)
}

func prepareExecCmd(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}
