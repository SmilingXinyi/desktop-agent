// Package ws provides WebSocket realtime control and screen streaming.
package ws

import (
	"bytes"
	"context"
	"encoding/json"
	"image/jpeg"
	"image/png"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/SmilingXinyi/desktop-agent/config"
	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// Server upgrades HTTP connections to WebSocket control channels.
type Server struct {
	cfg config.Config
	drv driver.Driver
}

// New creates a WebSocket server.
func New(cfg config.Config, drv driver.Driver) *Server {
	return &Server{cfg: cfg, drv: drv}
}

// Path returns the configured WS path.
func (s *Server) Path() string { return s.cfg.Server.WSPath }

// Handler upgrades and serves one client connection.
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(s.serveWS)
}

type inbound struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type outbound struct {
	Type  string `json:"type"`
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

func (s *Server) serveWS(w http.ResponseWriter, r *http.Request) {
	if token := s.cfg.Security.Token; token != "" {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") || strings.TrimPrefix(auth, "Bearer ") != token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	var writeMu sync.Mutex
	writeJSON := func(v any) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		return conn.WriteJSON(v)
	}
	writeBinary := func(b []byte) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		return conn.WriteMessage(websocket.BinaryMessage, b)
	}

	streamCancel := func() {}
	defer streamCancel()

	for {
		_, payload, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var msg inbound
		if err := json.Unmarshal(payload, &msg); err != nil {
			_ = writeJSON(outbound{Type: "error", Error: "invalid json"})
			continue
		}
		switch msg.Type {
		case "ping":
			_ = writeJSON(outbound{Type: "pong", OK: true})
		case "list_windows":
			list, err := s.drv.ListWindows(ctx)
			if err != nil {
				_ = writeJSON(outbound{Type: "list_windows", Error: err.Error()})
				continue
			}
			_ = writeJSON(outbound{Type: "list_windows", OK: true, Data: list})
		case "mouse_move":
			var body struct {
				X      int  `json:"x"`
				Y      int  `json:"y"`
				Smooth bool `json:"smooth"`
			}
			if err := json.Unmarshal(msg.Data, &body); err != nil {
				_ = writeJSON(outbound{Type: "mouse_move", Error: err.Error()})
				continue
			}
			err := s.drv.MouseMove(ctx, body.X, body.Y, body.Smooth)
			_ = writeResult(writeJSON, "mouse_move", err)
		case "mouse_click":
			var body struct {
				Button string `json:"button"`
				Double bool   `json:"double"`
			}
			if err := json.Unmarshal(msg.Data, &body); err != nil {
				_ = writeJSON(outbound{Type: "mouse_click", Error: err.Error()})
				continue
			}
			btn := driver.MouseButton(body.Button)
			if btn == "" {
				btn = driver.MouseLeft
			}
			err := s.drv.MouseClick(ctx, btn, body.Double)
			_ = writeResult(writeJSON, "mouse_click", err)
		case "mouse_drag":
			var body struct {
				FromX  int    `json:"from_x"`
				FromY  int    `json:"from_y"`
				ToX    int    `json:"to_x"`
				ToY    int    `json:"to_y"`
				Button string `json:"button"`
			}
			if err := json.Unmarshal(msg.Data, &body); err != nil {
				_ = writeJSON(outbound{Type: "mouse_drag", Error: err.Error()})
				continue
			}
			btn := driver.MouseButton(body.Button)
			if btn == "" {
				btn = driver.MouseLeft
			}
			err := s.drv.MouseDrag(ctx, body.FromX, body.FromY, body.ToX, body.ToY, btn)
			_ = writeResult(writeJSON, "mouse_drag", err)
		case "key_tap":
			var body struct {
				Key       string   `json:"key"`
				Modifiers []string `json:"modifiers"`
			}
			if err := json.Unmarshal(msg.Data, &body); err != nil {
				_ = writeJSON(outbound{Type: "key_tap", Error: err.Error()})
				continue
			}
			err := s.drv.KeyTap(ctx, body.Key, body.Modifiers...)
			_ = writeResult(writeJSON, "key_tap", err)
		case "key_shortcut", "fire_shortcut":
			var body struct {
				Keys  string `json:"keys"`
				Chord string `json:"chord"`
			}
			if err := json.Unmarshal(msg.Data, &body); err != nil {
				_ = writeJSON(outbound{Type: "key_shortcut", Error: err.Error()})
				continue
			}
			chord := body.Keys
			if chord == "" {
				chord = body.Chord
			}
			key, mods, err := driver.ParseShortcut(chord)
			if err != nil {
				_ = writeJSON(outbound{Type: "key_shortcut", Error: err.Error()})
				continue
			}
			err = s.drv.KeyTap(ctx, key, mods...)
			if err != nil {
				_ = writeResult(writeJSON, "key_shortcut", err)
				continue
			}
			_ = writeJSON(outbound{
				Type: "key_shortcut",
				OK:   true,
				Data: map[string]any{"keys": chord, "key": key, "modifiers": mods},
			})
		case "open_app":
			var body driver.OpenAppOptions
			if err := json.Unmarshal(msg.Data, &body); err != nil {
				_ = writeJSON(outbound{Type: "open_app", Error: err.Error()})
				continue
			}
			err := s.drv.OpenApp(ctx, body)
			if err != nil {
				_ = writeResult(writeJSON, "open_app", err)
				continue
			}
			_ = writeJSON(outbound{
				Type: "open_app",
				OK:   true,
				Data: map[string]any{"target": body.Target()},
			})
		case "exec", "system_exec":
			var body driver.ExecOptions
			if err := json.Unmarshal(msg.Data, &body); err != nil {
				_ = writeJSON(outbound{Type: "exec", Error: err.Error()})
				continue
			}
			res, err := s.drv.Exec(ctx, body)
			if err != nil {
				_ = writeResult(writeJSON, "exec", err)
				continue
			}
			_ = writeJSON(outbound{Type: "exec", OK: res.OK, Data: res})
		case "start_stream":
			streamCancel()
			var body struct {
				Mode          string `json:"mode"`
				DisplayIndex  int    `json:"display_index"`
				Format        string `json:"format"`
				Quality       int    `json:"quality"`
				IncludeCursor bool   `json:"include_cursor"`
			}
			_ = json.Unmarshal(msg.Data, &body)
			if body.Mode == "" {
				body.Mode = "display"
			}
			if body.Format == "" {
				body.Format = s.cfg.Capture.DefaultFormat
			}
			if body.Quality <= 0 {
				body.Quality = s.cfg.Capture.JPEGQuality
			}
			streamCtx, cancelStream := context.WithCancel(ctx)
			streamCancel = cancelStream
			go s.streamFrames(streamCtx, writeJSON, writeBinary, body.DisplayIndex, body.Format, body.Quality, body.IncludeCursor)
			_ = writeJSON(outbound{Type: "start_stream", OK: true})
		case "stop_stream":
			streamCancel()
			streamCancel = func() {}
			_ = writeJSON(outbound{Type: "stop_stream", OK: true})
		default:
			_ = writeJSON(outbound{Type: msg.Type, Error: "unknown type"})
		}
	}
}

