//go:build darwin && !cgo

package permission

import "runtime"

func platformCheck() Report {
	// Without CGO we cannot probe TCC; surface guidance only.
	items := []Status{
		{
			Name:        "accessibility",
			Granted:     false,
			Required:    true,
			Guidance:    "Build with CGO or grant Accessibility, then re-check with a native binary.",
			PlatformTip: "System Settings → Privacy & Security → Accessibility",
		},
		{
			Name:        "screen_recording",
			Granted:     false,
			Required:    true,
			Guidance:    "Build with CGO or grant Screen Recording, then re-check with a native binary.",
			PlatformTip: "System Settings → Privacy & Security → Screen Recording",
		},
	}
	return Report{Platform: runtime.GOOS, OK: false, Items: items}
}
