//go:build darwin && cgo

package dpi

/*
#cgo LDFLAGS: -framework CoreGraphics -framework AppKit
#include <CoreGraphics/CoreGraphics.h>

static double mainDisplayScale(void) {
	CGDirectDisplayID id = CGMainDisplayID();
	// Backing scale is typically 2.0 on Retina; CoreGraphics pixel size /
	// point size approximation via display mode.
	size_t pxW = CGDisplayPixelsWide(id);
	CGDisplayModeRef mode = CGDisplayCopyDisplayMode(id);
	if (mode == NULL) {
		return 1.0;
	}
	size_t ptW = CGDisplayModeGetWidth(mode);
	CGDisplayModeRelease(mode);
	if (ptW == 0) {
		return 1.0;
	}
	return (double)pxW / (double)ptW;
}
*/
import "C"

func platformScale() Scale {
	f := float64(C.mainDisplayScale())
	if f <= 0 {
		f = 1
	}
	return Scale{Factor: f}
}
