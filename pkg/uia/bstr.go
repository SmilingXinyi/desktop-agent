package uia

import (
	"errors"
	"strings"
)

// validateBSTR rejects an embedded NUL. ole.SysAllocString on Windows calls
// syscall.StringToUTF16Ptr, which panics on a NUL byte. Callers must get an
// error instead, including uiadump.
func validateBSTR(s string) error {
	if strings.IndexByte(s, 0) >= 0 {
		return errors.New("uia: string contains a NUL byte")
	}
	return nil
}
