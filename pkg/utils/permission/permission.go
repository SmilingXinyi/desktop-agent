// Package permission checks desktop automation prerequisites.
package permission

import "fmt"

// Status describes whether a capability is granted.
type Status struct {
	Name        string `json:"name"`
	Granted     bool   `json:"granted"`
	Required    bool   `json:"required"`
	Guidance    string `json:"guidance,omitempty"`
	PlatformTip string `json:"platform_tip,omitempty"`
}

// Report aggregates permission checks for the current OS.
type Report struct {
	Platform string   `json:"platform"`
	OK       bool     `json:"ok"`
	Items    []Status `json:"items"`
}

// Check runs platform-specific permission probes.
func Check() Report {
	return platformCheck()
}

// EnsureReady returns an error when required permissions are missing.
func EnsureReady() error {
	r := Check()
	if r.OK {
		return nil
	}
	missing := make([]string, 0)
	for _, it := range r.Items {
		if it.Required && !it.Granted {
			missing = append(missing, it.Name)
		}
	}
	return fmt.Errorf("permission: missing required grants: %v", missing)
}
