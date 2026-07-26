//go:build windows

package permission

import (
	"runtime"

	"github.com/SmilingXinyi/desktop-agent/pkg/utils/dpi"
	"golang.org/x/sys/windows"
)

func platformCheck() Report {
	dpi.Enable()
	aware := dpi.Enabled()
	admin := isAdmin()
	items := []Status{
		{
			Name:        "dpi_awareness",
			Granted:     aware,
			Required:    true,
			Guidance:    "Process must be DPI-aware or scale APIs report factor=1 on scaled displays.",
			PlatformTip: "desktop-agent calls SetProcessDpiAwarenessContext(PerMonitorV2) at startup",
		},
		{
			Name:        "administrator",
			Granted:     admin,
			Required:    false,
			Guidance:    "Some elevated target windows may require running as Administrator.",
			PlatformTip: "Right-click → Run as administrator",
		},
	}
	return Report{Platform: runtime.GOOS, OK: aware, Items: items}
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
