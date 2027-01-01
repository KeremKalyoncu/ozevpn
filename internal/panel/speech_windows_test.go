//go:build windows

package panel

import (
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// reader looks at the window through UI Automation, the interface Narrator and NVDA use.
type reader struct {
	t   *testing.T
	uia *comObject
}

func newReader(t *testing.T) *reader {
	t.Helper()
	clsid := guid{0xff48dba4, 0x60ef, 0x4201, [8]byte{0xaa, 0x87, 0x54, 0x10, 0x3e, 0xef, 0x59, 0x4e}}
	iid := guid{0x30cbe57d, 0xd9d0, 0x452a, [8]byte{0xab, 0x13, 0x7a, 0xc5, 0xac, 0x48, 0x25, 0xee}}
	r := &reader{t: t}
	_, _, _ = ole32.NewProc("CoInitializeEx").Call(0, 0)
	hr, _, _ := ole32.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&clsid)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&r.uia)))
	if r.uia == nil {
		t.Skipf("no UI Automation here: 0x%08x", uint32(hr))
	}
	return r
}

const (
	uiaControlType = 30003
	uiaName        = 30005
	uiaFocusable   = 30009
	uiaValue       = 30045
	uiaLive        = 30135
	uiaButton      = 50000
	uiaComboBox    = 50003
	uiaText        = 50020
)

func (r *reader) property(c *control, id int) (number int, text string) {
	r.t.Helper()
	var element *comObject
	if err := r.uia.call(6, c.hwnd, uintptr(unsafe.Pointer(&element))); err != nil {
		r.t.Fatal(err)
	}
	defer element.release()
	var v struct {
		kind  uint16
		_     [3]uint16
		value [2]uint64
	}
	if err := element.call(10, uintptr(id), uintptr(unsafe.Pointer(&v))); err != nil {
		r.t.Fatal(err)
	}
	if v.kind == 8 { // a string
		return 0, syscall.UTF16ToString((*[512]uint16)(*(*unsafe.Pointer)(unsafe.Pointer(&v.value[0])))[:])
	}
	return int(int32(v.value[0])), ""
}

func TestScreenReaderSeesTheControls(t *testing.T) {
	f := open(t, "tr")
	f.tunnel.set("Connected")
	f.await("connects", func() bool { return windowText(f.win.titleText.hwnd) == "Bağlı" })
	f.await("finds open apps", func() bool { return windowText(f.win.openText.hwnd) != "" })
	r := newReader(t)
	for _, c := range []struct {
		*control
		kind, live  int
		name, value string
	}{
		{f.win.powerButtonControl, uiaButton, 0, "Bağlantıyı kes", ""},
		{f.win.titleText, uiaText, livePolite, "Bağlı", ""},
		{f.win.subText, uiaText, livePolite, windowText(f.win.subText.hwnd), ""},
		{f.win.latencyText, uiaText, livePolite, "Web gecikmesi: Ölçülmedi", ""},
		{f.win.scopeText, uiaText, 0, "Kapsam: Tüm sistem", ""},
		{f.win.choices[0], uiaComboBox, 0, "Discord, Türkiye'de engelli, açık", "Otomatik (moda göre)"},
	} {
		if kind, _ := r.property(c.control, uiaControlType); kind != c.kind {
			t.Errorf("%s: control type %d, want %d", c.name, kind, c.kind)
		}
		if _, name := r.property(c.control, uiaName); name != c.name {
			t.Errorf("name %q, want %q", name, c.name)
		}
		if live, _ := r.property(c.control, uiaLive); live != c.live {
			t.Errorf("%s: live setting %d, want %d", c.name, live, c.live)
		}
		if _, value := r.property(c.control, uiaValue); c.value != "" && value != c.value {
			t.Errorf("%s: value %q, want %q", c.name, value, c.value)
		}
		if focusable, _ := r.property(c.control, uiaFocusable); (focusable != 0) != (c.kind != uiaText) {
			t.Errorf("%s: focusable %v", c.name, focusable != 0)
		}
	}
}

var (
	heardMu   sync.Mutex
	heard     []string
	heardHook = syscall.NewCallback(func(_, _, hwnd, _, _, _, _ uintptr) uintptr {
		heardMu.Lock()
		defer heardMu.Unlock()
		heard = append(heard, windowText(hwnd))
		return 0
	})
)

func TestStateChangesAreAnnounced(t *testing.T) {
	heardMu.Lock()
	heard = nil
	heardMu.Unlock()
	f := open(t, "tr")
	f.await("button ready", f.ready)
	stop, stopped := make(chan struct{}), make(chan struct{})
	started := make(chan struct{})
	go func() { // events arrive on the message queue of the thread that asked for them
		defer close(stopped)
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		hook, _, _ := user32.NewProc("SetWinEventHook").Call(eventLiveChanged, eventLiveChanged, 0, heardHook, uintptr(syscall.Getpid()), 0, 0)
		close(started)
		var m message
		for {
			select {
			case <-stop:
				_, _, _ = user32.NewProc("UnhookWinEvent").Call(hook)
				return
			case <-time.After(5 * time.Millisecond):
				_, _, _ = user32.NewProc("PeekMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0, 1)
			}
		}
	}()
	<-started
	f.click(f.win.powerButtonControl)
	f.await("connects", func() bool { return windowText(f.win.titleText.hwnd) == "Bağlı" })
	time.Sleep(2500 * time.Millisecond) // the clock moves on, which must stay silent
	close(stop)
	<-stopped
	heardMu.Lock()
	defer heardMu.Unlock()
	counts := map[string]int{}
	for _, s := range heard {
		counts[s]++
	}
	if counts["Bağlanıyor…"] != 1 || counts["Bağlı"] != 1 || len(heard) > 6 { // off, connecting and on, each with its explanation
		t.Errorf("announced %q", heard)
	}
}
