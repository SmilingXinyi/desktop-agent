//go:build linux

package permission

import "runtime"

func platformCheck() Report {
	items := []Status{
		{
			Name:     "x11_or_wayland",
			Granted:  true,
			Required: true,
			Guidance: "Linux support is best-effort; X11 is preferred over Wayland.",
		},
	}
	return Report{Platform: runtime.GOOS, OK: true, Items: items}
}
