package driver

import "fmt"

// OpenAppOptions describes what to launch on the desktop.
// Provide exactly one primary target among Name, Path, and URI.
type OpenAppOptions struct {
	// Name is an application name (e.g. "notepad", "TextEdit", "Google Chrome").
	Name string `json:"name,omitempty"`
	// Path is an executable path, .app bundle, or file to open with the default handler.
	Path string `json:"path,omitempty"`
	// URI is a URL / URI to open (https://..., mailto:, …).
	URI string `json:"uri,omitempty"`
	// Args are optional arguments passed to the launched app (when supported).
	Args []string `json:"args,omitempty"`
}

// Validate ensures a single primary target is set.
func (o OpenAppOptions) Validate() error {
	n, p, u := o.Name != "", o.Path != "", o.URI != ""
	count := 0
	if n {
		count++
	}
	if p {
		count++
	}
	if u {
		count++
	}
	if count == 0 {
		return fmt.Errorf("%w: open app requires one of name, path, or uri", ErrInvalidArgument)
	}
	if count > 1 {
		return fmt.Errorf("%w: open app accepts only one of name, path, or uri", ErrInvalidArgument)
	}
	return nil
}

// Target returns the primary launch target string for logging/responses.
func (o OpenAppOptions) Target() string {
	switch {
	case o.Name != "":
		return o.Name
	case o.Path != "":
		return o.Path
	default:
		return o.URI
	}
}
