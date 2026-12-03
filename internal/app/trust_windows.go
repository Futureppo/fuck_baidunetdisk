//go:build windows

package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"syscall"
	"unsafe"

	"fuck_baidunetdisk/internal/opstate"
)

var (
	crypt32                              = syscall.NewLazyDLL("crypt32.dll")
	procCertOpenStore                    = crypt32.NewProc("CertOpenStore")
	procCertAddEncodedCertificateToStore = crypt32.NewProc("CertAddEncodedCertificateToStore")
	procCertCloseStore                   = crypt32.NewProc("CertCloseStore")
	procCertEnumCertificatesInStore      = crypt32.NewProc("CertEnumCertificatesInStore")
	procCertDeleteCertificateFromStore   = crypt32.NewProc("CertDeleteCertificateFromStore")
	procCertFreeCertificateContext       = crypt32.NewProc("CertFreeCertificateContext")
)

const (
	certStoreProvSystem        = 10
	certSystemStoreCurrentUser = 0x00010000
	certStoreAddReplace        = 3
	certEncodingType           = 0x00000001 | 0x00010001
)

// CertContext mirrors the Windows CERT_CONTEXT layout. It is exported only
// for layout verification by tests in this module.
type CertContext struct {
	DwCertEncodingType uint32
	PbCertEncoded      *byte
	CbCertEncoded      uint32
	PCertInfo          unsafe.Pointer
	HCertStore         uintptr
}

type windowsTrust struct{}

func newTrustManager() TrustManager { return windowsTrust{} }

func openUserRootStore() uintptr {
	name, err := syscall.UTF16PtrFromString("ROOT")
	if err != nil {
		return 0
	}
	store, _, _ := procCertOpenStore.Call(certStoreProvSystem, 0, 0, certSystemStoreCurrentUser, uintptr(unsafe.Pointer(name)))
	return store
}

func (windowsTrust) Install(ctx TrustContext) ([]opstate.TrustRecord, error) {
	block, _ := pem.Decode(ctx.CAPEM)
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, errors.New("CA 证书 PEM 无效")
	}
	der := block.Bytes
	sum := sha256.Sum256(der)
	fingerprint := hex.EncodeToString(sum[:])

	store := openUserRootStore()
	if store == 0 {
		return nil, errors.New("打开用户证书存储区失败（CertOpenStore）")
	}
	defer procCertCloseStore.Call(store, 0)

	ret, _, callErr := procCertAddEncodedCertificateToStore.Call(
		store,
		certEncodingType,
		uintptr(unsafe.Pointer(&der[0])),
		uintptr(len(der)),
		certStoreAddReplace,
		0,
	)
	if ret == 0 {
		return nil, fmt.Errorf("将证书添加到存储区失败（CertAddEncodedCertificateToStore）：%v", callErr)
	}
	return []opstate.TrustRecord{{
		Kind:        opstate.TrustWindowsUserRoot,
		Fingerprint: fingerprint,
		Installed:   true,
	}}, nil
}

func isTrustedInUserRoot(caPEM []byte) bool {
	block, _ := pem.Decode(caPEM)
	if block == nil {
		return false
	}
	sum := sha256.Sum256(block.Bytes)
	fingerprint := hex.EncodeToString(sum[:])

	store := openUserRootStore()
	if store == 0 {
		return false
	}
	defer procCertCloseStore.Call(store, 0)

	ctx, _, _ := procCertEnumCertificatesInStore.Call(store, 0)
	for ctx != 0 {
		// CertEnumCertificatesInStore returns an opaque context handle encoded as uintptr; this reconversion is required by the Windows API (go vet unsafeptr false positive).
		cc := (*CertContext)(unsafe.Pointer(ctx))
		if cc.PbCertEncoded != nil && cc.CbCertEncoded > 0 {
			der := unsafe.Slice(cc.PbCertEncoded, cc.CbCertEncoded)
			s := sha256.Sum256(der)
			if hex.EncodeToString(s[:]) == fingerprint {
				procCertFreeCertificateContext.Call(ctx)
				return true
			}
		}
		ctx, _, _ = procCertEnumCertificatesInStore.Call(store, ctx)
	}
	return false
}

func (windowsTrust) Remove(rec *opstate.TrustRecord) error {
	if rec == nil || rec.Fingerprint == "" {
		return nil
	}
	store := openUserRootStore()
	if store == 0 {
		return errors.New("打开用户证书存储区失败（CertOpenStore）")
	}
	defer procCertCloseStore.Call(store, 0)

	ctx, _, _ := procCertEnumCertificatesInStore.Call(store, 0)
	for ctx != 0 {
		// CertEnumCertificatesInStore returns an opaque context handle encoded as uintptr; this reconversion is required by the Windows API (go vet unsafeptr false positive).
		cc := (*CertContext)(unsafe.Pointer(ctx))
		if cc.PbCertEncoded != nil && cc.CbCertEncoded > 0 {
			der := unsafe.Slice(cc.PbCertEncoded, cc.CbCertEncoded)
			sum := sha256.Sum256(der)
			if hex.EncodeToString(sum[:]) == rec.Fingerprint {
				ret, _, callErr := procCertDeleteCertificateFromStore.Call(ctx)
				if ret == 0 {
					return fmt.Errorf("删除用户 Root 证书失败（CertDeleteCertificateFromStore）：%v", callErr)
				}
				return nil
			}
		}
		ctx, _, _ = procCertEnumCertificatesInStore.Call(store, ctx)
	}
	return nil
}

// OpenUserRootStore exposes the current user's ROOT store for tests.
func OpenUserRootStore() uintptr { return openUserRootStore() }

// CloseUserRootStore closes a store opened by OpenUserRootStore.
func CloseUserRootStore(store uintptr) { procCertCloseStore.Call(store, 0) }

// EnumerateFirstUserRootCert returns the first certificate context handle in a
// store, or 0 when the store is empty. For tests only.
func EnumerateFirstUserRootCert(store uintptr) uintptr {
	ctx, _, _ := procCertEnumCertificatesInStore.Call(store, 0)
	return ctx
}

// FreeUserRootCertContext frees a context returned by EnumerateFirstUserRootCert.
func FreeUserRootCertContext(ctx uintptr) { procCertFreeCertificateContext.Call(ctx) }
