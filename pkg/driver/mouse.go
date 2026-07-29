package driver

import "math"

// MouseButton identifies a mouse button.
type MouseButton string

const (
	MouseLeft   MouseButton = "left"
	MouseRight  MouseButton = "right"
	MouseMiddle MouseButton = "center"
)

// maxLinearMoveSteps caps intermediate points for smooth mouse moves.
const maxLinearMoveSteps = 400

// NormalizeMouseButton maps aliases to canonical robotgo button names.
func NormalizeMouseButton(button MouseButton) (string, error) {
	switch button {
	case MouseLeft, "l", "":
		return "left", nil
	case MouseRight, "r":
		return "right", nil
	case MouseMiddle, "middle", "m":
		return "center", nil
	default:
		return "", ErrInvalidArgument
	}
}

// LinearMovePoints returns intermediate cursor positions for a linear slide
// from (fromX,fromY) to (toX,toY), excluding the start and including the end.
// Used by smooth MouseMove implementations.
func LinearMovePoints(fromX, fromY, toX, toY int) []struct{ X, Y int } {
	dx := toX - fromX
	dy := toY - fromY
	dist := math.Hypot(float64(dx), float64(dy))
	if dist < 1 {
		if fromX == toX && fromY == toY {
			return nil
		}
		return []struct{ X, Y int }{{X: toX, Y: toY}}
	}
	steps := int(math.Ceil(dist))
	if steps < 1 {
		steps = 1
	}
	if steps > maxLinearMoveSteps {
		steps = maxLinearMoveSteps
	}
	out := make([]struct{ X, Y int }, 0, steps)
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		x := fromX + int(math.Round(float64(dx)*t))
		y := fromY + int(math.Round(float64(dy)*t))
		if n := len(out); n > 0 && out[n-1].X == x && out[n-1].Y == y {
			continue
		}
		out = append(out, struct{ X, Y int }{X: x, Y: y})
	}
	if n := len(out); n == 0 || out[n-1].X != toX || out[n-1].Y != toY {
		out = append(out, struct{ X, Y int }{X: toX, Y: toY})
	}
	return out
}
