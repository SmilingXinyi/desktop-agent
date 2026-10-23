// Package uia reads and drives Windows desktop UI through UI Automation.
//
// The Windows implementation is pure Go (no cgo). It enumerates top-level and
// child HWNDs with user32, and walks the UI Automation tree through the
// IUIAutomation COM interfaces in UIAutomationCore. Non-Windows builds, and
// Windows builds that are not amd64, compile to stubs that return
// [ErrUnsupported] from [New]. Window enumeration itself is available on every
// Windows architecture.
//
// A [Client] is bound to the goroutine that created it: New pins that
// goroutine to its OS thread and initializes the multithreaded COM apartment
// (COINIT_MULTITHREADED). UI Automation clients use the MTA so they do not
// need a message pump. Calls still stay on that one goroutine; the package
// does not use UIA from arbitrary threads. Every subsequent call, including
// [Client.Close] and [Element.Release], must happen on that same goroutine.
//
// Chromium and Electron applications only expose a useful tree when the target
// process is started with --force-renderer-accessibility. The calling process
// must run in the interactive user session; session 0 (services, WinRM, and
// many scheduled tasks) cannot see the logged-on desktop.
package uia
