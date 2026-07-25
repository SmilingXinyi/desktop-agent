//go:build !(windows || (darwin && cgo))

package dpi

func platformScale() Scale {
	return Scale{Factor: 1}
}
