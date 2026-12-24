//go:build windows

// Package appwin gives the control panel window its own Windows identity.
//
// The panel opens as an Edge/Chrome --app window on a dedicated browser profile, so Windows
// treats it as a browser window: the taskbar groups it under Edge, shows the Edge logo until the
// page loads and then a blurry upscaled favicon, and pinning it pins Edge. The Brander finds the
// windows that belong to that dedicated profile and sets OzeVPN's AppUserModelID, relaunch
// command and a DPI-sized icon from the exe on them. It only touches visible top-level windows
// of a browser process whose command line names the OzeVPN profile directory.
package appwin

import (
	"encoding/binary"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"ozevpn/assets"
)

// AppID is OzeVPN's AppUserModelID; shortcuts created by the installer carry the same ID so the
// pinned shortcut and the panel window share one taskbar button.
const AppID = "KeremKalyoncu.OzeVPN"

const (
	chromeWindowClass = "Chrome_WidgetWin_1"
	appIconResourceID = 1 // ICON 1 in assets/ozevpn.rc

	wmGetIcon       = 0x007F
	wmSetIcon       = 0x0080
	iconSmall       = 0
	iconBig         = 1
	imageIcon       = 1
	smtoAbortIfHung = 0x0002

	processQueryLimitedInformation = 0x1000
	processCommandLineInformation  = 60
	statusInfoLengthMismatch       = 0xC0000004

	coinitApartmentThreaded = 0x2
	vtLPWStr                = 31

	idleInterval = 2 * time.Second
	fastInterval = 150 * time.Millisecond
	fastWindow   = 15 * time.Second
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	ntdll    = syscall.NewLazyDLL("ntdll.dll")

	procEnumWindows              = user32.NewProc("EnumWindows")
	procIsWindow                 = user32.NewProc("IsWindow")
	procIsWindowVisible          = user32.NewProc("IsWindowVisible")
	procGetClassNameW            = user32.NewProc("GetClassNameW")
	procGetWindowTextLengthW     = user32.NewProc("GetWindowTextLengthW")
	procGetWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	procSendMessageTimeoutW      = user32.NewProc("SendMessageTimeoutW")
	procLoadImageW               = user32.NewProc("LoadImageW")
	procCreateIconFromResEx      = user32.NewProc("CreateIconFromResourceEx")
	procGetDpiForWindow          = user32.NewProc("GetDpiForWindow")
	procGetModuleHandleW         = kernel32.NewProc("GetModuleHandleW")
	procOpenProcess              = kernel32.NewProc("OpenProcess")
	procCloseHandle              = kernel32.NewProc("CloseHandle")
	procSHGetPropertyStoreForWnd = shell32.NewProc("SHGetPropertyStoreForWindow")
	procCoInitializeEx           = ole32.NewProc("CoInitializeEx")
	procCoUninitialize           = ole32.NewProc("CoUninitialize")
	procNtQueryInformationProc   = ntdll.NewProc("NtQueryInformationProcess")

	// One callback for the process lifetime: syscall.NewCallback slots are never freed.
	enumMu      sync.Mutex
	enumFound   []uintptr
	enumWindows = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		enumFound = append(enumFound, hwnd)
		return 1
	})
)

type guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

type propertyKey struct {
	fmtid guid
	pid   uint32
}

// propVariant is the 24-byte PROPVARIANT layout on 64-bit Windows, holding a VT_LPWSTR.
type propVariant struct {
	vt   uint16
	_    [3]uint16
	val  *uint16
	_pad uintptr
}

type iPropertyStoreVtbl struct {
	QueryInterface uintptr
	AddRef         uintptr
	Release        uintptr
	GetCount       uintptr
	GetAt          uintptr
	GetValue       uintptr
	SetValue       uintptr
	Commit         uintptr
}

type iPropertyStore struct {
	vtbl *iPropertyStoreVtbl
}

