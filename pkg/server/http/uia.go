package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
)

func (s *Server) handleUIAWindows(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	visible, err := parseUIAVisible(q.Get("visible"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	list, err := s.drv.UIAWindows(r.Context(), driver.UIAWindowQuery{
		Class:   q.Get("class"),
		Process: q.Get("process"),
		Title:   q.Get("title"),
		Visible: visible,
	})
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	if list == nil {
		list = []driver.UIAWindow{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"count":   len(list),
		"windows": list,
	})
}

func (s *Server) handleUIADump(w http.ResponseWriter, r *http.Request) {
	var body driver.UIADumpRequest
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	dump, err := s.drv.UIADump(r.Context(), body)
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, dump)
}

func (s *Server) handleUIAFind(w http.ResponseWriter, r *http.Request) {
	var body driver.UIASelector
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	found, err := s.drv.UIAFind(r.Context(), body)
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, found)
}

func (s *Server) handleUIAInvoke(w http.ResponseWriter, r *http.Request) {
	var body driver.UIASelector
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	el, err := s.drv.UIAInvoke(r.Context(), body)
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, el)
}

func (s *Server) handleUIASetValue(w http.ResponseWriter, r *http.Request) {
	var body driver.UIASetValueRequest
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	el, err := s.drv.UIASetValue(r.Context(), body.UIASelector, body.Value)
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, el)
}

func (s *Server) handleUIAElementAt(w http.ResponseWriter, r *http.Request) {
	var body struct {
		X *int `json:"x"`
		Y *int `json:"y"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if body.X == nil || body.Y == nil {
		writeErr(w, http.StatusBadRequest, "x and y are required")
		return
	}
	el, err := s.drv.UIAElementAt(r.Context(), *body.X, *body.Y)
	if err != nil {
		writeDriverErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, el)
}

func parseUIAVisible(s string) (*bool, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	v, err := strconv.ParseBool(s)
	if err != nil {
		return nil, errVisible(s)
	}
	return &v, nil
}

func errVisible(s string) error {
	return &visibleQueryError{s}
}

type visibleQueryError struct{ s string }

func (e *visibleQueryError) Error() string {
	return "visible must be true or false, got " + strconv.Quote(e.s)
}
