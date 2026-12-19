//go:build !cgo

package driver

// currentCursorSprite is unused by the stub driver, which cannot capture.
func currentCursorSprite() (CursorSprite, error) {
	return FallbackCursorSprite(), nil
}