var (
	iidIPropertyStore = guid{0x886D8EEB, 0x8CF2, 0x4446, [8]byte{0x8D, 0x02, 0xCD, 0xBA, 0x1D, 0xBD, 0xCF, 0x99}}
	appUserModelFmtID = guid{0x9F4C2855, 0x9F79, 0x4B39, [8]byte{0xA8, 0xD0, 0xE1, 0xD4, 0x2D, 0xE1, 0xD5, 0xF3}}

	pkeyRelaunchCommand     = propertyKey{appUserModelFmtID, 2}
	pkeyRelaunchIcon        = propertyKey{appUserModelFmtID, 3}
	pkeyRelaunchDisplayName = propertyKey{appUserModelFmtID, 4}
	pkeyAppUserModelID      = propertyKey{appUserModelFmtID, 5}
)

type iconPair struct{ big, small uintptr }

// Brander watches for panel windows and brands them; see the package comment.
type Brander struct {
	profile string // lower-cased browser profile directory that marks our windows
	exe     string
	kick    chan struct{}
	stop    chan struct{}
	once    sync.Once

	onClosed func()

	// Owned by the run goroutine.
	icons    map[uint32]iconPair // by window DPI; kept alive for the process lifetime
	branded  map[uintptr]bool
	pidMatch map[uint32]bool
}

// Start begins watching for windows of the browser profile in profileDir. onClosed, if not
// nil, runs each time the last panel window goes away.
func Start(profileDir string, onClosed func()) *Brander {
	exe, _ := os.Executable()
	b := &Brander{
		onClosed: onClosed,
		profile:  strings.ToLower(strings.TrimRight(profileDir, `\/`)),
		exe:      exe,
		kick:     make(chan struct{}, 1),
		stop:     make(chan struct{}),
		icons:    map[uint32]iconPair{},
		branded:  map[uintptr]bool{},
		pidMatch: map[uint32]bool{},
	}
	if b.profile == "" {
		return b
	}
	go b.run()
	return b
}

// Kick makes the watcher poll quickly for a while; call it right after opening the panel so the
// Edge logo is replaced before the user notices it.
func (b *Brander) Kick() {
	if b == nil {
		return
	}
	select {
	case b.kick <- struct{}{}:
	default:
	}
}

// Stop ends the watcher. Branded windows keep their identity.
func (b *Brander) Stop() {
	if b == nil {
		return
	}
	b.once.Do(func() { close(b.stop) })
}

func (b *Brander) run() {
	// COM (the window property store) needs an initialized apartment on a fixed OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if hr, _, _ := procCoInitializeEx.Call(0, coinitApartmentThreaded); int32(hr) >= 0 {
		defer procCoUninitialize.Call()
	}
	fastUntil := time.Time{}
	lastReset := time.Now()
	for {
		b.scan()
		if time.Since(lastReset) > 10*time.Minute {
			// PIDs are reused; re-check process command lines now and then.
			b.pidMatch = map[uint32]bool{}
			lastReset = time.Now()
		}
		wait := idleInterval
		if time.Now().Before(fastUntil) {
			wait = fastInterval
		}
		select {
		case <-b.stop:
			return
		case <-b.kick:
			fastUntil = time.Now().Add(fastWindow)
		case <-time.After(wait):
		}
	}
}

func (b *Brander) scan() {
	before := len(b.branded)
	for hwnd := range b.branded {
		if alive, _, _ := procIsWindow.Call(hwnd); alive == 0 {
			delete(b.branded, hwnd)
		}
	}
	for _, hwnd := range topLevelWindows() {
		if !b.isPanelWindow(hwnd) {
			continue
		}
		if !b.branded[hwnd] {
			if setIdentity(hwnd, b.exe) {
				b.branded[hwnd] = true
			}
		}
		b.ensureIcon(hwnd)
	}
	if lastPanelClosed(before, len(b.branded)) && b.onClosed != nil {
		b.onClosed()
	}
}

var (
	ownMu   sync.Mutex
	ownIcon = &Brander{icons: map[uint32]iconPair{}}
)

// Brand gives one of OzeVPN's own windows the same icon and taskbar button as the web panel.
func Brand(hwnd uintptr) {
	exe, _ := os.Executable()
	setIdentity(hwnd, exe)
	ownMu.Lock()
	defer ownMu.Unlock()
	ownIcon.ensureIcon(hwnd)
}

func topLevelWindows() []uintptr {
	enumMu.Lock()
	defer enumMu.Unlock()
	enumFound = enumFound[:0]
	_, _, _ = procEnumWindows.Call(enumWindows, 0)
	out := make([]uintptr, len(enumFound))
	copy(out, enumFound)
	return out
}

