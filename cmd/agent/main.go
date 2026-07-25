package main

import (
	"os"

	"github.com/SmilingXinyi/desktop-agent/pkg/cli"
)

func main() {
	// Allow `agent` with no args / legacy bare flags to show help.
	// Prefer explicit subcommands: serve, windows, screen, mouse, keyboard.
	args := os.Args[1:]
	if len(args) == 0 {
		os.Exit(cli.Execute([]string{"help"}))
	}
	// Backward-compatible: flags without a subcommand imply `serve`.
	if looksLikeServeFlags(args[0]) {
		args = append([]string{"serve"}, args...)
	}
	os.Exit(cli.Execute(args))
}

func looksLikeServeFlags(first string) bool {
	return first == "-config" || first == "--config" ||
		first == "-http" || first == "--http" ||
		first == "-grpc" || first == "--grpc" ||
		first == "-token" || first == "--token"
}
