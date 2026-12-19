//go:build linux && cgo

package driver

/*
#cgo LDFLAGS: -lX11 -lXfixes
#include <X11/Xlib.h>
#include <X11/extensions/Xfixes.h>
#include <stdlib.h>

typedef struct {
	int width;
	int height;
	int hotX;
	int hotY;
	unsigned long* pixels;
} DALinuxCursor;

static int daCopyLinuxCursor(DALinuxCursor* out) {
	Display* dpy = XOpenDisplay(NULL);
	if (dpy == NULL) {
		return 0;
	}
	XFixesCursorImage* img = XFixesGetCursorImage(dpy);
	if (img == NULL) {
		XCloseDisplay(dpy);
		return 0;
	}
	int n = (int)img->width * (int)img->height;
	unsigned long* pixels = NULL;
	if (n > 0) {
		pixels = (unsigned long*)malloc(sizeof(unsigned long) * (size_t)n);
		if (pixels == NULL) {
			XFree(img);
			XCloseDisplay(dpy);
			return 0;
		}
		for (int i = 0; i < n; i++) {
			pixels[i] = img->pixels[i];
		}
	}
	out->width = (int)img->width;
	out->height = (int)img->height;
	out->hotX = (int)img->xhot;
	out->hotY = (int)img->yhot;
	out->pixels = pixels;
	XFree(img);
	XCloseDisplay(dpy);
	return 1;
}
*/
import "C"

import (
	"fmt"
	"image"
	"unsafe"
)

func currentCursorSprite() (CursorSprite, error) {
	var raw C.DALinuxCursor
	if C.daCopyLinuxCursor(&raw) == 0 {
		return CursorSprite{}, fmt.Errorf("driver: XFixes cursor image unavailable")
	}
	if raw.pixels != nil {
		defer C.free(unsafe.Pointer(raw.pixels))
	}
	w, h := int(raw.width), int(raw.height)
	if w <= 0 || h <= 0 || raw.pixels == nil {
		return CursorSprite{}, fmt.Errorf("driver: empty cursor bitmap")
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	pix := unsafe.Slice((*C.ulong)(unsafe.Pointer(raw.pixels)), w*h)
	for i, p := range pix {
		v := uint32(p)
		img.Pix[i*4+0] = byte(v >> 16)
		img.Pix[i*4+1] = byte(v >> 8)
		img.Pix[i*4+2] = byte(v)
		img.Pix[i*4+3] = byte(v >> 24)
	}
	return CursorSprite{
		Image: img,
		HotX:  int(raw.hotX),
		HotY:  int(raw.hotY),
		Scale: 1,
	}, nil
}
