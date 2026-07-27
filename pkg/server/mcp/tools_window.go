package mcp

import (
	"context"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type listWindowsIn struct {
	Contains string `json:"contains,omitempty" jsonschema:"case-insensitive substring match on title or owner"`
	Title    string `json:"title,omitempty" jsonschema:"exact window title match"`
	Owner    string `json:"owner,omitempty" jsonschema:"exact owner/process name match"`
	PID      int    `json:"pid,omitempty" jsonschema:"process id filter when > 0"`
}

type listWindowsOut struct {
	Count   int             `json:"count" jsonschema:"number of windows returned"`
	Windows []driver.Window `json:"windows" jsonschema:"matched windows"`
}

type windowIDIn struct {
	ID string `json:"id" jsonschema:"window id from list_windows"`
}

type okOut struct {
	OK bool `json:"ok" jsonschema:"true when the operation succeeded"`
}

type lockOut struct {
	OK     bool   `json:"ok" jsonschema:"true when the operation succeeded"`
	Locked string `json:"locked,omitempty" jsonschema:"locked window id"`
}

func (s *Server) registerWindowTools() {
	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "list_windows",
		Description: "List top-level desktop windows on the active backend (local machine, or remote agent if mcp was started with --remote), optionally filtered by contains/title/owner/pid",
	}, s.toolListWindows)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "get_window",
		Description: "Get details for a window by id",
	}, s.toolGetWindow)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "focus_window",
		Description: "Focus / bring a window to the foreground",
	}, s.toolFocusWindow)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "lock_window",
		Description: "Lock subsequent control operations to a window (activate before actions)",
	}, s.toolLockWindow)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "unlock_window",
		Description: "Clear the locked window target",
	}, s.toolUnlockWindow)

	mcp.AddTool(s.server, &mcp.Tool{
		Name:        "locked_window",
		Description: "Return the currently locked window, if any",
	}, s.toolLockedWindow)
}

func (s *Server) toolListWindows(ctx context.Context, _ *mcp.CallToolRequest, in listWindowsIn) (*mcp.CallToolResult, listWindowsOut, error) {
	list, err := s.drv.ListWindows(ctx)
	if err != nil {
		return nil, listWindowsOut{}, err
	}
	list = driver.FilterWindows(list, driver.WindowFilter{
		Contains:   in.Contains,
		TitleExact: in.Title,
		OwnerExact: in.Owner,
		PID:        in.PID,
	})
	return nil, listWindowsOut{Count: len(list), Windows: list}, nil
}

func (s *Server) toolGetWindow(ctx context.Context, _ *mcp.CallToolRequest, in windowIDIn) (*mcp.CallToolResult, driver.Window, error) {
	win, err := s.drv.GetWindow(ctx, driver.WindowID(in.ID))
	if err != nil {
		return nil, driver.Window{}, err
	}
	return nil, *win, nil
}

func (s *Server) toolFocusWindow(ctx context.Context, _ *mcp.CallToolRequest, in windowIDIn) (*mcp.CallToolResult, okOut, error) {
	if err := s.drv.FocusWindow(ctx, driver.WindowID(in.ID)); err != nil {
		return nil, okOut{}, err
	}
	return nil, okOut{OK: true}, nil
}

func (s *Server) toolLockWindow(ctx context.Context, _ *mcp.CallToolRequest, in windowIDIn) (*mcp.CallToolResult, lockOut, error) {
	id := driver.WindowID(in.ID)
	if err := s.drv.LockWindow(ctx, id); err != nil {
		return nil, lockOut{}, err
	}
	return nil, lockOut{OK: true, Locked: string(id)}, nil
}

func (s *Server) toolUnlockWindow(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, okOut, error) {
	if err := s.drv.UnlockWindow(ctx); err != nil {
		return nil, okOut{}, err
	}
	return nil, okOut{OK: true}, nil
}

func (s *Server) toolLockedWindow(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, driver.Window, error) {
	win, err := s.drv.LockedWindow(ctx)
	if err != nil {
		return nil, driver.Window{}, err
	}
	return nil, *win, nil
}
