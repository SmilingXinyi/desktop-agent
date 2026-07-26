package driver

import "strings"

// WindowFilter selects windows when listing.
type WindowFilter struct {
	// TitleExact matches Window.Title exactly (case-sensitive).
	TitleExact string
	// Contains matches title or owner (case-insensitive substring).
	Contains string
	// OwnerExact matches Window.Owner exactly.
	OwnerExact string
	// PID matches process id when > 0.
	PID int
}

// Match reports whether w satisfies the filter. Empty filter matches all.
func (f WindowFilter) Match(w Window) bool {
	if f.PID > 0 && w.PID != f.PID {
		return false
	}
	if f.TitleExact != "" && w.Title != f.TitleExact {
		return false
	}
	if f.OwnerExact != "" && w.Owner != f.OwnerExact {
		return false
	}
	if f.Contains != "" {
		q := strings.ToLower(f.Contains)
		title := strings.ToLower(w.Title)
		owner := strings.ToLower(w.Owner)
		if !strings.Contains(title, q) && !strings.Contains(owner, q) {
			return false
		}
	}
	return true
}

// FilterWindows returns windows matching f.
func FilterWindows(list []Window, f WindowFilter) []Window {
	if f == (WindowFilter{}) {
		out := make([]Window, len(list))
		copy(out, list)
		return out
	}
	out := make([]Window, 0, len(list))
	for _, w := range list {
		if f.Match(w) {
			out = append(out, w)
		}
	}
	return out
}
