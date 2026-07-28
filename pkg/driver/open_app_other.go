//go:build !windows && !darwin && !linux

package driver

import "context"

func openApp(context.Context, OpenAppOptions) error {
	return ErrUnsupported
}
