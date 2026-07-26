//go:build !windows

package dpi

// Enable is a no-op outside Windows.
func Enable() {}

// Awareness is only meaningful on Windows.
func Awareness() string { return "n/a" }

// Enabled is always true outside Windows (no special process flag required).
func Enabled() bool { return true }
