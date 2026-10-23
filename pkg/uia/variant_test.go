package uia

import (
	"testing"
	"unsafe"
)

func TestVariantLayout(t *testing.T) {
	if unsafe.Sizeof(variant{}) != 16 {
		t.Fatalf("VARIANT size = %d, want 16", unsafe.Sizeof(variant{}))
	}
	if unsafe.Offsetof(variant{}.VT) != 0 {
		t.Fatalf("VT offset = %d", unsafe.Offsetof(variant{}.VT))
	}
	if unsafe.Offsetof(variant{}.Val) != 8 {
		t.Fatalf("Val offset = %d, want 8", unsafe.Offsetof(variant{}.Val))
	}
	v := variantI4(int32(ControlButton))
	if v.VT != vtI4 || uint32(v.Val) != uint32(ControlButton) {
		t.Fatalf("variantI4 = %+v", v)
	}
	neg := variantI4(-2)
	if uint32(neg.Val) != 0xfffffffe || neg.Val>>32 != 0 {
		t.Fatalf("negative VT_I4 was sign-extended: %#x", neg.Val)
	}
	if vtArray|vtI4 != 0x2003 {
		t.Fatalf("VT_ARRAY|VT_I4 = %#x", vtArray|vtI4)
	}
}

func TestHrErrSFalse(t *testing.T) {
	if err := hrErr(0); err != nil {
		t.Fatal(err)
	}
	if err := hrErr(uintptr(hresultSFalse)); err != nil {
		t.Fatal(err)
	}
	// High bits set, low 32 bits still S_FALSE. hrErr must look at the code.
	if unsafe.Sizeof(uintptr(0)) == 8 {
		extendedOK := uintptr(hresultSFalse) | (uintptr(0xFFFFFFFF) << 32)
		if err := hrErr(extendedOK); err != nil {
			t.Fatal(err)
		}
	}
	notImpl := hresultENotImpl
	fail := uintptr(int64(int32(notImpl)))
	if err := hrErr(fail); err == nil {
		t.Fatal("sign-extended E_NOTIMPL")
	}
	if err := hrErr(uintptr(hresultENotImpl)); err == nil {
		t.Fatal("E_NOTIMPL")
	}
}

func TestHresultCode(t *testing.T) {
	code := hresultUIAENotSupported
	extended := uintptr(int64(int32(code)))
	if hresultCode(extended) != hresultUIAENotSupported {
		t.Fatalf("code = %#x", hresultCode(extended))
	}
	if !patternUnsupported(extended) {
		t.Fatal("sign-extended UIA_E_NOTSUPPORTED should be a missing pattern")
	}
	if !patternUnsupported(uintptr(hresultENotImpl)) || !patternUnsupported(uintptr(hresultENoInterface)) {
		t.Fatal("E_NOTIMPL and E_NOINTERFACE are missing-pattern results")
	}
	if patternUnsupported(uintptr(hresultUIAEElementNotEnabled)) {
		t.Fatal("UIA_E_ELEMENTNOTENABLED is not a missing pattern")
	}
	if hresultCode(0) != hresultSOK || patternUnsupported(0) {
		t.Fatal("S_OK")
	}
}
