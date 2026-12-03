//go:build windows

package tests

import (
	"crypto/x509"
	"syscall"
	"testing"
	"unsafe"

	"fuck_baidunetdisk/internal/app"
)

func TestCertContextLayoutMatchesSyscall(t *testing.T) {
	var local app.CertContext
	var std syscall.CertContext

	if unsafe.Sizeof(local) != unsafe.Sizeof(std) {
		t.Fatalf("certContext size mismatch: got %d, want %d", unsafe.Sizeof(local), unsafe.Sizeof(std))
	}
	if unsafe.Offsetof(local.DwCertEncodingType) != unsafe.Offsetof(std.EncodingType) {
		t.Fatalf("dwCertEncodingType offset mismatch: got %d, want %d", unsafe.Offsetof(local.DwCertEncodingType), unsafe.Offsetof(std.EncodingType))
	}
	if unsafe.Offsetof(local.PbCertEncoded) != unsafe.Offsetof(std.EncodedCert) {
		t.Fatalf("pbCertEncoded offset mismatch: got %d, want %d", unsafe.Offsetof(local.PbCertEncoded), unsafe.Offsetof(std.EncodedCert))
	}
	if unsafe.Offsetof(local.CbCertEncoded) != unsafe.Offsetof(std.Length) {
		t.Fatalf("cbCertEncoded offset mismatch: got %d, want %d", unsafe.Offsetof(local.CbCertEncoded), unsafe.Offsetof(std.Length))
	}
	if unsafe.Offsetof(local.PCertInfo) != unsafe.Offsetof(std.CertInfo) {
		t.Fatalf("pCertInfo offset mismatch: got %d, want %d", unsafe.Offsetof(local.PCertInfo), unsafe.Offsetof(std.CertInfo))
	}
	if unsafe.Offsetof(local.HCertStore) != unsafe.Offsetof(std.Store) {
		t.Fatalf("hCertStore offset mismatch: got %d, want %d", unsafe.Offsetof(local.HCertStore), unsafe.Offsetof(std.Store))
	}
}

func TestEnumUserRootCertParsesDER(t *testing.T) {
	store := app.OpenUserRootStore()
	if store == 0 {
		t.Fatal("OpenUserRootStore returned 0")
	}
	defer app.CloseUserRootStore(store)

	ctx := app.EnumerateFirstUserRootCert(store)
	if ctx == 0 {
		t.Skip("no certificates in CurrentUser ROOT store")
	}
	defer app.FreeUserRootCertContext(ctx)

	cc := (*app.CertContext)(unsafe.Pointer(ctx))
	if cc.PbCertEncoded == nil || cc.CbCertEncoded <= 1 {
		t.Fatalf("invalid certificate buffer: ptr=%v len=%d", cc.PbCertEncoded, cc.CbCertEncoded)
	}
	der := unsafe.Slice(cc.PbCertEncoded, cc.CbCertEncoded)
	if _, err := x509.ParseCertificate(der); err != nil {
		t.Fatalf("x509.ParseCertificate failed on enumerated cert (len=%d): %v", len(der), err)
	}
}
