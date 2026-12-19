package mcp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"strings"
	"testing"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver/fake"
	"github.com/SmilingXinyi/desktop-agent/pkg/pointer"
	mcpserver "github.com/SmilingXinyi/desktop-agent/pkg/server/mcp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCPToolsWithFakeDriver(t *testing.T) {
	drv := &fake.Driver{
		PlatformName: "fake",
		Windows:      fake.SampleWindows(),
		CursorX:      10,
		CursorY:      20,
	}
	srv := mcpserver.New(drv)

	ctx := context.Background()
	t1, t2 := mcp.NewInMemoryTransports()
	serverSession, err := srv.MCP().Connect(ctx, t1, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	defer serverSession.Close()

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "v0.0.1"}, nil)
	cs, err := client.Connect(ctx, t2, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	defer cs.Close()

	tools, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	wantTools := map[string]bool{
		"list_windows": true, "get_window": true, "focus_window": true,
		"lock_window": true, "unlock_window": true, "locked_window": true,
		"list_displays": true, "screen_scale": true, "capture_screen": true,
		"mouse_position": true, "mouse_move": true, "mouse_click": true,
		"mouse_drag": true, "mouse_scroll": true,
		"click_image": true, "move_image": true, "drag_image": true,
		"key_tap": true, "fire_shortcut": true, "type_text": true,
		"open_app": true, "exec_command": true,
		"uia_list_windows": true, "uia_dump": true, "uia_find": true,
		"uia_invoke": true, "uia_set_value": true, "uia_element_at": true,
	}
	if len(tools.Tools) != len(wantTools) {
		t.Fatalf("tool count=%d want %d", len(tools.Tools), len(wantTools))
	}
	for _, tool := range tools.Tools {
		if !wantTools[tool.Name] {
			t.Fatalf("unexpected tool %q", tool.Name)
		}
	}

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "list_windows",
		Arguments: map[string]any{"contains": "edit"},
	})
	if err != nil {
		t.Fatalf("list_windows: %v", err)
	}
	if res.IsError {
		t.Fatalf("list_windows isError: %+v", res)
	}
	var listed struct {
		Count   int             `json:"count"`
		Windows []driver.Window `json:"windows"`
	}
	mustUnmarshalStructured(t, res, &listed)
	if listed.Count != 1 || listed.Windows[0].ID != "win:1" {
		t.Fatalf("list_windows unexpected: %+v", listed)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "focus_window",
		Arguments: map[string]any{"id": "win:1"},
	})
	if err != nil || res.IsError {
		t.Fatalf("focus_window: err=%v res=%+v", err, res)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "lock_window",
		Arguments: map[string]any{"id": "win:1"},
	})
	if err != nil || res.IsError {
		t.Fatalf("lock_window: err=%v res=%+v", err, res)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{Name: "locked_window"})
	if err != nil || res.IsError {
		t.Fatalf("locked_window: err=%v res=%+v", err, res)
	}
	var locked driver.Window
	mustUnmarshalStructured(t, res, &locked)
	if locked.ID != "win:1" {
		t.Fatalf("locked id=%s", locked.ID)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "mouse_move",
		Arguments: map[string]any{"x": 100, "y": 200},
	})
	if err != nil || res.IsError {
		t.Fatalf("mouse_move: err=%v res=%+v", err, res)
	}
	res, err = cs.CallTool(ctx, &mcp.CallToolParams{Name: "mouse_position"})
	if err != nil || res.IsError {
		t.Fatalf("mouse_position: err=%v res=%+v", err, res)
	}
	var pos struct {
		X int `json:"x"`
		Y int `json:"y"`
	}
	mustUnmarshalStructured(t, res, &pos)
	if pos.X != 100 || pos.Y != 200 {
		t.Fatalf("mouse_position=%+v", pos)
	}
	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "mouse_move",
		Arguments: map[string]any{"x": 110, "y": 210, "smooth": true},
	})
	if err != nil || res.IsError {
		t.Fatalf("mouse_move smooth: err=%v res=%+v", err, res)
	}
	if len(drv.Moves) < 2 || !drv.Moves[len(drv.Moves)-1].Smooth {
		t.Fatalf("moves=%v", drv.Moves)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "type_text",
		Arguments: map[string]any{"text": "hello"},
	})
	if err != nil || res.IsError {
		t.Fatalf("type_text: err=%v res=%+v", err, res)
	}
	if len(drv.Typed) != 1 || drv.Typed[0] != "hello" {
		t.Fatalf("typed=%v", drv.Typed)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "fire_shortcut",
		Arguments: map[string]any{"keys": "ctrl+shift+s"},
	})
	if err != nil || res.IsError {
		t.Fatalf("fire_shortcut: err=%v res=%+v", err, res)
	}
	var shortcut struct {
		OK        bool     `json:"ok"`
		Keys      string   `json:"keys"`
		Key       string   `json:"key"`
		Modifiers []string `json:"modifiers"`
	}
	mustUnmarshalStructured(t, res, &shortcut)
	if !shortcut.OK || shortcut.Key != "s" || len(shortcut.Modifiers) != 2 {
		t.Fatalf("fire_shortcut structured=%+v tapped=%v", shortcut, drv.Tapped)
	}
	if len(drv.Tapped) == 0 || drv.Tapped[len(drv.Tapped)-1] != "s+ctrl+shift" {
		t.Fatalf("tapped=%v", drv.Tapped)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "open_app",
		Arguments: map[string]any{"name": "notepad"},
	})
	if err != nil || res.IsError {
		t.Fatalf("open_app: err=%v res=%+v", err, res)
	}
	var opened struct {
		OK     bool   `json:"ok"`
		Target string `json:"target"`
	}
	mustUnmarshalStructured(t, res, &opened)
	if !opened.OK || opened.Target != "notepad" {
		t.Fatalf("open_app=%+v opened=%v", opened, drv.Opened)
	}
	if len(drv.Opened) != 1 || drv.Opened[0].Name != "notepad" {
		t.Fatalf("opened=%v", drv.Opened)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "exec_command",
		Arguments: map[string]any{"command": "shutdown", "args": []string{"/s", "/t", "0"}, "detach": true},
	})
	if err != nil || res.IsError {
		t.Fatalf("exec_command: err=%v res=%+v", err, res)
	}
	if len(drv.Execs) != 1 || !drv.Execs[0].Detach || drv.Execs[0].Command != "shutdown" {
		t.Fatalf("execs=%v", drv.Execs)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "capture_screen",
		Arguments: map[string]any{"mode": "display", "display_index": 0},
	})
	if err != nil || res.IsError {
		t.Fatalf("capture_screen: err=%v res=%+v", err, res)
	}
	if res.StructuredContent != nil {
		t.Fatalf("capture_screen must omit structuredContent for image client compat, got %v", res.StructuredContent)
	}
	foundImage, foundText := false, false
	for _, c := range res.Content {
		switch v := c.(type) {
		case *mcp.ImageContent:
			foundImage = true
			if v.MIMEType != "image/png" || len(v.Data) == 0 {
				t.Fatalf("bad image content: mime=%s len=%d", v.MIMEType, len(v.Data))
			}
		case *mcp.TextContent:
			foundText = true
			if v.Text == "" {
				t.Fatal("empty text content")
			}
		}
	}
	if !foundImage {
		t.Fatal("capture_screen missing ImageContent")
	}
	if !foundText {
		t.Fatal("capture_screen missing TextContent")
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "get_window",
		Arguments: map[string]any{"id": "missing"},
	})
	if err != nil {
		t.Fatalf("get_window missing: %v", err)
	}
	if !res.IsError {
		t.Fatal("expected IsError for missing window")
	}
}