func (b *Brander) isPanelWindow(hwnd uintptr) bool {
	if v, _, _ := procIsWindowVisible.Call(hwnd); v == 0 {
		return false
	}
	if n, _, _ := procGetWindowTextLengthW.Call(hwnd); n == 0 {
		return false
	}
	if windowClass(hwnd) != chromeWindowClass {
		return false
	}
	var pid uint32
	_, _, _ = procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return false
	}
	match, ok := b.pidMatch[pid]
	if !ok {
		cmd, err := processCommandLine(pid)
		// Only cache definite answers; a transient failure is retried on the next scan.
		if err != nil {
			return false
		}
		match = cmdlineUsesProfile(cmd, b.profile)
		b.pidMatch[pid] = match
	}
	return match
}

func windowClass(hwnd uintptr) string {
	var buf [64]uint16
	n, _, _ := procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf[:n])
}

func processCommandLine(pid uint32) (string, error) {
	h, _, err := procOpenProcess.Call(processQueryLimitedInformation, 0, uintptr(pid))
	if h == 0 {
		return "", err
	}
	defer procCloseHandle.Call(h)
	size := uint32(4096)
	for attempt := 0; attempt < 4; attempt++ {
		buf := make([]byte, size)
		var need uint32
		st, _, _ := procNtQueryInformationProc.Call(h, processCommandLineInformation,
			uintptr(unsafe.Pointer(&buf[0])), uintptr(size), uintptr(unsafe.Pointer(&need)))
		if uint32(st) == statusInfoLengthMismatch && need > size {
			size = need
			continue
		}
		if st != 0 {
			return "", syscall.Errno(st)
		}
		// UNICODE_STRING{Length, MaximumLength uint16; Buffer *uint16}; Buffer points into buf.
		n := int(binary.LittleEndian.Uint16(buf[0:2])) / 2
		hdr := int(unsafe.Sizeof(uintptr(0))) * 2
		if hdr+n*2 > len(buf) {
			return "", syscall.EINVAL
		}
		u16 := unsafe.Slice((*uint16)(unsafe.Pointer(&buf[hdr])), n)
		return syscall.UTF16ToString(u16), nil
	}
	return "", syscall.EINVAL
}

// setIdentity sets the AppUserModelID and relaunch properties so the window groups and pins as
// OzeVPN (pinning starts OzeVPN.exe, which opens the panel) instead of Microsoft Edge.
func setIdentity(hwnd uintptr, exe string) bool {
	var store *iPropertyStore
	hr, _, _ := procSHGetPropertyStoreForWnd.Call(hwnd,
		uintptr(unsafe.Pointer(&iidIPropertyStore)), uintptr(unsafe.Pointer(&store)))
	if int32(hr) < 0 || store == nil {
		return false
	}
	defer syscall.SyscallN(store.vtbl.Release, uintptr(unsafe.Pointer(store)))

	// The relaunch properties are only honoured together with the ID, which is set last.
	if exe != "" {
		setString(store, &pkeyRelaunchCommand, `"`+exe+`"`)
		setString(store, &pkeyRelaunchIcon, exe+",-"+strconv.Itoa(appIconResourceID))
		setString(store, &pkeyRelaunchDisplayName, "OzeVPN")
	}
	ok := setString(store, &pkeyAppUserModelID, AppID)
	_, _, _ = syscall.SyscallN(store.vtbl.Commit, uintptr(unsafe.Pointer(store)))
	return ok
}

func setString(store *iPropertyStore, key *propertyKey, value string) bool {
	p, err := syscall.UTF16PtrFromString(value)
	if err != nil {
		return false
	}
	pv := propVariant{vt: vtLPWStr, val: p}
	hr, _, _ := syscall.SyscallN(store.vtbl.SetValue, uintptr(unsafe.Pointer(store)),
		uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(&pv)))
	runtime.KeepAlive(p)
	return int32(hr) >= 0
}

