//go:build windows

package dpi

import "syscall"

func platformScale() Scale {
	user32 := syscall.NewLazyDLL("user32.dll")
	getDC := user32.NewProc("GetDC")
	releaseDC := user32.NewProc("ReleaseDC")
	gdi32 := syscall.NewLazyDLL("gdi32.dll")
	getDeviceCaps := gdi32.NewProc("GetDeviceCaps")

	hdc, _, _ := getDC.Call(0)
	if hdc == 0 {
		return Scale{Factor: 1}
	}
	defer releaseDC.Call(0, hdc)

	const logpixelsx = 88
	dpi, _, _ := getDeviceCaps.Call(hdc, logpixelsx)
	if dpi == 0 {
		return Scale{Factor: 1}
	}
	return Scale{Factor: float64(dpi) / 96.0}
}
