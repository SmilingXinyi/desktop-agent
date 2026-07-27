//go:build darwin

package permission

import (
	"fmt"
	"os/exec"
	"time"
)

func openPrivacyPanes() error {
	type pane struct {
		name string
		urls []string
	}
	panes := []pane{
		{
			name: "Accessibility",
			urls: []string{
				"x-apple.systempreferences:com.apple.settings.PrivacySecurity.extension?Privacy_Accessibility",
				"x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility",
			},
		},
		{
			name: "Screen Recording",
			urls: []string{
				"x-apple.systempreferences:com.apple.settings.PrivacySecurity.extension?Privacy_ScreenCapture",
				"x-apple.systempreferences:com.apple.preference.security?Privacy_ScreenCapture",
			},
		},
	}
	var last error
	for i, p := range panes {
		opened := false
		for _, u := range p.urls {
			if err := exec.Command("open", u).Run(); err == nil {
				opened = true
				break
			} else {
				last = err
			}
		}
		if !opened {
			return fmt.Errorf("permission: open %s settings: %w", p.name, last)
		}
		if i+1 < len(panes) {
			time.Sleep(800 * time.Millisecond)
		}
	}
	return nil
}
