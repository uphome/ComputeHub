package service

import (
	"errors"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

type winVault struct{}

func systemVault() vault { return winVault{} }

var (
	advapi     = windows.NewLazySystemDLL("advapi32.dll")
	credWrite  = advapi.NewProc("CredWriteW")
	credRead   = advapi.NewProc("CredReadW")
	credDelete = advapi.NewProc("CredDeleteW")
	credFree   = advapi.NewProc("CredFree")
)

const generic = 1 // CRED_TYPE_GENERIC

// Native CREDENTIALW from wincred.h. Generic blobs are application-defined bytes.
type credentialW struct {
	flags, kind     uint32
	target, comment *uint16
	written         windows.Filetime
	size            uint32
	blob            *byte
	persist, count  uint32
	attributes      unsafe.Pointer
	alias, user     *uint16
}

func (winVault) put(name string, secret []byte, mode string) error {
	target, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	if len(secret) == 0 || len(secret) > maxBlob {
		return windows.ERROR_INVALID_PARAMETER
	}
	c := credentialW{kind: generic, target: target, size: uint32(len(secret)), blob: &secret[0]}
	switch mode {
	case "session":
		c.persist = 1 // CRED_PERSIST_SESSION
	case "local":
		c.persist = 2 // CRED_PERSIST_LOCAL_MACHINE
	default:
		return windows.ERROR_INVALID_PARAMETER
	}
	ok, _, err := credWrite.Call(uintptr(unsafe.Pointer(&c)), 0)
	runtime.KeepAlive(c)
	if ok == 0 {
		return err
	}
	return nil
}
func (winVault) get(name string) ([]byte, error) {
	target, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	var c *credentialW
	ok, _, err := credRead.Call(uintptr(unsafe.Pointer(target)), generic, 0, uintptr(unsafe.Pointer(&c)))
	if ok == 0 {
		if errors.Is(err, windows.ERROR_NOT_FOUND) {
			return nil, errMissing
		}
		return nil, err
	}
	defer credFree.Call(uintptr(unsafe.Pointer(c)))
	if c.blob == nil || c.size == 0 || c.size > maxBlob {
		return nil, windows.ERROR_INVALID_DATA
	}
	blob := unsafe.Slice(c.blob, int(c.size))
	defer clear(blob)
	return append([]byte(nil), blob...), nil
}
func (winVault) delete(name string) error {
	target, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	ok, _, err := credDelete.Call(uintptr(unsafe.Pointer(target)), generic, 0)
	if ok == 0 && !errors.Is(err, windows.ERROR_NOT_FOUND) {
		return err
	}
	return nil
}
