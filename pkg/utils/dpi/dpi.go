// Package dpi converts between logical and physical screen coordinates.
package dpi

// Scale holds the DPI scale factor for a display.
// Physical = Logical * Factor
type Scale struct {
	Factor float64
}

// Default returns a best-effort scale for the current platform.
// Platform-specific files refine this value.
func Default() Scale {
	return platformScale()
}

// ToPhysical converts logical coordinates to physical pixels.
func (s Scale) ToPhysical(x, y int) (int, int) {
	f := s.factor()
	return int(float64(x) * f), int(float64(y) * f)
}

// ToLogical converts physical pixels to logical coordinates.
func (s Scale) ToLogical(x, y int) (int, int) {
	f := s.factor()
	if f == 0 {
		return x, y
	}
	return int(float64(x) / f), int(float64(y) / f)
}

func (s Scale) factor() float64 {
	if s.Factor <= 0 {
		return 1
	}
	return s.Factor
}
