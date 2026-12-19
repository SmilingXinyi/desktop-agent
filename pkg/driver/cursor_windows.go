//go:build windows && cgo

package driver

import (
	"fmt"
	"image"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	cursorShowing = 0x00000001
	diNormal      = 0x0003
	smCXCursor    = 13
	smCYCursor    = 14
	biRGB         = 0
	dibRGBColors  = 0
)

type cursorInfo struct {
	cbSize      uint32
	flags       uint32
	hCursor     windows.Handle
	ptScreenPos struct{ x, y int32 }
}

type iconInfo struct {
	fIcon    int32
	xHotspot uint32
	yHotspot uint32
	_        uint32
	hbmMask  windows.Handle
	hbmColor windows.Handle
}

type bitmapInfoHeader struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

type bitmapInfo struct {
	header bitmapInfoHeader
	colors [1]uint32
}

type winBitmap struct {
	bmType       int32
	bmWidth      int32
	bmHeight     int32
	bmWidthBytes int32
	bmPlanes     uint16
	bmBitsPixel  uint16
	bmBits       uintptr
}

var (
	gdi32                  = windows.NewLazySystemDLL("gdi32.dll")
	procGetCursorInfo      = user32.NewProc("GetCursorInfo")
	procGetIconInfo        = user32.NewProc("GetIconInfo")
	procDrawIconEx         = user32.NewProc("DrawIconEx")
	procGetSystemMetrics   = user32.NewProc("GetSystemMetrics")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procGetObject          = gdi32.NewProc("GetObjectW")
)

func currentCursorSprite() (CursorSprite, error) {
	var info cursorInfo
	info.cbSize = uint32(unsafe.Sizeof(info))
	r, _, err := procGetCursorInfo.Call(uintptr(unsafe.Pointer(&info)))
	if r == 0 {
		return CursorSprite{}, fmt.Errorf("driver: GetCursorInfo: %w", err)
	}
	if info.flags&cursorShowing == 0 || info.hCursor == 0 {
		return CursorSprite{Hidden: true}, nil
	}

	var icon iconInfo
	r, _, err = procGetIconInfo.Call(uintptr(info.hCursor), uintptr(unsafe.Pointer(&icon)))
	if r == 0 {
		return CursorSprite{}, fmt.Errorf("driver: GetIconInfo: %w", err)
	}
	if icon.hbmMask != 0 {
		defer procDeleteObject.Call(uintptr(icon.hbmMask))
	}
	if icon.hbmColor != 0 {
		defer procDeleteObject.Call(uintptr(icon.hbmColor))
	}

	w, h := cursorBitmapSize(icon)
	if w <= 0 || h <= 0 {
		return CursorSprite{}, fmt.Errorf("driver: empty cursor bitmap")
	}

	img, err := renderCursor(info.hCursor, w, h)
	if err != nil {
		return CursorSprite{}, err
	}
	return CursorSprite{
		Image: img,
		HotX:  int(icon.xHotspot),
		HotY:  int(icon.yHotspot),
		Scale: 1,
	}, nil
}

func cursorBitmapSize(icon iconInfo) (int, int) {
	handle := icon.hbmColor
	if handle == 0 {
		handle = icon.hbmMask
	}
	if handle != 0 {
		var bm winBitmap
		n, _, _ := procGetObject.Call(uintptr(handle), unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm)))
		if n != 0 && bm.bmWidth > 0 && bm.bmHeight > 0 {
			h := int(bm.bmHeight)
			if icon.hbmColor == 0 {
				// Monochrome cursor masks store AND and XOR stacked vertically.
				h /= 2
			}
			if h > 0 {
				return int(bm.bmWidth), h
			}
		}
	}
	cx, _, _ := procGetSystemMetrics.Call(smCXCursor)
	cy, _, _ := procGetSystemMetrics.Call(smCYCursor)
	return int(cx), int(cy)
}

func renderCursor(hCursor windows.Handle, width, height int) (*image.RGBA, error) {
	hdc, _, err := procCreateCompatibleDC.Call(0)
	if hdc == 0 {
		return nil, fmt.Errorf("driver: CreateCompatibleDC: %w", err)
	}
	defer procDeleteDC.Call(hdc)

	var bits unsafe.Pointer
	bi := bitmapInfo{header: bitmapInfoHeader{
		biSize:        uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		biWidth:       int32(width),
		biHeight:      -int32(height), // top-down
		biPlanes:      1,
		biBitCount:    32,
		biCompression: biRGB,
	}}
	hbmp, _, err := procCreateDIBSection.Call(hdc, uintptr(unsafe.Pointer(&bi)), dibRGBColors, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if hbmp == 0 || bits == nil {
		return nil, fmt.Errorf("driver: CreateDIBSection: %w", err)
	}
	defer procDeleteObject.Call(hbmp)

	old, _, _ := procSelectObject.Call(hdc, hbmp)
	if old != 0 {
		defer procSelectObject.Call(hdc, old)
	}

	pix := unsafe.Slice((*byte)(bits), width*height*4)
	for i := range pix {
		pix[i] = 0
	}

	black, err := drawCursorPass(hdc, pix, hCursor, width, height, 0)
	if err != nil {
		return nil, err
	}
	white, err := drawCursorPass(hdc, pix, hCursor, width, height, 255)
	if err != nil {
		return nil, err
	}

	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for i := 0; i < width*height; i++ {
		o := i * 4
		// Reconstruct alpha from the same cursor drawn on black and white.
		diffB := int(white[o+0]) - int(black[o+0])
		diffG := int(white[o+1]) - int(black[o+1])
		diffR := int(white[o+2]) - int(black[o+2])
		diff := (diffB + diffG + diffR) / 3
		a := 255 - diff
		if a < 0 {
			a = 0
		}
		if a > 255 {
			a = 255
		}
		var r8, g, b byte
		if a > 0 {
			r8 = byte(min(255, int(black[o+2])*255/a))
			g = byte(min(255, int(black[o+1])*255/a))
			b = byte(min(255, int(black[o+0])*255/a))
		}
		img.Pix[o+0] = r8
		img.Pix[o+1] = g
		img.Pix[o+2] = b
		img.Pix[o+3] = byte(a)
	}
	return img, nil
}

func drawCursorPass(hdc uintptr, pix []byte, hCursor windows.Handle, width, height int, fill byte) ([]byte, error) {
	for i := 0; i < width*height; i++ {
		o := i * 4
		pix[o+0] = fill
		pix[o+1] = fill
		pix[o+2] = fill
		pix[o+3] = 255
	}
	r, _, err := procDrawIconEx.Call(hdc, 0, 0, uintptr(hCursor), uintptr(width), uintptr(height), 0, 0, diNormal)
	if r == 0 {
		return nil, fmt.Errorf("driver: DrawIconEx: %w", err)
	}
	out := make([]byte, len(pix))
	copy(out, pix)
	return out, nil
}
