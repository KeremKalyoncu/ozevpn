//go:build windows

package tray

import (
	"testing"
	"time"
	"unsafe"
)

func TestNotifyIconDataABISizeAndIconLoad(t *testing.T) {
	// Verify Windows x64 NOTIFYICONDATAW struct alignment/size matches Win32 ABI (976 bytes)
	if sz := unsafe.Sizeof(notifyIconData{}); sz != 976 {
		t.Fatalf("unexpected NOTIFYICONDATAW size: got %d, want 976", sz)
	}

	icons := []struct {
		name string
		raw  []byte
	}{
		{"ozevpn.ico", appICO},
		{"ozevpn-idle.ico", idleICO},
		{"ozevpn-connecting.ico", connectingICO},
		{"ozevpn-connected.ico", connectedICO},
	}
	for _, ic := range icons {
		h := createIconFromICOBytes(ic.raw, 16, 16)
		if h == 0 {
			t.Fatalf("failed to create Win32 HICON from embedded %s", ic.name)
		}
		procDestroyIcon.Call(h)
	}
}

// A second launch asks the running copy to open its panel; an older version does not answer.
func TestAskWindowOpensThePanel(t *testing.T) {
	opened := make(chan bool, 1)
	tr := Start(Options{OnOpenPanel: func() { opened <- true }})
	defer tr.Stop()
	var hwnd uintptr
	for end := time.Now().Add(3 * time.Second); hwnd == 0 && time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		tr.mu.Lock()
		hwnd = tr.hwnd
		tr.mu.Unlock()
	}
	if !askWindow(hwnd) {
		t.Fatal("the running copy did not answer")
	}
	select {
	case <-opened:
	case <-time.After(3 * time.Second):
		t.Fatal("the panel was not opened")
	}

	desktop, _, _ := user32.NewProc("GetDesktopWindow").Call()
	if askWindow(desktop) || askWindow(0) {
		t.Fatal("a window that does not know the request must count as no")
	}
}
