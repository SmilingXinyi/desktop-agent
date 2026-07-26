package driver

// MouseButton identifies a mouse button.
type MouseButton string

const (
	MouseLeft   MouseButton = "left"
	MouseRight  MouseButton = "right"
	MouseMiddle MouseButton = "center"
)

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
