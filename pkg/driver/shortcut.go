package driver

import (
	"context"
	"fmt"
	"strings"
)

// ParseShortcut parses a chord like "ctrl+shift+s" or "cmd+c" into a key and modifiers.
// The last segment is the key; earlier segments must be modifiers.
// Accepts aliases: control→ctrl, command/win/meta/super→cmd, option→alt.
func ParseShortcut(chord string) (key string, modifiers []string, err error) {
	chord = strings.TrimSpace(chord)
	if chord == "" {
		return "", nil, fmt.Errorf("%w: shortcut chord is empty", ErrInvalidArgument)
	}
	// Allow spaces around '+' and plain space-separated chords: "ctrl shift s"
	chord = strings.ReplaceAll(chord, " ", "+")
	for strings.Contains(chord, "++") {
		chord = strings.ReplaceAll(chord, "++", "+")
	}
	parts := strings.Split(chord, "+")
	cleaned := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(strings.ToLower(p))
		if p == "" {
			continue
		}
		cleaned = append(cleaned, normalizeKeyToken(p))
	}
	if len(cleaned) == 0 {
		return "", nil, fmt.Errorf("%w: shortcut chord is empty", ErrInvalidArgument)
	}
	key = cleaned[len(cleaned)-1]
	if isModifierToken(key) && len(cleaned) == 1 {
		// Allow tapping a lone modifier key via shortcut API.
		return key, nil, nil
	}
	if isModifierToken(key) {
		return "", nil, fmt.Errorf("%w: shortcut must end with a non-modifier key (got %q)", ErrInvalidArgument, key)
	}
	for _, p := range cleaned[:len(cleaned)-1] {
		if !isModifierToken(p) {
			return "", nil, fmt.Errorf("%w: invalid modifier %q in shortcut", ErrInvalidArgument, p)
		}
		modifiers = append(modifiers, p)
	}
	return key, modifiers, nil
}

// FireShortcut parses chord and taps it via drv.KeyTap.
func FireShortcut(ctx context.Context, drv Driver, chord string) error {
	key, mods, err := ParseShortcut(chord)
	if err != nil {
		return err
	}
	return drv.KeyTap(ctx, key, mods...)
}

func normalizeKeyToken(tok string) string {
	switch tok {
	case "control", "ctl":
		return ModCtrl
	case "command", "win", "meta", "super", "windows":
		return ModCmd
	case "option", "opt":
		return ModAlt
	case "esc":
		return KeyEscape
	case "return", "ret":
		return KeyEnter
	case "bs", "back":
		return KeyBackspace
	case "del":
		return KeyDelete
	case "pgup":
		return KeyPageUp
	case "pgdn", "pgdown":
		return KeyPageDown
	default:
		return tok
	}
}

func isModifierToken(tok string) bool {
	switch tok {
	case ModCmd, ModCtrl, ModAlt, ModShift:
		return true
	default:
		return false
	}
}
