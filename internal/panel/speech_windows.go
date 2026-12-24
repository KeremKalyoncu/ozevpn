//go:build windows

package panel

import (
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

var (
	clsidAccPropServices = guid{0xb5f8350b, 0x0548, 0x48b1, [8]byte{0xa6, 0xee, 0x88, 0xbd, 0x00, 0xb4, 0xa5, 0xe7}}
	iidAccPropServices   = guid{0x6e26e776, 0x04f0, 0x495d, [8]byte{0x80, 0xe4, 0x33, 0x30, 0x35, 0x2e, 0x31, 0x69}}
	liveSetting          = guid{0xc12bcd8e, 0x2a8e, 0x4950, [8]byte{0x8a, 0xe7, 0x36, 0x25, 0x11, 0x1d, 0x58, 0xeb}}
)

const (
	objectClient       = 0xFFFFFFFC
	eventLiveChanged   = 0x8019
	accSetHwndProp     = 6
	variantInt         = 3
	livePolite         = 1
	inProcessServer    = 1
	countryNameMaxSize = 128
)

// makeLive marks a text whose changes a screen reader reads out on its own.
func (p *window) makeLive(hwnd uintptr) {
	if p.names == nil {
		_, _, _ = ole32.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&clsidAccPropServices)), 0, inProcessServer, uintptr(unsafe.Pointer(&iidAccPropServices)), uintptr(unsafe.Pointer(&p.names)))
		if p.names == nil {
			return
		}
	}
	polite := struct {
		kind  uint64
		value int64
		_     uint64
	}{variantInt, livePolite, 0}
	_ = p.names.call(accSetHwndProp, hwnd, objectClient, 0, uintptr(unsafe.Pointer(&liveSetting)), uintptr(unsafe.Pointer(&polite)))
}

// announce tells screen readers that a live text changed.
func announce(hwnd uintptr) {
	_, _, _ = user32.NewProc("NotifyWinEvent").Call(eventLiveChanged, hwnd, objectClient, 0)
}

var (
	icu          = syscall.NewLazyDLL("icuuc.dll") // part of Windows since 10 1703
	countryCache sync.Map
)

// countryNames returns a function that names an ISO country code in the panel's language.
func countryNames(language string) func(code string) string {
	return func(code string) string {
		key := language + "_" + strings.ToUpper(code)
		if name, ok := countryCache.Load(key); ok {
			return name.(string)
		}
		name := code
		if fn := icu.NewProc("uloc_getDisplayCountry"); fn.Find() == nil {
			locale, err1 := syscall.BytePtrFromString("und_" + strings.ToUpper(code))
			display, err2 := syscall.BytePtrFromString(language)
			var out [countryNameMaxSize]uint16
			var status int32
			if err1 == nil && err2 == nil {
				_, _, _ = fn.Call(uintptr(unsafe.Pointer(locale)), uintptr(unsafe.Pointer(display)), uintptr(unsafe.Pointer(&out)), countryNameMaxSize, uintptr(unsafe.Pointer(&status)))
				if s := syscall.UTF16ToString(out[:]); status <= 0 && s != "" {
					name = s
				}
			}
		}
		countryCache.Store(key, name)
		return name
	}
}
