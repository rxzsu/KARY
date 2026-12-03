//go:build windows

package core

import (
	"encoding/base64"
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const dpapiPrefix = "dpapi:"

var (
	modCrypt32             = syscall.NewLazyDLL("crypt32.dll")
	procCryptProtectData   = modCrypt32.NewProc("CryptProtectData")
	procCryptUnprotectData = modCrypt32.NewProc("CryptUnprotectData")
)

type dpapiBlob struct {
	cbData uint32
	pbData *byte
}

// protectSecret encrypts a secret for the current Windows user with DPAPI.
// The dpapi: prefix marks values that are already protected.
func protectSecret(plain string) (string, error) {
	if plain == "" || strings.HasPrefix(plain, dpapiPrefix) {
		return plain, nil
	}
	raw := []byte(plain)
	in := dpapiBlob{cbData: uint32(len(raw)), pbData: &raw[0]}
	var out dpapiBlob
	ok, _, callErr := procCryptProtectData.Call(
		uintptr(unsafe.Pointer(&in)),
		0, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(&out)),
	)
	runtime.KeepAlive(raw)
	if ok == 0 {
		return "", fmt.Errorf("CryptProtectData: %w", callErr)
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.pbData)))
	data := unsafe.Slice(out.pbData, out.cbData)
	return dpapiPrefix + base64.StdEncoding.EncodeToString(data), nil
}

// unprotectSecret reverses protectSecret. Values without the prefix are
// returned unchanged, so profiles saved before DPAPI still load.
func unprotectSecret(stored string) (string, error) {
	if !strings.HasPrefix(stored, dpapiPrefix) {
		return stored, nil
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(stored, dpapiPrefix))
	if err != nil {
		return "", fmt.Errorf("dpapi blob: %w", err)
	}
	if len(raw) == 0 {
		return "", fmt.Errorf("dpapi blob: пустой")
	}
	in := dpapiBlob{cbData: uint32(len(raw)), pbData: &raw[0]}
	var out dpapiBlob
	ok, _, callErr := procCryptUnprotectData.Call(
		uintptr(unsafe.Pointer(&in)),
		0, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(&out)),
	)
	runtime.KeepAlive(raw)
	if ok == 0 {
		return "", fmt.Errorf("CryptUnprotectData: %w", callErr)
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.pbData)))
	return string(unsafe.Slice(out.pbData, out.cbData)), nil
}
