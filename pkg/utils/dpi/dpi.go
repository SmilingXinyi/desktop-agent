// Package dpi converts between logical and physical screen coordinates.
package dpi

// Scale holds the DPI scale factor for a display.
// Physical = Logical * Factor
type Scale struct {
	Factor float64
}

// Info is the API-facing view of the current desktop scale.
// Factor is primary: physical_px = logical_px * Factor.
// DPI is the effective DPI assuming a 96 DPI baseline (Factor * 96).
type Info struct {
	Factor    float64 `json:"factor"`
	DPI       float64 `json:"dpi"`
	Coords    string  `json:"coords"`
	Awareness string  `json:"awareness,omitempty"`
	Aware     bool    `json:"dpi_aware"`
}

// Default returns a best-effort scale for the current platform.
// Platform-specific files refine this value.
func Default() Scale {
	Enable()
	return platformScale()
}

// DefaultInfo returns scale metadata for HTTP/CLI consumers.
func DefaultInfo() Info {
	Enable()
	f := Default().factor()
	return Info{
		Factor:    f,
		DPI:       f * 96,
		Coords:    "physical",
		Awareness: Awareness(),
		Aware:     Enabled(),
	}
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