func TestMCPClickImageUsesCaptureFrame(t *testing.T) {
	drv := &fake.Driver{
		ImageScale: 2,
		Displays: []driver.Display{{
			Index:   0,
			Bounds:  driver.Rect{X: 100, Y: 50, Width: 200, Height: 100},
			Primary: true,
		}},
	}
	srv := mcpserver.New(drv)
	ctx := context.Background()
	t1, t2 := mcp.NewInMemoryTransports()
	serverSession, err := srv.MCP().Connect(ctx, t1, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer serverSession.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "v0.0.1"}, nil)
	cs, err := client.Connect(ctx, t2, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "capture_screen",
		Arguments: map[string]any{"mode": "display"},
	})
	if err != nil || res.IsError {
		t.Fatalf("capture: err=%v res=%+v", err, res)
	}
	foundFrame := false
	for _, c := range res.Content {
		tc, ok := c.(*mcp.TextContent)
		if ok && strings.Contains(tc.Text, "frame image=400x200 screen=200x100 origin=100,50") {
			foundFrame = true
		}
	}
	if !foundFrame {
		t.Fatalf("capture text missing frame: %+v", res.Content)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "click_image",
		Arguments: map[string]any{"x": 200, "y": 100, "button": "right"},
	})
	if err != nil || res.IsError {
		t.Fatalf("click_image: err=%v res=%+v", err, res)
	}
	var clicked pointer.PointResult
	mustUnmarshalStructured(t, res, &clicked)
	if clicked.ScreenX != 200 || clicked.ScreenY != 100 || drv.CursorX != 200 || drv.CursorY != 100 {
		t.Fatalf("clicked=%+v cursor=%d,%d", clicked, drv.CursorX, drv.CursorY)
	}
	if len(drv.Clicks) != 1 || drv.Clicks[0].Button != driver.MouseRight {
		t.Fatalf("clicks=%v", drv.Clicks)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{Name: "click_image", Arguments: map[string]any{"x": 1, "y": 1}})
	// A second click still has a frame; missing frame is a fresh server.
	if err != nil || res.IsError {
		t.Fatalf("second click: err=%v res=%+v", err, res)
	}

	fresh := mcpserver.New(&fake.Driver{})
	a, b := mcp.NewInMemoryTransports()
	ss, err := fresh.MCP().Connect(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	cs2, err := client.Connect(ctx, b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs2.Close()
	res, err = cs2.CallTool(ctx, &mcp.CallToolParams{Name: "click_image", Arguments: map[string]any{"x": 1, "y": 1}})
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError {
		t.Fatal("expected error when no capture frame is stored")
	}
}

func TestMCPUIATools(t *testing.T) {
	drv := &fake.Driver{
		UIAWindowsOut: []driver.UIAWindow{{HWND: 0x40128, Title: "迅雷", Process: "Thunder"}},
		UIAElementOut: driver.UIAElement{
			Name: "\uE65F 新建任务", ControlType: "Button", Patterns: []string{"Invoke"},
			Path: []int{0, 2}, RuntimeID: []int32{42, 7},
		},
	}
	srv := mcpserver.New(drv)
	ctx := context.Background()
	t1, t2 := mcp.NewInMemoryTransports()
	serverSession, err := srv.MCP().Connect(ctx, t1, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer serverSession.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "v0.0.1"}, nil)
	cs, err := client.Connect(ctx, t2, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "uia_list_windows",
		Arguments: map[string]any{"process": "thunder", "visible": true},
	})
	if err != nil || res.IsError {
		t.Fatalf("uia_list_windows err=%v res=%+v", err, res)
	}
	var listed struct {
		Count int `json:"count"`
	}
	mustUnmarshalStructured(t, res, &listed)
	if listed.Count != 1 {
		t.Fatalf("count=%d", listed.Count)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "uia_invoke",
		Arguments: map[string]any{"hwnd": 262440, "path": []any{0, 2}, "name": "新建任务"},
	})
	if err != nil || res.IsError {
		t.Fatalf("uia_invoke err=%v res=%+v", err, res)
	}
	if drv.UIALastSelector.HWND != 262440 || len(drv.UIALastSelector.Path) != 2 {
		t.Fatalf("selector %+v", drv.UIALastSelector)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "uia_set_value",
		Arguments: map[string]any{"hwnd": 1, "value": "https://example.com/a.zip"},
	})
	if err != nil || res.IsError {
		t.Fatalf("uia_set_value err=%v res=%+v", err, res)
	}
	if drv.UIALastValue != "https://example.com/a.zip" {
		t.Fatalf("value %q", drv.UIALastValue)
	}

	res, err = cs.CallTool(ctx, &mcp.CallToolParams{
		Name:      "uia_element_at",
		Arguments: map[string]any{"x": 12, "y": 34},
	})
	if err != nil || res.IsError {
		t.Fatalf("uia_element_at err=%v res=%+v", err, res)
	}
	if drv.UIALastX != 12 || drv.UIALastY != 34 {
		t.Fatalf("point %d,%d", drv.UIALastX, drv.UIALastY)
	}
}

