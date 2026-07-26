//go:build windows

package permission

import (
	"runtime"

	"golang.org/x/sys/windows"
)

func platformCheck() Report {
	admin := isAdmin()
	items := []Status{
		{
			Name:     "dpi_awareness",
			Granted:  true,
			Required: false,
			Guidance: "Process should be DPI-aware for accurate coordinates.",
		},
		{
			Name:     "administrator",
			Granted:  admin,
			Required: false,
			Guidance: "Some elevated target windows may require running as Administrator.",
			PlatformTip: "Right-click → Run as administrator",
		},
	}
	return Report{Platform: runtime.GOOS, OK: true, Items: items}
}

func isAdmin() bool {
	var token windows.Token
	proc := windows.CurrentProcess()
	err := windows.OpenProcessToken(proc, windows.TOKEN_QUERY, &token)
	if err != nil {
		return false
	}
	defer token.Close()
	return token.IsElevated()
}
