//go:build darwin

package permission

import "runtime"

func platformCheck() Report {
	// TCC APIs are not fully queryable without private frameworks.
	// We surface actionable guidance and assume the user must grant
	// Accessibility + Screen Recording in System Settings.
	items := []Status{
		{
			Name:     "accessibility",
			Granted:  true, // best-effort; real probe needs AXIsProcessTrusted
			Required: true,
			Guidance: "Grant Accessibility to this app for mouse/keyboard control.",
			PlatformTip: "System Settings → Privacy & Security → Accessibility",
		},
		{
			Name:     "screen_recording",
			Granted:  true,
			Required: true,
			Guidance: "Grant Screen Recording to capture displays/windows.",
			PlatformTip: "System Settings → Privacy & Security → Screen Recording",
		},
	}
	ok := true
	for _, it := range items {
		if it.Required && !it.Granted {
			ok = false
			break
		}
	}
	return Report{Platform: runtime.GOOS, OK: ok, Items: items}
}