func writeResult(writeJSON func(any) error, typ string, err error) error {
	if err != nil {
		return writeJSON(outbound{Type: typ, Error: err.Error()})
	}
	return writeJSON(outbound{Type: typ, OK: true})
}

func (s *Server) streamFrames(
	ctx context.Context,
	writeJSON func(any) error,
	writeBinary func([]byte) error,
	displayIndex int,
	format string,
	quality int,
	includeCursor bool,
) {
	ticker := time.NewTicker(s.cfg.Capture.StreamInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			img, err := s.drv.CaptureDisplay(ctx, displayIndex, driver.CaptureOptions{IncludeCursor: includeCursor})
			if err != nil {
				_ = writeJSON(outbound{Type: "frame", Error: err.Error()})
				return
			}
			var buf bytes.Buffer
			mime := "image/png"
			switch strings.ToLower(format) {
			case "jpg", "jpeg":
				mime = "image/jpeg"
				if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
					continue
				}
			default:
				if err := png.Encode(&buf, img); err != nil {
					continue
				}
			}
			_ = writeJSON(outbound{
				Type: "frame",
				OK:   true,
				Data: map[string]any{
					"mime": mime,
					"size": buf.Len(),
				},
			})
			_ = writeBinary(buf.Bytes())
		}
	}
}
