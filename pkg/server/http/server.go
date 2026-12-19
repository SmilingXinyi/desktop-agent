// Package http exposes Driver capabilities via REST.
package http

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/SmilingXinyi/desktop-agent/config"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/pointer"
	"github.com/SmilingXinyi/desktop-agent/pkg/utils/dpi"
	"github.com/SmilingXinyi/desktop-agent/pkg/utils/permission"
)

// Server is the HTTP API server.
type Server struct {
	cfg    config.Config
	drv    driver.Driver
	mux    *http.ServeMux
	server *http.Server
	// frames remembers the latest successful capture for click-image mapping.
	frames pointer.Session
}

// New creates an HTTP server bound to drv.
func New(cfg config.Config, drv driver.Driver) *Server {
	s := &Server{cfg: cfg, drv: drv, mux: http.NewServeMux()}
	s.routes()
	s.server = &http.Server{
		Addr:              cfg.Server.HTTPAddr,
		Handler:           s.authMiddleware(s.mux),
		ReadHeaderTimeout: 5 * time.Second,
	}
	return s
}

// Handler returns the root handler (useful for tests / WS upgrade mounting).
func (s *Server) Handler() http.Handler {
	return s.server.Handler
}

// Mount registers an additional handler on the internal mux (auth still applies).
func (s *Server) Mount(pattern string, h http.Handler) {
	s.mux.Handle(pattern, h)
}

// Start listens and serves until ctx is cancelled.
func (s *Server) Start(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.cfg.Server.HTTPAddr)
	if err != nil {
		return err
	}
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.server.Serve(ln)
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.server.Shutdown(shutdownCtx)
		err := <-errCh
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/v1/permissions", s.handlePermissions)
	s.mux.HandleFunc("GET /api/v1/windows", s.handleListWindows)
	s.mux.HandleFunc("GET /api/v1/windows/{id}", s.handleGetWindow)
	s.mux.HandleFunc("POST /api/v1/windows/{id}/focus", s.handleFocusWindow)
	s.mux.HandleFunc("POST /api/v1/windows/{id}/lock", s.handleLockWindow)
	s.mux.HandleFunc("POST /api/v1/windows/unlock", s.handleUnlockWindow)
	s.mux.HandleFunc("GET /api/v1/windows/locked", s.handleLockedWindow)
	s.mux.HandleFunc("GET /api/v1/screen/displays", s.handleListDisplays)
	s.mux.HandleFunc("GET /api/v1/screen/scale", s.handleScreenScale)
	s.mux.HandleFunc("POST /api/v1/screen/capture", s.handleCapture)
	s.mux.HandleFunc("GET /api/v1/mouse/position", s.handleMousePosition)
	s.mux.HandleFunc("POST /api/v1/mouse/move", s.handleMouseMove)
	s.mux.HandleFunc("POST /api/v1/mouse/click", s.handleMouseClick)
	s.mux.HandleFunc("POST /api/v1/mouse/click-image", s.handleClickImage)
	s.mux.HandleFunc("POST /api/v1/mouse/move-image", s.handleMoveImage)
	s.mux.HandleFunc("POST /api/v1/mouse/drag", s.handleMouseDrag)
	s.mux.HandleFunc("POST /api/v1/mouse/drag-image", s.handleDragImage)
	s.mux.HandleFunc("POST /api/v1/mouse/scroll", s.handleMouseScroll)
	s.mux.HandleFunc("POST /api/v1/keyboard/tap", s.handleKeyTap)
	s.mux.HandleFunc("POST /api/v1/keyboard/shortcut", s.handleKeyShortcut)
	s.mux.HandleFunc("POST /api/v1/keyboard/type", s.handleTypeText)
	s.mux.HandleFunc("POST /api/v1/apps/open", s.handleOpenApp)
	s.mux.HandleFunc("POST /api/v1/system/exec", s.handleExec)
	s.mux.HandleFunc("GET /api/v1/uia/windows", s.handleUIAWindows)
	s.mux.HandleFunc("POST /api/v1/uia/dump", s.handleUIADump)
	s.mux.HandleFunc("POST /api/v1/uia/find", s.handleUIAFind)
	s.mux.HandleFunc("POST /api/v1/uia/invoke", s.handleUIAInvoke)
	s.mux.HandleFunc("POST /api/v1/uia/value", s.handleUIASetValue)
	s.mux.HandleFunc("POST /api/v1/uia/element", s.handleUIAElementAt)
}

