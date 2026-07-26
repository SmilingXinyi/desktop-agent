package dpi

import "testing"

func TestDefaultInfo(t *testing.T) {
	Enable()
	info := DefaultInfo()
	if info.Factor <= 0 {
		t.Fatalf("factor=%v", info.Factor)
	}
	if info.Coords != "physical" {
		t.Fatalf("coords=%q", info.Coords)
	}
	wantDPI := info.Factor * 96
	if info.DPI != wantDPI {
		t.Fatalf("dpi=%v want %v", info.DPI, wantDPI)
	}
	if !info.Aware {
		t.Fatalf("dpi_aware=false awareness=%q", info.Awareness)
	}
}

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
