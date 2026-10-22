package http

import (
	"net/http"
	"strconv"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
	"github.com/SmilingXinyi/desktop-agent/pkg/pointer"
)

func setCaptureHeaders(h http.Header, f pointer.Frame) {
	h.Set(pointer.HeaderImageWidth, strconv.Itoa(f.ImageWidth))
	h.Set(pointer.HeaderImageHeight, strconv.Itoa(f.ImageHeight))
	h.Set(pointer.HeaderOriginX, strconv.Itoa(f.OriginX))
	h.Set(pointer.HeaderOriginY, strconv.Itoa(f.OriginY))
	h.Set(pointer.HeaderScreenWidth, strconv.Itoa(f.ScreenWidth))
	h.Set(pointer.HeaderScreenHeight, strconv.Itoa(f.ScreenHeight))
}

type imagePointBody struct {
	X          int            `json:"x"`
	Y          int            `json:"y"`
	Button     string         `json:"button"`
	Double     bool           `json:"double"`
	Smooth     bool           `json:"smooth"`
	ViewWidth  int            `json:"view_width"`
	ViewHeight int            `json:"view_height"`
	Frame      *pointer.Frame `json:"frame"`
}

type imageDragBody struct {
	FromX      int            `json:"from_x"`
	FromY      int            `json:"from_y"`
	ToX        int            `json:"to_x"`
	ToY        int            `json:"to_y"`
	Button     string         `json:"button"`
	ViewWidth  int            `json:"view_width"`
	ViewHeight int            `json:"view_height"`
	Frame      *pointer.Frame `json:"frame"`
}

func (s *Server) handleClickImage(w http.ResponseWriter, r *http.Request) {
	var body imagePointBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	frame, err := pointer.Resolve(&s.frames, body.Frame, body.ViewWidth, body.ViewHeight)
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	sx, sy, err := pointer.Click(r.Context(), s.drv, frame, body.X, body.Y, driver.MouseButton(body.Button), body.Double)
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pointer.PointResult{
		OK: true, ScreenX: sx, ScreenY: sy, Frame: frame,
	})
}

func (s *Server) handleMoveImage(w http.ResponseWriter, r *http.Request) {
	var body imagePointBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	frame, err := pointer.Resolve(&s.frames, body.Frame, body.ViewWidth, body.ViewHeight)
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	sx, sy, err := pointer.Move(r.Context(), s.drv, frame, body.X, body.Y, body.Smooth)
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pointer.PointResult{
		OK: true, ScreenX: sx, ScreenY: sy, Frame: frame,
	})
}

func (s *Server) handleDragImage(w http.ResponseWriter, r *http.Request) {
	var body imageDragBody
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	frame, err := pointer.Resolve(&s.frames, body.Frame, body.ViewWidth, body.ViewHeight)
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	x1, y1, x2, y2, err := pointer.Drag(r.Context(), s.drv, frame, body.FromX, body.FromY, body.ToX, body.ToY, driver.MouseButton(body.Button))
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pointer.DragResult{
		OK:          true,
		FromScreenX: x1, FromScreenY: y1,
		ToScreenX: x2, ToScreenY: y2,
		Frame: frame,
	})
}
