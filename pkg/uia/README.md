# UI Automation (Windows)

Pure-Go UI Automation client for reading and operating desktop UI. It does not
use cgo, OCR, or screenshots. The COM client is implemented for
`windows/amd64`. Other platforms, and other Windows architectures, still
compile; `New` returns `ErrUnsupported`. Win32 window enumeration
(`FindWindows`, `ChildWindows`, `DescribeWindow`) works on every Windows
architecture.

`pkg/driver` exposes the same operations to `agent` (CLI and HTTP) and to `mcp`.
On windows/amd64 that includes a `CGO_ENABLED=0` build. Other platforms return
`driver.ErrUnsupported` (HTTP 501). The existing `windows list` / `list_windows`
API is unchanged.

## Build the example

From the repository root, on any host:

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o uiadump.exe ./cmd/uiadump
```

Copy `uiadump.exe` to the interactive Windows session and run it there.

## Two requirements that are not optional

1. **Chromium / Electron must be started with `--force-renderer-accessibility`.**
   A normal Xunlei (迅雷) 25.1.13 process exposes about seven unnamed `Pane`
   nodes. With the flag, the same window exposes the button and edit tree
   (Invoke on `新建任务`, Value on the dialog `Edit`). Querying UIA or MSAA
   does not turn the renderer tree on by itself.

2. **Run in the interactive user desktop session.** Session 0 (a Windows
   service, many scheduled tasks, and a typical WinRM session) cannot see that
   desktop. `uiadump` prints a warning when its own session id is 0. Launch it
   from the logged-on user, for example an interactive scheduled task
   (`RunLevel` highest, `LogonType` Interactive) or a local console.

## Library

`Client` is bound to the goroutine that called `New`. That call pins the
goroutine (`runtime.LockOSThread`) and initializes the multithreaded COM
apartment (`CoInitializeEx(COINIT_MULTITHREADED)`). UI Automation clients use
the MTA so they do not need a message pump; calls still stay on that one
goroutine. Use the client and every `Element` it returns only from that
goroutine, then `Release` elements before `Close`.

```go
c, err := uia.New()
defer c.Close()
wins, err := uia.FindWindows(uia.WindowFilter{Process: "thunder", Title: "迅雷", VisibleOnly: true})
el, err := c.FromHandle(wins[0].HWND)
defer el.Release()
text, err := uia.Dump(el, uia.DumpOptions{View: uia.ViewRaw})
btn, err := el.FindFirst(uia.ScopeSubtree, uia.Condition{Name: "新建任务", ControlType: uia.ControlButton})
defer btn.Release()
err = btn.Invoke()
```

`Condition.Name` is a case-sensitive substring unless `Exact` is set. Exact
name and control type become `IUIAutomation::CreatePropertyCondition` (and
`CreateAndCondition` when both are set). A substring is filtered in this
process after `FindAll`, because the base property-condition flags have no
substring match. That is what the Xunlei button needs: its Name is
` 新建任务`, not `新建任务`.

`Condition.Normalize` strips Unicode private-use characters (the icon font)
and trims whitespace on both sides before that comparison. The raw Name is
what `Dump`, `Format`, and the JSON APIs print. Product find/invoke defaults
normalize to true, so `新建任务` matches ` 新建任务` even with `Exact`.
Set `Normalize: false` to compare the raw string.

`ElementFromPoint` takes physical screen pixels. `POINT` is 8 bytes and is
passed in a register on amd64 (x in the low half), not as a pointer. The hit
target is whatever is topmost, including a transparent overlay such as
Xunlei's `suspension-renderer` window. For an unnamed button, prefer
`AtPath` or `FindRuntimeID`. `FindRuntimeID` tries a `RuntimeId` property
condition (`VT_I4|VT_ARRAY`) and walks the requested view if that misses.
`RuntimeID` reads `GetRuntimeId`. `AtPath` / `IndexPath` / `IndexPaths` use
sibling indexes in one view (`raw` or `control`); the two views number
children differently. An empty path is the window element. `Patterns`
reports `Invoke` and `Value`. `Dump` and `Snapshot` clamp depth to 128 and
the element count to 100000 (defaults remain 60 and 20000).

Vtable slots follow `UIAutomationClient.h` from the Windows SDK 7.1, including
`IUnknown`. Later Windows releases add `IUIAutomation2` / `IUIAutomationElement2`
instead of inserting methods into these interfaces. `vtable_test.go` locks the
slot numbers on every OS. `CreatePropertyCondition` passes the 16-byte OLE
`VARIANT` by pointer, which is the amd64 ABI rule for a struct that is not
1, 2, 4, or 8 bytes.

`Dump` prints `rect` as left, top, width, height. `Window.String` prints the
Win32 rectangle as left, top, right, bottom.

## uiadump

```text
uiadump.exe [-class s] [-process s] [-title s] [-visible] [-children]
            [-hwnd 0x40128] [-dump] [-depth 60] [-max 20000] [-view raw|control]
            [-invoke name] [-control Button] [-exact] [-normalize]
            [-path 0/2/1] [-runtime-id 42.7.1] [-at x,y] [-json]
            [-set-name name] [-set-value text]
```

`-normalize` defaults to true. `-path`, `-runtime-id`, and `-at` select an
element directly (icon buttons that have no name). A non-empty `-invoke` then
calls InvokePattern on that element; the name text is ignored. `-at` does not
need a window. `-json` prints the selected element's raw name, patterns, path,
and runtime id.

List Xunlei top-level windows, then dump the main window and invoke the button
that opens the new-task dialog. Set the dialog edit in a second run: the
dialog is its own top-level window.

```bash
uiadump.exe -process thunder -class Chrome_WidgetWin_0
uiadump.exe -process thunder -title 迅雷 -visible -dump
uiadump.exe -process thunder -title 迅雷 -visible -invoke "新建任务" -control Button
uiadump.exe -process thunder -title 新建任务 -visible -set-name "添加多个下载链接" -set-value "https://example.com/a.zip" -control Edit
uiadump.exe -hwnd 0x40128 -path 3/0/0/0/13/0/2/0/2/0 -invoke -
uiadump.exe -at 580,520 -json
```

The same selectors are available from the product entry points:

```bash
agent uia windows --process thunder --visible true --json
agent uia dump --hwnd 0x40128 --view raw --json
agent uia find --process thunder --title 迅雷 --visible true --name 新建任务 --control Button
agent uia invoke --hwnd 0x40128 --path 0/2/1
agent uia set --hwnd 0x301E0 --name "添加多个下载链接" --control Edit --value "https://example.com/a.zip"
agent uia at --x 580 --y 520
```

MCP tools: `uia_list_windows`, `uia_dump`, `uia_find`, `uia_invoke`,
`uia_set_value`, `uia_element_at`. HTTP: `GET /api/v1/uia/windows`,
`POST /api/v1/uia/dump|find|invoke|value|element`.

`-hwnd` accepts `0x` hex or decimal. When `-dump`, `-invoke`, or `-set-value`
matches more than one window, the program prints the matches and exits 2 so
you can rerun with `-hwnd`.
