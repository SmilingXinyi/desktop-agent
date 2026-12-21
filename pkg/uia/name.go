package uia

import (
	"strings"
	"unicode"
)

// NormalizeName removes Unicode private-use characters and trims whitespace.
// Icon fonts used by Electron apps (for example U+E65F in front of a label)
// live in the private-use area. The raw Name property is left unchanged;
// callers print that and compare with the normalized form.
func NormalizeName(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.Is(unicode.Co, r) {
			continue
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

// nameMatches compares an element name with a query.
// When normalize is set, private-use glyphs are stripped and both sides are
// trimmed. A query that is only private-use glyphs keeps the raw comparison,
// so searching for the icon itself does not match every element.
func nameMatches(got, want string, exact, normalize bool) bool {
	if normalize {
		ng, nw := NormalizeName(got), NormalizeName(want)
		if nw != "" || strings.TrimSpace(want) == "" {
			got, want = ng, nw
		}
	}
	if exact {
		return got == want
	}
	return strings.Contains(got, want)
}
