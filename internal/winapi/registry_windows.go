//go:build windows

package winapi

import (
	"syscall"
	"unsafe"
)

// Root is a predefined registry root key.
type Root syscall.Handle

const (
	CurrentUser  = Root(syscall.HKEY_CURRENT_USER)
	LocalMachine = Root(syscall.HKEY_LOCAL_MACHINE)
)

const (
	keyQueryValue = 0x0001
	keySetValue   = 0x0002
	regOptionNone = 0
	regSZ         = 1
	regDWORD      = 4
)

func openKey(root Root, path string, access uint32) (syscall.Handle, error) {
	var h syscall.Handle
	err := syscall.RegOpenKeyEx(syscall.Handle(root), utf16Ptr(path), 0, access, &h)
	return h, err
}

func createKey(root Root, path string) (syscall.Handle, error) {
	var h syscall.Handle
	r, _, _ := procRegCreateKeyExW.Call(uintptr(root), uintptr(unsafe.Pointer(utf16Ptr(path))), 0, 0,
		regOptionNone, keySetValue|keyQueryValue, 0, uintptr(unsafe.Pointer(&h)), 0)
	if r != 0 {
		return 0, syscall.Errno(r)
	}
	return h, nil
}

func setValue(root Root, path, name string, typ uint32, data []byte) error {
	h, err := createKey(root, path)
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(h)
	var p *byte
	if len(data) > 0 {
		p = &data[0]
	}
	r, _, _ := procRegSetValueExW.Call(uintptr(h), uintptr(unsafe.Pointer(utf16Ptr(name))), 0, uintptr(typ),
		uintptr(unsafe.Pointer(p)), uintptr(len(data)))
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

// SetString writes a REG_SZ value, creating the key when needed.
func SetString(root Root, path, name, value string) error {
	u, err := syscall.UTF16FromString(value)
	if err != nil {
		return err
	}
	buf := unsafe.Slice((*byte)(unsafe.Pointer(&u[0])), len(u)*2)
	return setValue(root, path, name, regSZ, buf)
}

// SetDWORD writes a REG_DWORD value, creating the key when needed.
func SetDWORD(root Root, path, name string, value uint32) error {
	buf := (*[4]byte)(unsafe.Pointer(&value))[:]
	return setValue(root, path, name, regDWORD, buf)
}

// DeleteValue removes a value; a missing key or value is not an error.
func DeleteValue(root Root, path, name string) error {
	h, err := openKey(root, path, keySetValue)
	if err != nil {
		if err == errorFileNotFound {
			return nil
		}
		return err
	}
	defer syscall.RegCloseKey(h)
	r, _, _ := procRegDeleteValueW.Call(uintptr(h), uintptr(unsafe.Pointer(utf16Ptr(name))))
	if r != 0 && syscall.Errno(r) != errorFileNotFound {
		return syscall.Errno(r)
	}
	return nil
}

func queryValue(root Root, path, name string) (typ uint32, data []byte, ok bool) {
	h, err := openKey(root, path, keyQueryValue)
	if err != nil {
		return 0, nil, false
	}
	defer syscall.RegCloseKey(h)
	var n uint32
	if err := syscall.RegQueryValueEx(h, utf16Ptr(name), nil, &typ, nil, &n); err != nil {
		return 0, nil, false
	}
	data = make([]byte, n)
	if n > 0 {
		if err := syscall.RegQueryValueEx(h, utf16Ptr(name), nil, &typ, &data[0], &n); err != nil {
			return 0, nil, false
		}
	}
	return typ, data[:n], true
}

// String reads a REG_SZ (or REG_EXPAND_SZ, unexpanded) value.
func String(root Root, path, name string) (string, bool) {
	typ, data, ok := queryValue(root, path, name)
	if !ok || (typ != regSZ && typ != 2) || len(data) < 2 {
		return "", ok && len(data) < 2
	}
	u := unsafe.Slice((*uint16)(unsafe.Pointer(&data[0])), len(data)/2)
	return syscall.UTF16ToString(u), true
}

// DWORD reads a REG_DWORD value.
func DWORD(root Root, path, name string) (uint32, bool) {
	typ, data, ok := queryValue(root, path, name)
	if !ok || typ != regDWORD || len(data) < 4 {
		return 0, false
	}
	return *(*uint32)(unsafe.Pointer(&data[0])), true
}
