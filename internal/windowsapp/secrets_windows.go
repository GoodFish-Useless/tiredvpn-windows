//go:build windows

package windowsapp

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	secretPrefix            = "dpapi:"
	cryptProtectUIForbidden = 0x1
)

type dataBlob struct {
	size uint32
	_    uint32
	data *byte
}

var (
	crypt32DLL         = windows.NewLazySystemDLL("crypt32.dll")
	procCryptProtect   = crypt32DLL.NewProc("CryptProtectData")
	procCryptUnprotect = crypt32DLL.NewProc("CryptUnprotectData")
)

func blobFromBytes(b []byte) dataBlob {
	if len(b) == 0 {
		return dataBlob{}
	}
	return dataBlob{size: uint32(len(b)), data: &b[0]}
}

func bytesFromBlob(b dataBlob) []byte {
	if b.size == 0 || b.data == nil {
		return nil
	}
	return unsafe.Slice(b.data, int(b.size))
}

// protectSecret encrypts the shared secret with Windows DPAPI under the
// current user's login credentials. The ciphertext cannot be moved to another
// user or decrypted by merely copying config.json.
func protectSecret(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	in := blobFromBytes([]byte(plain))
	var out dataBlob
	r1, _, err := procCryptProtect.Call(
		uintptr(unsafe.Pointer(&in)),
		0,
		0,
		0,
		0,
		cryptProtectUIForbidden,
		uintptr(unsafe.Pointer(&out)),
	)
	if r1 == 0 {
		return "", fmt.Errorf("DPAPI CryptProtectData: %w", err)
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.data)))
	enc := bytesFromBlob(out)
	return secretPrefix + base64.StdEncoding.EncodeToString(enc), nil
}

func unprotectSecret(enc string) (string, error) {
	if enc == "" {
		return "", nil
	}
	if !strings.HasPrefix(enc, secretPrefix) {
		return "", errors.New("unrecognized secret storage format")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(enc, secretPrefix))
	if err != nil {
		return "", fmt.Errorf("decode encrypted secret: %w", err)
	}
	in := blobFromBytes(raw)
	var out dataBlob
	r1, _, err := procCryptUnprotect.Call(
		uintptr(unsafe.Pointer(&in)),
		0,
		0,
		0,
		0,
		cryptProtectUIForbidden,
		uintptr(unsafe.Pointer(&out)),
	)
	if r1 == 0 {
		return "", fmt.Errorf("DPAPI CryptUnprotectData: %w", err)
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.data)))
	return string(bytesFromBlob(out)), nil
}
