//go:build darwin && cgo

package driver

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework CoreGraphics -framework Foundation
#import <AppKit/AppKit.h>
#import <CoreGraphics/CoreGraphics.h>
#include <math.h>
#include <stdlib.h>
#include <string.h>

typedef struct {
	int width;
	int height;
	int hotX;
	int hotY;
	double scale;
	int hidden;
	unsigned char* rgba;
} DACursorBitmap;

static int daCopyCurrentCursor(DACursorBitmap* out) {
	memset(out, 0, sizeof(*out));
	if (!CGCursorIsVisible()) {
		out->hidden = 1;
		return 1;
	}
	@autoreleasepool {
		NSCursor* cursor = [NSCursor currentSystemCursor];
		if (cursor == nil) {
			cursor = [NSCursor currentCursor];
		}
		if (cursor == nil) {
			cursor = [NSCursor arrowCursor];
		}
		if (cursor == nil) {
			return 0;
		}
		NSImage* image = [cursor image];
		if (image == nil) {
			return 0;
		}
		NSSize size = [image size];
		if (size.width < 1 || size.height < 1) {
			return 0;
		}
		double scale = 1.0;
		NSScreen* screen = [NSScreen mainScreen];
		if (screen != nil && [screen backingScaleFactor] > 0) {
			scale = [screen backingScaleFactor];
		}
		int pw = (int)ceil(size.width * scale);
		int ph = (int)ceil(size.height * scale);
		if (pw < 1 || ph < 1) {
			return 0;
		}
		NSBitmapImageRep* rep = [[NSBitmapImageRep alloc]
			initWithBitmapDataPlanes:NULL
			pixelsWide:pw
			pixelsHigh:ph
			bitsPerSample:8
			samplesPerPixel:4
			hasAlpha:YES
			isPlanar:NO
			colorSpaceName:NSCalibratedRGBColorSpace
			bytesPerRow:pw * 4
			bitsPerPixel:32];
		if (rep == nil) {
			return 0;
		}
		[NSGraphicsContext saveGraphicsState];
		NSGraphicsContext* ctx = [NSGraphicsContext graphicsContextWithBitmapImageRep:rep];
		if (ctx == nil) {
			[NSGraphicsContext restoreGraphicsState];
			return 0;
		}
		[NSGraphicsContext setCurrentContext:ctx];
		[[NSColor clearColor] set];
		NSRectFill(NSMakeRect(0, 0, pw, ph));
		[image drawInRect:NSMakeRect(0, 0, pw, ph)
				 fromRect:NSZeroRect
				operation:NSCompositingOperationCopy
				 fraction:1.0];
		[NSGraphicsContext restoreGraphicsState];

		unsigned char* src = [rep bitmapData];
		if (src == NULL) {
			return 0;
		}
		size_t nbytes = (size_t)pw * (size_t)ph * 4;
		unsigned char* copy = (unsigned char*)malloc(nbytes);
		if (copy == NULL) {
			return 0;
		}
		memcpy(copy, src, nbytes);
		NSPoint hot = [cursor hotSpot];
		out->width = pw;
		out->height = ph;
		out->hotX = (int)llround(hot.x * scale);
		out->hotY = (int)llround(hot.y * scale);
		out->scale = scale;
		out->rgba = copy;
		return 1;
	}
}
*/
import "C"

import (
	"fmt"
	"image"
	"unsafe"
)

func currentCursorSprite() (CursorSprite, error) {
	var raw C.DACursorBitmap
	if C.daCopyCurrentCursor(&raw) == 0 {
		return CursorSprite{}, fmt.Errorf("driver: current cursor image unavailable")
	}
	if raw.hidden != 0 {
		return CursorSprite{Hidden: true}, nil
	}
	if raw.rgba == nil || raw.width <= 0 || raw.height <= 0 {
		return CursorSprite{}, fmt.Errorf("driver: empty cursor bitmap")
	}
	defer C.free(unsafe.Pointer(raw.rgba))

	w, h := int(raw.width), int(raw.height)
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	src := unsafe.Slice((*byte)(unsafe.Pointer(raw.rgba)), w*h*4)
	copy(img.Pix, src)
	scale := float64(raw.scale)
	if scale <= 0 {
		scale = 1
	}
	return CursorSprite{
		Image: img,
		HotX:  int(raw.hotX),
		HotY:  int(raw.hotY),
		Scale: scale,
	}, nil
}
