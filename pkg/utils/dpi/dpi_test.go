package dpi

import "testing"

func TestScaleConversion(t *testing.T) {
	s := Scale{Factor: 2}
	x, y := s.ToPhysical(10, 20)
	if x != 20 || y != 40 {
		t.Fatalf("ToPhysical got %d,%d", x, y)
	}
	lx, ly := s.ToLogical(20, 40)
	if lx != 10 || ly != 20 {
		t.Fatalf("ToLogical got %d,%d", lx, ly)
	}
}
