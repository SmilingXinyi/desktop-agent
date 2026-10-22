package pointer

import (
	"fmt"
	"sync"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
)

// Session stores the most recent successful capture frame for one server.
type Session struct {
	mu    sync.RWMutex
	frame Frame
	ok    bool
}

// Store remembers frame as the latest capture.
func (s *Session) Store(frame Frame) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.frame = frame
	s.ok = true
}

// Current returns the latest capture frame.
func (s *Session) Current() (Frame, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.ok {
		return Frame{}, false
	}
	return s.frame, true
}

// Resolve picks an explicit frame or the session's latest capture, then
// applies an optional resized view.
func Resolve(session *Session, explicit *Frame, viewW, viewH int) (Frame, error) {
	var base Frame
	switch {
	case explicit != nil:
		base = *explicit
	case session != nil:
		f, ok := session.Current()
		if !ok {
			return Frame{}, fmt.Errorf("%w: no capture frame; capture the screen first or pass frame", driver.ErrInvalidArgument)
		}
		base = f
	default:
		return Frame{}, fmt.Errorf("%w: no capture frame; capture the screen first or pass frame", driver.ErrInvalidArgument)
	}
	return base.WithView(viewW, viewH)
}
