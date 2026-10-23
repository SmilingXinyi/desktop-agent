package uia

// variant is the 16-byte OLE VARIANT from oaidl.h (vt + 6 reserved bytes +
// 8-byte union). Windows x64 passes a struct that is not 1, 2, 4, or 8 bytes
// by pointer, so CreatePropertyCondition receives a pointer to this value.
//
// go-ole's VARIANT is padded to 24 bytes on amd64. That padding must not be
// what UI Automation reads; this layout is the one the SDK uses.
type variant struct {
	VT        uint16
	reserved1 uint16
	reserved2 uint16
	reserved3 uint16
	Val       uint64
}

const (
	vtI4    uint16 = 3      // VT_I4
	vtBSTR  uint16 = 8      // VT_BSTR
	vtArray uint16 = 0x2000 // VT_ARRAY
)

func variantI4(v int32) variant {
	// The union stores the 32-bit value in the low half. Zero-extend so a
	// negative value does not set the high half (VT_I4 is not an 8-byte type).
	return variant{VT: vtI4, Val: uint64(uint32(v))}
}
