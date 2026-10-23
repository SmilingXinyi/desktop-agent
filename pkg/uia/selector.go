package uia

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ParseIndexPath parses a sibling-index path such as "0/2/1" or "0,2,1".
// Indexes are relative to a window element and do not include that element.
func ParseIndexPath(s string) ([]int, error) {
	vals, err := splitInts(s, "path", false, func(r rune) bool {
		return r == '/' || r == ',' || r == ' '
	})
	if err != nil {
		return nil, err
	}
	out := make([]int, len(vals))
	for i, n := range vals {
		out[i] = int(n)
	}
	return out, nil
}

// FormatIndexPath renders a path as "0/2/1". An empty path is the window itself.
func FormatIndexPath(path []int) string {
	if len(path) == 0 {
		return ""
	}
	parts := make([]string, len(path))
	for i, n := range path {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, "/")
}

// ParseRuntimeID parses a UI Automation runtime id such as "42.7.1" or "42,7,1".
func ParseRuntimeID(s string) ([]int32, error) {
	vals, err := splitInts(s, "runtime id", true, func(r rune) bool {
		return r == '.' || r == ',' || r == ' ' || r == '/'
	})
	if err != nil {
		return nil, err
	}
	out := make([]int32, len(vals))
	for i, n := range vals {
		if n > math.MaxInt32 || n < math.MinInt32 {
			return nil, fmt.Errorf("uia: runtime id %q overflows int32", s)
		}
		out[i] = int32(n)
	}
	return out, nil
}

// FormatRuntimeID renders a runtime id as "42.7.1".
func FormatRuntimeID(id []int32) string {
	if len(id) == 0 {
		return ""
	}
	parts := make([]string, len(id))
	for i, n := range id {
		parts[i] = strconv.FormatInt(int64(n), 10)
	}
	return strings.Join(parts, ".")
}

// ParsePoint parses "x,y" in physical pixels. Both values are required.
func ParsePoint(s string) (int32, int32, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("uia: point %q must be x,y", s)
	}
	x, err := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 32)
	if err != nil {
		return 0, 0, fmt.Errorf("uia: point %q: %w", s, err)
	}
	y, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 32)
	if err != nil {
		return 0, 0, fmt.Errorf("uia: point %q: %w", s, err)
	}
	return int32(x), int32(y), nil
}

func splitInts(s, what string, allowNegative bool, sep func(rune) bool) ([]int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, fmt.Errorf("uia: empty %s", what)
	}
	parts := strings.FieldsFunc(s, sep)
	if len(parts) == 0 {
		return nil, fmt.Errorf("uia: invalid %s %q", what, s)
	}
	out := make([]int64, 0, len(parts))
	for _, p := range parts {
		n, err := strconv.ParseInt(p, 10, 64)
		if err != nil || (!allowNegative && n < 0) {
			return nil, fmt.Errorf("uia: invalid %s %q", what, s)
		}
		out = append(out, n)
	}
	return out, nil
}