func (s *Server) authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := s.cfg.Security.Token
		if token == "" || r.URL.Path == "/api/health" {
			next.ServeHTTP(w, r)
			return
		}
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") || strings.TrimPrefix(auth, "Bearer ") != token {
			writeErr(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"platform": s.drv.Platform(),
	})
}

func (s *Server) handlePermissions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, permission.Check())
}

func (s *Server) handleListWindows(w http.ResponseWriter, r *http.Request) {
	list, err := s.drv.ListWindows(r.Context())
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	q := r.URL.Query()
	filter := driver.WindowFilter{
		Contains:   q.Get("contains"),
		TitleExact: q.Get("title"),
		OwnerExact: q.Get("owner"),
	}
	if pidStr := q.Get("pid"); pidStr != "" {
		var pid int
		if _, err := fmt.Sscanf(pidStr, "%d", &pid); err == nil {
			filter.PID = pid
		}
	}
	list = driver.FilterWindows(list, filter)
	writeJSON(w, http.StatusOK, map[string]any{
		"count":   len(list),
		"windows": list,
	})
}

func (s *Server) handleGetWindow(w http.ResponseWriter, r *http.Request) {
	id := driver.WindowID(r.PathValue("id"))
	win, err := s.drv.GetWindow(r.Context(), id)
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, win)
}

func (s *Server) handleFocusWindow(w http.ResponseWriter, r *http.Request) {
	id := driver.WindowID(r.PathValue("id"))
	if err := s.drv.FocusWindow(r.Context(), id); err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleLockWindow(w http.ResponseWriter, r *http.Request) {
	id := driver.WindowID(r.PathValue("id"))
	if err := s.drv.LockWindow(r.Context(), id); err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "locked": id})
}

func (s *Server) handleUnlockWindow(w http.ResponseWriter, r *http.Request) {
	if err := s.drv.UnlockWindow(r.Context()); err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleLockedWindow(w http.ResponseWriter, r *http.Request) {
	win, err := s.drv.LockedWindow(r.Context())
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, win)
}

func (s *Server) handleListDisplays(w http.ResponseWriter, r *http.Request) {
	list, err := s.drv.ListDisplays(r.Context())
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	scale := dpi.DefaultInfo()
	writeJSON(w, http.StatusOK, map[string]any{
		"displays": list,
		"scale":    scale,
	})
}

func (s *Server) handleScreenScale(w http.ResponseWriter, r *http.Request) {
	info := dpi.DefaultInfo()
	writeJSON(w, http.StatusOK, map[string]any{
		"factor":    info.Factor,
		"dpi":       info.DPI,
		"coords":    info.Coords,
		"awareness": info.Awareness,
		"dpi_aware": info.Aware,
		"platform":  s.drv.Platform(),
	})
}

type captureBody struct {
	Mode          string          `json:"mode"`
	DisplayIndex  int             `json:"display_index"`
	Rect          *driver.Rect    `json:"rect"`
	WindowID      driver.WindowID `json:"window_id"`
	Format        string          `json:"format"`
	Quality       int             `json:"quality"`
	IncludeCursor bool            `json:"include_cursor"`
}

func (s *Server) handleCapture(w http.ResponseWriter, r *http.Request) {
	var body captureBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if body.Mode == "" {
		body.Mode = "display"
	}
	mode := strings.ToLower(body.Mode)
	screen, err := pointer.ScreenRect(r.Context(), s.drv, mode, body.DisplayIndex, body.Rect, body.WindowID)
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	format := body.Format
	if format == "" {
		format = s.cfg.Capture.DefaultFormat
	}
	quality := body.Quality
	if quality <= 0 {
		quality = s.cfg.Capture.JPEGQuality
	}

	var img image.Image
	opts := driver.CaptureOptions{IncludeCursor: body.IncludeCursor}
	switch mode {
	case "display":
		img, err = s.drv.CaptureDisplay(r.Context(), body.DisplayIndex, opts)
	case "rect":
		img, err = s.drv.CaptureRect(r.Context(), screen.ToImageRect(), opts)
	case "window":
		img, err = s.drv.CaptureWindow(r.Context(), body.WindowID, opts)
	default:
		writeErr(w, http.StatusBadRequest, "mode must be display|rect|window")
		return
	}
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	frame, err := pointer.FrameFromImage(img, screen)
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	s.frames.Store(frame)
	setCaptureHeaders(w.Header(), frame)
	if err := writeImage(w, img, format, quality); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
	}
}

