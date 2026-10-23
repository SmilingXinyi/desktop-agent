package uia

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
