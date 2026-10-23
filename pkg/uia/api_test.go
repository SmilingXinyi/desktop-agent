package uia

import "testing"

func TestControlTypes(t *testing.T) {
	if ControlButton != 50000 || ControlEdit != 50004 || ControlDocument != 50030 || ControlCustom != 50025 {
		t.Fatalf("control ids button=%d edit=%d document=%d custom=%d", ControlButton, ControlEdit, ControlDocument, ControlCustom)
	}
	if ControlButton.String() != "Button" || ControlEdit.String() != "Edit" || ControlDocument.String() != "Document" {
		t.Fatalf("names %s %s %s", ControlButton, ControlEdit, ControlDocument)
	}
	if got := ControlType(50100).String(); got != "CT(50100)" {
		t.Fatalf("unknown = %s", got)
	}
	if ControlType(0).String() != "" {
		t.Fatal("zero control type")
	}
	ct, err := ParseControlType("ControlType.Button")
	if err != nil || ct != ControlButton {
		t.Fatalf("parse Button: %v %v", ct, err)
	}
	ct, err = ParseControlType("edit")
	if err != nil || ct != ControlEdit {
		t.Fatalf("parse edit: %v %v", ct, err)
	}
	if _, err := ParseControlType("NotAThing"); err == nil {
		t.Fatal("expected error")
	}
	ct, err = ParseControlType("")
	if err != nil || ct != 0 {
		t.Fatalf("empty: %v %v", ct, err)
	}
	if PropName != 30005 || PropControlType != 30003 || PropAutomationID != 30011 || PropClassName != 30012 {
		t.Fatal("property ids")
	}
	if PatternInvoke != 10000 || PatternValue != 10002 {
		t.Fatal("pattern ids")
	}
}

func TestWindowFilterAndFormat(t *testing.T) {
	main := Window{
		HWND:    0x40128,
		Title:   "迅雷",
		Class:   "Chrome_WidgetWin_0",
		PID:     10,
		Process: "Thunder",
		Rect:    Rect{Left: 12, Top: 4, Right: 1012, Bottom: 724},
		Visible: true,
	}
	hidden := Window{HWND: 0x100, Title: "suspension-renderer", Class: "Chrome_WidgetWin_0", Process: "Thunder", Visible: false}
	f := WindowFilter{Class: "chrome_widgetwin", Process: "thunder", Title: "迅雷", VisibleOnly: true}
	if !f.Match(main) || f.Match(hidden) {
		t.Fatalf("match main=%v hidden=%v", f.Match(main), f.Match(hidden))
	}
	if !(WindowFilter{}).Match(hidden) {
		t.Fatal("empty filter matches everything")
	}
	got := main.String()
	want := `hwnd=0x40128 class="Chrome_WidgetWin_0" title="迅雷" pid=10(Thunder) visible=1 rect=L=12 T=4 R=1012 B=724 (1000x720)`
	if got != want {
		t.Fatalf("\n got %s\nwant %s", got, want)
	}
}

func TestParseHWND(t *testing.T) {
	h, err := ParseHWND("0x40128")
	if err != nil || h != 0x40128 {
		t.Fatalf("hex: %v %v", h, err)
	}
	h, err = ParseHWND("262440")
	if err != nil || h != 0x40128 {
		t.Fatalf("dec: %v %v", h, err)
	}
	if _, err := ParseHWND(""); err == nil {
		t.Fatal("empty")
	}
	if _, err := ParseHWND("0"); err == nil {
		t.Fatal("zero")
	}
	if _, err := ParseHWND("nope"); err == nil {
		t.Fatal("junk")
	}
}

func TestBaseProcess(t *testing.T) {
	if got := baseProcess(`C:\Program Files\Thunder Network\Thunder\Program\Thunder.exe`); got != "Thunder" {
		t.Fatalf("win path: %s", got)
	}
	if got := baseProcess(`C:\Thunder.EXE`); got != "Thunder" {
		t.Fatalf("EXE: %s", got)
	}
	if got := baseProcess("thunder"); got != "thunder" {
		t.Fatalf("bare: %s", got)
	}
}

func TestPlanCondition(t *testing.T) {
	// The Xunlei button name is " 新建任务", so the probe used a substring.
	p := planCondition(Condition{Name: "新建任务", ControlType: ControlButton})
	if p.UseTrue || p.Name != "" || p.Control != ControlButton || p.PostName != "新建任务" {
		t.Fatalf("substring+button: %+v", p)
	}
	p = planCondition(Condition{Name: "迅雷", Exact: true})
	if p.UseTrue || p.Name != "迅雷" || p.PostName != "" || p.Control != 0 {
		t.Fatalf("exact name: %+v", p)
	}
	p = planCondition(Condition{})
	if !p.UseTrue {
		t.Fatalf("empty: %+v", p)
	}
	p = planCondition(Condition{Name: "立即下载", Exact: true, ControlType: ControlButton})
	if p.UseTrue || p.Name != "立即下载" || p.PostName != "" || p.Control != ControlButton {
		t.Fatalf("exact name+button: %+v", p)
	}
}

func TestFormatLine(t *testing.T) {
	// 新建任务 button bounds from the reference dump: 550,509 size 96x36.
	line := formatLine(1, elementSnapshot{
		ControlType: "Button",
		Name:        "新建任务",
		Enabled:     true,
		Rect:        Rect{Left: 550, Top: 509, Right: 646, Bottom: 545},
	})
	want := "  Button name=\"新建任务\" aid=\"\" class=\"\" fw=\"\" hwnd=0x0 enabled=1 offscreen=0 focusable=0 rect=L=550 T=509 R=646 B=545 (96x36) value=\"\"\n"
	if line != want {
		t.Fatalf("\n got %q\nwant %q", line, want)
	}
	quoted := formatLine(0, elementSnapshot{ControlType: "Text", Name: "a\"b\n"})
	if want := "Text name=\"a\\\"b\\n\" aid=\"\" class=\"\" fw=\"\" hwnd=0x0 enabled=0 offscreen=0 focusable=0 rect=L=0 T=0 R=0 B=0 (0x0) value=\"\"\n"; quoted != want {
		t.Fatalf("escape\n got %q\nwant %q", quoted, want)
	}
}

func TestDumpSummary(t *testing.T) {
	got := dumpSummary(3, map[string]int{"Edit": 2, "Button": 1})
	want := "# UIA elements: 3; by type: Edit=2, Button=1\n"
	if got != want {
		t.Fatalf("got %q", got)
	}
	got = dumpSummary(0, nil)
	if got != "# UIA elements: 0; by type: \n" {
		t.Fatalf("empty %q", got)
	}
}

func TestDumpNil(t *testing.T) {
	if _, err := Dump(nil, DumpOptions{}); err != ErrReleased {
		t.Fatalf("Dump(nil) = %v", err)
	}
	if _, err := Format(nil); err != ErrReleased {
		t.Fatalf("Format(nil) = %v", err)
	}
}

func TestRect(t *testing.T) {
	r := Rect{Left: 550, Top: 509, Right: 646, Bottom: 545}
	if r.Width() != 96 || r.Height() != 36 {
		t.Fatalf("%d x %d", r.Width(), r.Height())
	}
}