func (s *Server) handleMousePosition(w http.ResponseWriter, r *http.Request) {
	x, y, err := s.drv.CursorPosition(r.Context())
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"x": x, "y": y})
}

type moveBody struct {
	X      int  `json:"x"`
	Y      int  `json:"y"`
	Smooth bool `json:"smooth"`
}

func (s *Server) handleMouseMove(w http.ResponseWriter, r *http.Request) {
	var body moveBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.drv.MouseMove(r.Context(), body.X, body.Y, body.Smooth); err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type clickBody struct {
	Button string `json:"button"`
	Double bool   `json:"double"`
	X      *int   `json:"x"`
	Y      *int   `json:"y"`
}

func (s *Server) handleMouseClick(w http.ResponseWriter, r *http.Request) {
	var body clickBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if body.X != nil && body.Y != nil {
		if err := s.drv.MouseMove(r.Context(), *body.X, *body.Y, false); err != nil {
			writeDriverErr(w, err)
			return
		}
	}
	btn := driver.MouseButton(body.Button)
	if btn == "" {
		btn = driver.MouseLeft
	}
	if err := s.drv.MouseClick(r.Context(), btn, body.Double); err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type dragBody struct {
	FromX  int    `json:"from_x"`
	FromY  int    `json:"from_y"`
	ToX    int    `json:"to_x"`
	ToY    int    `json:"to_y"`
	Button string `json:"button"`
}

func (s *Server) handleMouseDrag(w http.ResponseWriter, r *http.Request) {
	var body dragBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	btn := driver.MouseButton(body.Button)
	if btn == "" {
		btn = driver.MouseLeft
	}
	if err := s.drv.MouseDrag(r.Context(), body.FromX, body.FromY, body.ToX, body.ToY, btn); err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type scrollBody struct {
	DX int `json:"dx"`
	DY int `json:"dy"`
}

func (s *Server) handleMouseScroll(w http.ResponseWriter, r *http.Request) {
	var body scrollBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.drv.MouseScroll(r.Context(), body.DX, body.DY); err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type tapBody struct {
	Key       string   `json:"key"`
	Modifiers []string `json:"modifiers"`
}

func (s *Server) handleKeyTap(w http.ResponseWriter, r *http.Request) {
	var body tapBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.drv.KeyTap(r.Context(), body.Key, body.Modifiers...); err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

type shortcutBody struct {
	Keys  string `json:"keys"`
	Chord string `json:"chord"` // alias of keys
}

func (s *Server) handleKeyShortcut(w http.ResponseWriter, r *http.Request) {
	var body shortcutBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	chord := body.Keys
	if chord == "" {
		chord = body.Chord
	}
	key, mods, err := driver.ParseShortcut(chord)
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	if err := s.drv.KeyTap(r.Context(), key, mods...); err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"key":       key,
		"modifiers": mods,
		"keys":      chord,
	})
}

type typeBody struct {
	Text string `json:"text"`
}

func (s *Server) handleTypeText(w http.ResponseWriter, r *http.Request) {
	var body typeBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.drv.TypeText(r.Context(), body.Text); err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleOpenApp(w http.ResponseWriter, r *http.Request) {
	var body driver.OpenAppOptions
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.drv.OpenApp(r.Context(), body); err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"target": body.Target(),
	})
}

func (s *Server) handleExec(w http.ResponseWriter, r *http.Request) {
	var body driver.ExecOptions
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := s.drv.Exec(r.Context(), body)
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"error": msg})
}

func writeDriverErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, driver.ErrNotFound), errors.Is(err, driver.ErrElementNotFound):
		writeErr(w, http.StatusNotFound, err.Error())
	case errors.Is(err, driver.ErrNotLocked):
		writeErr(w, http.StatusConflict, err.Error())
	case errors.Is(err, driver.ErrInvalidArgument):
		writeErr(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, driver.ErrUnsupported):
		writeErr(w, http.StatusNotImplemented, err.Error())
	default:
		writeErr(w, http.StatusInternalServerError, err.Error())
	}
}

func writeImage(w http.ResponseWriter, img image.Image, format string, quality int) error {
	var buf bytes.Buffer
	switch strings.ToLower(format) {
	case "jpg", "jpeg":
		w.Header().Set("Content-Type", "image/jpeg")
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
			return err
		}
	default:
		w.Header().Set("Content-Type", "image/png")
		if err := png.Encode(&buf, img); err != nil {
			return err
		}
	}
	w.WriteHeader(http.StatusOK)
	_, err := w.Write(buf.Bytes())
	return err
}
