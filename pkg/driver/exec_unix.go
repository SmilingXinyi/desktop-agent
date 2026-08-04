//go:build !windows

package driver

import "os/exec"

func shellCommand(script string) *exec.Cmd {
	return exec.Command("/bin/sh", "-c", script)
}

func prepareExecCmd(cmd *exec.Cmd) {}
