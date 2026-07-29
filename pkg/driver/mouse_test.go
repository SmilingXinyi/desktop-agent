package driver

import "testing"

func TestLinearMovePoints(t *testing.T) {
	pts := LinearMovePoints(0, 0, 0, 0)
	if len(pts) != 0 {
		t.Fatalf("same point: %v", pts)
	}

	pts = LinearMovePoints(0, 0, 4, 0)
	if len(pts) != 4 || pts[0] != (struct{ X, Y int }{1, 0}) || pts[3] != (struct{ X, Y int }{4, 0}) {
		t.Fatalf("horizontal: %v", pts)
	}

	pts = LinearMovePoints(0, 0, 2, 2)
	if pts[len(pts)-1] != (struct{ X, Y int }{2, 2}) {
		t.Fatalf("diagonal end: %v", pts)
	}

	pts = LinearMovePoints(0, 0, 10000, 0)
	if len(pts) > maxLinearMoveSteps+1 {
		t.Fatalf("too many steps: %d", len(pts))
	}
	if pts[len(pts)-1].X != 10000 {
		t.Fatalf("long move must end at target: %v", pts[len(pts)-1])
	}
}
