package permission

// OpenPrivacyPanes opens macOS System Settings to Accessibility and Screen Recording.
// On non-darwin platforms it is a no-op that returns ErrUnsupportedPlatform.
func OpenPrivacyPanes() error {
	return openPrivacyPanes()
}
