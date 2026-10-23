package uia

import "github.com/go-ole/go-ole"

// HRESULT values used by the UI Automation client. Codes are the low 32 bits:
// a failed HRESULT is a negative LONG and may be sign-extended in a uintptr.
const (
	hresultSOK                   uint32 = 0
	hresultSFalse                uint32 = 1
	hresultENotImpl              uint32 = 0x80004001
	hresultENoInterface          uint32 = 0x80004002
	hresultRPCEChangedMode       uint32 = 0x80010106
	hresultUIAENotSupported      uint32 = 0x80040204
	hresultUIAEElementNotEnabled uint32 = 0x80040200
)

func hresultCode(hr uintptr) uint32 {
	return uint32(hr)
}

// hrErr reports a failed HRESULT. S_OK and S_FALSE are both success.
// S_FALSE is how several UIA getters report "no value" while still
// filling a nil out-pointer that callers already check.
func hrErr(hr uintptr) error {
	switch hresultCode(hr) {
	case hresultSOK, hresultSFalse:
		return nil
	default:
		return ole.NewError(uintptr(hresultCode(hr)))
	}
}

// patternUnsupported reports the HRESULTs a missing control pattern produces.
// UIA_E_ELEMENTNOTAVAILABLE is deliberately not included: that means the
// element went stale, which is a different failure.
func patternUnsupported(hr uintptr) bool {
	switch hresultCode(hr) {
	case hresultUIAENotSupported, hresultENotImpl, hresultENoInterface:
		return true
	default:
		return false
	}
}
