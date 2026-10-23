package cli

import (
	"testing"

	"github.com/SmilingXinyi/desktop-agent/pkg/driver"
)

func TestFormatUIARect(t *testing.T) {
	got := formatUIARect(driver.UIARect{Left: 1, Top: 2, Right: 11, Bottom: 22, Width: 10, Height: 20})
	const want = "L=1 T=2 R=11 B=22 (10x20)"
	if got != want {
		t.Fatalf("got %s", got)
	}
}
