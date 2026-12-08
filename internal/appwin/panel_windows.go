//go:build windows

package appwin

import (
	"runtime"
	"strings"
	"time"
	"unsafe"
)

var (
	procIsIconic                 = user32.NewProc("IsIconic")
	procShowWindow               = user32.NewProc("ShowWindow")
	procSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procBringWindowToTop         = user32.NewProc("BringWindowToTop")
	procAttachThreadInput        = user32.NewProc("AttachThreadInput")
	procPostMessageW             = user32.NewProc("PostMessageW")
	procGetCurrentThreadId       = kernel32.NewProc("GetCurrentThreadId")
	procAllowSetForegroundWindow = user32.NewProc("AllowSetForegroundWindow")
)

const (
	swShow    = 5
	swRestore = 9
	wmClose   = 0x0010
	asfwAny   = ^uintptr(0) // ASFW_ANY (DWORD -1)
)

// FindPanels returns the open panel windows: visible, titled top-level Chromium windows of a
// browser process whose command line uses the OzeVPN profile directory.
func FindPanels(profileDir string) []uintptr {
	profile := strings.ToLower(strings.TrimRight(profileDir, `\/`))
	if profile == "" {
		return nil
	}
	cache := map[uint32]bool{}
	var out []uintptr
	for _, hwnd := range topLevelWindows() {
		if v, _, _ := procIsWindowVisible.Call(hwnd); v == 0 {
			continue
		}
		if n, _, _ := procGetWindowTextLengthW.Call(hwnd); n == 0 {
			continue
		}
		if windowClass(hwnd) != chromeWindowClass {
			continue
		}
		var pid uint32
		_, _, _ = procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid == 0 {
			continue
		}
		match, ok := cache[pid]
		if !ok {
			cmd, err := processCommandLine(pid)
			match = err == nil && cmdlineUsesProfile(cmd, profile)
			cache[pid] = match
		}
		if match {
			out = append(out, hwnd)
		}
	}
	return out
}

// FocusPanel brings an already open panel window to the front (restoring it when minimized)
// and reports whether there was one.
func FocusPanel(profileDir string) bool {
	wins := FindPanels(profileDir)
	if len(wins) == 0 {
		return false
	}
	focusWindow(wins[0])
	return true
}

// focusWindow restores and activates hwnd. Windows only lets the process that received the
// last input (a tray click, a launch from Explorer) take the foreground; when that is not us
// anymore, attaching to the foreground thread's input queue for the call is the standard way.
func focusWindow(hwnd uintptr) {
	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		_, _, _ = procShowWindow.Call(hwnd, swRestore)
	} else {
		_, _, _ = procShowWindow.Call(hwnd, swShow)
	}
	if ok, _, _ := procSetForegroundWindow.Call(hwnd); ok != 0 {
		return
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	fg, _, _ := procGetForegroundWindow.Call()
	if fg == 0 {
		return
	}
	fgThread, _, _ := procGetWindowThreadProcessId.Call(fg, 0)
	self, _, _ := procGetCurrentThreadId.Call()
	if fgThread != 0 && fgThread != self {
		_, _, _ = procAttachThreadInput.Call(self, fgThread, 1)
		defer procAttachThreadInput.Call(self, fgThread, 0)
	}
	_, _, _ = procBringWindowToTop.Call(hwnd)
	_, _, _ = procSetForegroundWindow.Call(hwnd)
}

// ClosePanelWindows asks open panel windows to close (as the window's X button would), so no
// dead panel stays on screen after OzeVPN exits. Returns how many were asked.
func ClosePanelWindows(profileDir string) int {
	wins := FindPanels(profileDir)
	for _, hwnd := range wins {
		_, _, _ = procPostMessageW.Call(hwnd, wmClose, 0, 0)
	}
	return len(wins)
}

// AllowForeground lets any process (the elevated instance, or the browser it starts) take the
// foreground right after this one, which holds the right because the user just launched it.
func AllowForeground() {
	_, _, _ = procAllowSetForegroundWindow.Call(asfwAny)
}

// WaitPanel waits up to timeout for a panel window to appear and focuses it.
func WaitPanel(profileDir string, timeout time.Duration) bool {
	for end := time.Now().Add(timeout); ; {
		if FocusPanel(profileDir) {
			return true
		}
		if time.Now().After(end) {
			return false
		}
		time.Sleep(200 * time.Millisecond)
	}
}
