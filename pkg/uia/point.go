package uia

// packPoint packs a Win32 POINT (LONG x, LONG y) into the 8-byte value the
// amd64 calling convention passes in one register. x occupies the low 32 bits.
// Negative coordinates keep their two's-complement bit pattern.
func packPoint(x, y int32) uint64 {
	return uint64(uint32(x)) | uint64(uint32(y))<<32
}
