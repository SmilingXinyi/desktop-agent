package driver

// windowsStartCmdline builds argv for `cmd` to detach-launch a target.
// Result is: /C start "" [/D workDir] target [args...]
// The empty title avoids start treating the first argument as a window title.
func windowsStartCmdline(target, workDir string, args []string) []string {
	cmdline := []string{"/C", "start", ""}
	if workDir != "" {
		cmdline = append(cmdline, "/D", workDir)
	}
	cmdline = append(cmdline, target)
	cmdline = append(cmdline, args...)
	return cmdline
}