func mustUnmarshalStructured(t *testing.T, res *mcp.CallToolResult, dst any) {
	t.Helper()
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatalf("marshal structured: %v", err)
	}
	// StructuredContent may already be json.RawMessage / map; prefer re-marshal of Content text fallback.
	if res.StructuredContent == nil {
		if len(res.Content) == 0 {
			t.Fatal("no structured content")
		}
		tc, ok := res.Content[0].(*mcp.TextContent)
		if !ok {
			t.Fatalf("content[0]=%T", res.Content[0])
		}
		raw = []byte(tc.Text)
	} else {
		switch v := res.StructuredContent.(type) {
		case json.RawMessage:
			raw = v
		case []byte:
			raw = v
		default:
			raw, err = json.Marshal(v)
			if err != nil {
				t.Fatalf("marshal structured value: %v", err)
			}
		}
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		t.Fatalf("unmarshal structured %s: %v", string(raw), err)
	}
}

func TestMCPCaptureIncludeCursor(t *testing.T) {
	drv := &fake.Driver{CursorX: 14, CursorY: 16}
	srv := mcpserver.New(drv)
	ctx := context.Background()
	t1, t2 := mcp.NewInMemoryTransports()
	serverSession, err := srv.MCP().Connect(ctx, t1, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer serverSession.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "v0.0.1"}, nil)
	cs, err := client.Connect(ctx, t2, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()

	plain := captureMCPImage(t, cs, map[string]any{"mode": "display"})
	withCursor := captureMCPImage(t, cs, map[string]any{"mode": "display", "include_cursor": true})
	if plain.At(14, 16) == withCursor.At(14, 16) {
		t.Fatal("include_cursor did not change the cursor pixel")
	}
}

func captureMCPImage(t *testing.T, cs *mcp.ClientSession, args map[string]any) image.Image {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "capture_screen",
		Arguments: args,
	})
	if err != nil || res.IsError {
		t.Fatalf("capture_screen: err=%v res=%+v", err, res)
	}
	for _, c := range res.Content {
		imgContent, ok := c.(*mcp.ImageContent)
		if !ok {
			continue
		}
		img, _, err := image.Decode(bytes.NewReader(imgContent.Data))
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
	t.Fatal("capture_screen missing ImageContent")
	return nil
}
