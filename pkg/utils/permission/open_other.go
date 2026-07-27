//go:build !darwin

package permission

import "fmt"

func openPrivacyPanes() error {
	return fmt.Errorf("permission: opening privacy settings is only supported on macOS")
}