// ensureIcon gives the window the exe's icon at its own DPI; Chromium swaps in the favicon on
// every page load, so this is re-checked on each scan.
func (b *Brander) ensureIcon(hwnd uintptr) {
	dpi := uint32(96)
	if procGetDpiForWindow.Find() == nil {
		if d, _, _ := procGetDpiForWindow.Call(hwnd); d != 0 {
			dpi = uint32(d)
		}
	}
	icons, ok := b.icons[dpi]
	if !ok {
		icons = iconPair{big: loadAppIcon(int32(32 * dpi / 96)), small: loadAppIcon(int32(16 * dpi / 96))}
		b.icons[dpi] = icons
	}
	if icons.big == 0 {
		return
	}
	var cur uintptr
	r, _, _ := procSendMessageTimeoutW.Call(hwnd, wmGetIcon, iconBig, 0, smtoAbortIfHung, 500,
		uintptr(unsafe.Pointer(&cur)))
	if r == 0 || cur == icons.big {
		return
	}
	sendIcon(hwnd, iconBig, icons.big)
	if icons.small != 0 {
		sendIcon(hwnd, iconSmall, icons.small)
	}
}

func sendIcon(hwnd, which, icon uintptr) {
	var res uintptr
	_, _, _ = procSendMessageTimeoutW.Call(hwnd, wmSetIcon, which, icon, smtoAbortIfHung, 500,
		uintptr(unsafe.Pointer(&res)))
}

// loadAppIcon loads the exe's own icon resource at the given size, falling back to the embedded
// .ico (test binaries and builds without the resource file).
func loadAppIcon(size int32) uintptr {
	if mod, _, _ := procGetModuleHandleW.Call(0); mod != 0 {
		if h, _, _ := procLoadImageW.Call(mod, appIconResourceID, imageIcon, uintptr(size), uintptr(size), 0); h != 0 {
			return h
		}
	}
	return iconFromICO(assets.IconApp, size)
}

// iconFromICO picks the smallest .ico entry at least size pixels wide (else the largest).
func iconFromICO(ico []byte, size int32) uintptr {
	if len(ico) < 22 {
		return 0
	}
	count := int(binary.LittleEndian.Uint16(ico[4:6]))
	if count <= 0 || len(ico) < 6+count*16 {
		return 0
	}
	best, bestW := -1, 0
	for i := 0; i < count; i++ {
		w := int(ico[6+i*16])
		if w == 0 {
			w = 256
		}
		better := best < 0 ||
			(w >= int(size) && (bestW < int(size) || w < bestW)) ||
			(w < int(size) && bestW < int(size) && w > bestW)
		if better {
			best, bestW = i, w
		}
	}
	off := 6 + best*16
	n := binary.LittleEndian.Uint32(ico[off+8 : off+12])
	at := binary.LittleEndian.Uint32(ico[off+12 : off+16])
	if n == 0 || uint64(at)+uint64(n) > uint64(len(ico)) {
		return 0
	}
	h, _, _ := procCreateIconFromResEx.Call(uintptr(unsafe.Pointer(&ico[at])), uintptr(n), 1,
		0x00030000, uintptr(size), uintptr(size), 0)
	return h
}

// ClosePanel ends the browser processes that run the panel window, i.e. those whose command
// line names the OzeVPN profile directory. Used on quit and uninstall so no dead panel stays
// open and the profile folder is not locked. Returns how many processes were ended.
func ClosePanel(profileDir string) int {
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0
	}
	defer syscall.CloseHandle(snap)
	profile := strings.ToLower(strings.TrimRight(profileDir, `\/`))
	var pe syscall.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	closed := 0
	for err = syscall.Process32First(snap, &pe); err == nil; err = syscall.Process32Next(snap, &pe) {
		name := strings.ToLower(syscall.UTF16ToString(pe.ExeFile[:]))
		if name != "msedge.exe" && name != "chrome.exe" {
			continue
		}
		cmdline, cErr := processCommandLine(pe.ProcessID)
		if cErr != nil || !cmdlineUsesProfile(cmdline, profile) {
			continue
		}
		h, oErr := syscall.OpenProcess(syscall.PROCESS_TERMINATE, false, pe.ProcessID)
		if oErr != nil {
			continue
		}
		if syscall.TerminateProcess(h, 0) == nil {
			closed++
		}
		_ = syscall.CloseHandle(h)
	}
	return closed
}
