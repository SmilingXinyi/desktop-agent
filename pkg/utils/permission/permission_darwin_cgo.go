//go:build darwin && cgo

package permission

/*
#cgo LDFLAGS: -framework ApplicationServices -framework CoreGraphics
#include <ApplicationServices/ApplicationServices.h>
#include <CoreGraphics/CoreGraphics.h>
#include <stdbool.h>

static bool desktopAgentAXTrusted(void) {
	return AXIsProcessTrusted();
}

// CGPreflightScreenCaptureAccess is available on macOS 10.15+.
static bool desktopAgentScreenCaptureTrusted(void) {
	return CGPreflightScreenCaptureAccess();
}
*/
import "C"
import "runtime"

func platformCheck() Report {
	ax := bool(C.desktopAgentAXTrusted())
	screen := bool(C.desktopAgentScreenCaptureTrusted())
	items := []Status{
		{
			Name:        "accessibility",
			Granted:     ax,
			Required:    true,
			Guidance:    "Grant Accessibility to this binary for mouse/keyboard control.",
			PlatformTip: "System Settings → Privacy & Security → Accessibility — then re-run inspect/setup",
		},
		{
			Name:        "screen_recording",
			Granted:     screen,
			Required:    true,
			Guidance:    "Grant Screen Recording to capture displays/windows. Quit and relaunch after enabling.",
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
