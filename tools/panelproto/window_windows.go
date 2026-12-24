//go:build windows

package main

import (
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"ozevpn/internal/config"
)

const (
	wmDestroy     = 0x0002
	wmClose       = 0x0010
	wmSetFont     = 0x0030
	wmCommand     = 0x0111
	wmCtlEdit     = 0x0133
	wmCtlListBox  = 0x0134
	wmCtlButton   = 0x0135
	wmCtlStatic   = 0x0138
	wmDPIChanged  = 0x02E0
	wmRefresh     = 0x8001 // state changed in the background
	cbAddString   = 0x0143
	cbGetCurSel   = 0x0147
	cbSetCurSel   = 0x014E
	cbnSelChange  = 1
	wsChild       = 0x40000000 | 0x10000000 // visible
	wsTabStop     = 0x00010000
	wsWindow      = 0x00CA0000 | 0x02000000 // caption, system menu, minimize; clip children
	cbsDropDown   = 0x0003 | 0x00200000     // a fixed list with a scroll bar
	idConnect     = 100
	idTest        = 101
	idFirstChoice = 200
	width         = 440
	className     = "OzeVPNPanelProto"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	uxtheme  = syscall.NewLazyDLL("uxtheme.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")

	createWindow  = user32.NewProc("CreateWindowExW")
	defWindowProc = user32.NewProc("DefWindowProcW")
	sendMessage   = user32.NewProc("SendMessageW")
	postMessage   = user32.NewProc("PostMessageW")
	setWindowText = user32.NewProc("SetWindowTextW")
	setWindowPos  = user32.NewProc("SetWindowPos")
	enableWindow  = user32.NewProc("EnableWindow")
	setFocus      = user32.NewProc("SetFocus")
	getFocus      = user32.NewProc("GetFocus")
	getDPI        = user32.NewProc("GetDpiForWindow")
	setTheme      = uxtheme.NewProc("SetWindowTheme")
	createBrush   = gdi32.NewProc("CreateSolidBrush")
	createFont    = gdi32.NewProc("CreateFontW")
	deleteObject  = gdi32.NewProc("DeleteObject")
)

type wndClass struct {
	size, style            uint32
	proc                   uintptr
	clsExtra, wndExtra     int32
	instance, icon, cursor uintptr
	background             uintptr
	menu, name             *uint16
	iconSmall              uintptr
}

type message struct {
	hwnd           uintptr
	id             uint32
	wParam, lParam uintptr
	time           uint32
	x, y           int32
}

// wide must be converted to uintptr inside the call that uses it, or the garbage collector may
// free the string first.
func wide(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func rgb(hex uint32) uintptr { return uintptr(hex>>16 | hex&0xff00 | hex&0xff<<16) } // COLORREF is BGR

// control is a child window with its place in 96-DPI units.
type control struct {
	hwnd       uintptr
	x, y, w, h int
	bold       bool
}

// panel belongs to the thread that created it. Background goroutines only write the fields under
// mu and post wmRefresh.
type panel struct {
	api  *client
	text texts
	dark bool

	hwnd                                 uintptr
	fonts                                [2]uintptr
	brush                                uintptr
	controls                             []control
	stateText, speedText, latencyText    uintptr
	connectButton, testButton, errorText uintptr
	choices                              []uintptr
	services                             []config.Service

	mu       sync.Mutex
	status   status
	err      error
	latency  int64
	busy     bool
	failed   bool
	shown    map[uintptr]string
	jobs     chan func() error
	stopPoll chan struct{}
}

// useThemedControls loads version 6 of the common controls; without it buttons look like 1998.
// The manifest inside shell32.dll is the usual way to get it without one of our own.
func useThemedControls() {
	type actCtx struct {
		size, flags uint32
		source      *uint16
		arch, lang  uint16
		dir         *uint16
		resource    uintptr
		app         *uint16
		module      uintptr
	}
	shell, _ := syscall.UTF16PtrFromString("shell32.dll")
	var dir [260]uint16
	_, _, _ = kernel32.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&dir[0])), uintptr(len(dir)))
	c := actCtx{flags: 0x4 | 0x8 | 0x10, source: shell, dir: &dir[0], resource: 124}
	c.size = uint32(unsafe.Sizeof(c))
	_, _, _ = kernel32.NewProc("CreateActCtxW").Call(uintptr(unsafe.Pointer(&c)))
	icc := [2]uint32{8, 0x4000}
	_, _, _ = comctl32.NewProc("InitCommonControlsEx").Call(uintptr(unsafe.Pointer(&icc)))
}

func newPanel(url, lang string, dark bool) (*panel, error) {
	runtime.LockOSThread()
	t, ok := langs[lang]
	if !ok {
		return nil, fmt.Errorf("unknown language %q", lang)
	}
	p := &panel{api: newClient(url), text: t, dark: dark, shown: map[uintptr]string{}, jobs: make(chan func() error, 64), stopPoll: make(chan struct{})}
	services, routes, err := p.api.services()
	if err != nil {
		return nil, err
	}
	p.services = services

	_, _, _ = user32.NewProc("SetProcessDpiAwarenessContext").Call(^uintptr(3)) // per monitor v2
	useThemedControls()
	if dark && uxtheme.Load() == nil {
		// Ordinal 135, SetPreferredAppMode, is undocumented but is the only way to get dark
		// drop-down lists.
		if f, _, _ := kernel32.NewProc("GetProcAddress").Call(uxtheme.Handle(), 135); f != 0 {
			_, _, _ = syscall.SyscallN(f, 2)
		}
	}
	p.brush, _, _ = createBrush.Call(rgb(p.color(0x0f141d, 0xf2f5f9)))
	cursor, _, _ := user32.NewProc("LoadCursorW").Call(0, 32512)
	name, _ := syscall.UTF16PtrFromString(className)
	class := wndClass{proc: syscall.NewCallback(p.proc), cursor: cursor, background: p.brush, name: name}
	class.size = uint32(unsafe.Sizeof(class))
	_, _, _ = user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&class)))

	p.hwnd, _, err = createWindow.Call(0x10000, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(wide(t.title))), wsWindow, 0x80000000, 0x80000000, width, 400, 0, 0, 0, 0)
	if p.hwnd == 0 {
		return nil, fmt.Errorf("window: %w", err)
	}
	if dark {
		on := int32(1)
		_, _, _ = dwmapi.NewProc("DwmSetWindowAttribute").Call(p.hwnd, 20, uintptr(unsafe.Pointer(&on)), 4)
	}
	p.build(routes)
	p.layout()
	p.refresh()
	return p, nil
}

func (p *panel) color(dark, light uint32) uint32 {
	if p.dark {
		return dark
	}
	return light
}

func (p *panel) add(class, text string, style uintptr, id, x, y, w, h int, bold bool) uintptr {
	hwnd, _, _ := createWindow.Call(0, uintptr(unsafe.Pointer(wide(class))), uintptr(unsafe.Pointer(wide(text))), wsChild|style, 0, 0, 0, 0, p.hwnd, uintptr(id), 0, 0)
	if p.dark {
		theme := "DarkMode_Explorer"
		if class == "COMBOBOX" {
			theme = "DarkMode_CFD"
		}
		_, _, _ = setTheme.Call(hwnd, uintptr(unsafe.Pointer(wide(theme))), 0)
	}
	p.controls = append(p.controls, control{hwnd, x, y, w, h, bold})
	return hwnd
}

func (p *panel) build(routes map[string]config.Route) {
	p.stateText = p.add("STATIC", "", 0, 0, 20, 18, 400, 28, true)
	p.speedText = p.add("STATIC", "", 0, 0, 20, 50, 400, 20, false)
	p.latencyText = p.add("STATIC", "", 0, 0, 20, 74, 400, 20, false)
	p.connectButton = p.add("BUTTON", p.text.connect, wsTabStop|1, idConnect, 20, 104, 196, 36, false)
	p.testButton = p.add("BUTTON", p.text.test, wsTabStop, idTest, 224, 104, 196, 36, false)
	p.errorText = p.add("STATIC", "", 0, 0, 20, 146, 400, 20, false)
	p.add("STATIC", p.text.services, 0, 0, 20, 172, 400, 26, true)
	for i, s := range p.services {
		name := s.Name
		if s.ID == "browsers" {
			name = p.text.browsers
		}
		y := 206 + i*34
		// The label comes right before its list, which is how Windows names the list for
		// screen readers.
		p.add("STATIC", name, 0, 0, 20, y+4, 180, 22, false)
		box := p.add("COMBOBOX", "", wsTabStop|cbsDropDown, idFirstChoice+i, 210, y, 210, 220, false)
		for n, r := range append([]config.Route{config.RouteAuto}, s.Routes...) {
			_, _, _ = sendMessage.Call(box, cbAddString, 0, uintptr(unsafe.Pointer(wide(p.text.routes[r]))))
			if r == routes[s.ID] {
				_, _, _ = sendMessage.Call(box, cbSetCurSel, uintptr(n), 0)
			}
		}
		p.choices = append(p.choices, box)
	}
}

// layout places everything for the current monitor's DPI.
func (p *panel) layout() {
	dpi, _, _ := getDPI.Call(p.hwnd)
	px := func(v int) uintptr { return uintptr(v * int(dpi) / 96) }
	old := p.fonts
	for i, spec := range [2][2]int{{15, 400}, {20, 700}} {
		p.fonts[i], _, _ = createFont.Call(-px(spec[0]), 0, 0, 0, uintptr(spec[1]), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide("Segoe UI"))))
	}
	for _, c := range p.controls {
		font := p.fonts[0]
		if c.bold {
			font = p.fonts[1]
		}
		_, _, _ = sendMessage.Call(c.hwnd, wmSetFont, font, 1)
		_, _, _ = setWindowPos.Call(c.hwnd, 0, px(c.x), px(c.y), px(c.w), px(c.h), 0x4|0x10)
	}
	for _, f := range old {
		if f != 0 {
			_, _, _ = deleteObject.Call(f)
		}
	}
	rect := [4]int32{0, 0, int32(px(width)), int32(px(206 + len(p.services)*34 + 14))}
	_, _, _ = user32.NewProc("AdjustWindowRectExForDpi").Call(uintptr(unsafe.Pointer(&rect)), wsWindow, 0, 0, dpi)
	_, _, _ = setWindowPos.Call(p.hwnd, 0, 0, 0, uintptr(rect[2]-rect[0]), uintptr(rect[3]-rect[1]), 0x2|0x4|0x10)
}

func (p *panel) setText(hwnd uintptr, s string) {
	if p.shown[hwnd] != s { // rewriting the same text flickers and makes screen readers repeat it
		p.shown[hwnd] = s
		_, _, _ = setWindowText.Call(hwnd, uintptr(unsafe.Pointer(wide(s))))
	}
}

func (p *panel) refresh() {
	p.mu.Lock()
	st, err, latency, busy, failed := p.status, p.err, p.latency, p.busy, p.failed
	p.mu.Unlock()
	p.setText(p.stateText, p.text.state(st, err))
	p.setText(p.speedText, fmt.Sprintf(p.text.speed, rate(st.Down), rate(st.Up)))
	if latency > 0 {
		p.setText(p.latencyText, fmt.Sprintf(p.text.latency, latency))
	} else {
		p.setText(p.latencyText, p.text.noLatency)
	}
	label := p.text.connect
	if st.State == "connected" {
		label = p.text.disconnect
	}
	p.setText(p.connectButton, label)
	note := ""
	if failed {
		note = p.text.failed
	}
	p.setText(p.errorText, note)
	focus, _, _ := getFocus.Call()
	for _, b := range []uintptr{p.connectButton, p.testButton} {
		on := uintptr(1)
		if busy || err != nil {
			on = 0
		}
		was, _, _ := user32.NewProc("IsWindowEnabled").Call(b)
		if was != on {
			if on == 0 && focus == b {
				// A disabled control that keeps the focus swallows the keyboard.
				_, _, _ = setFocus.Call(p.choices[0])
			}
			_, _, _ = enableWindow.Call(b, on)
		}
	}
}

func (p *panel) update(fn func()) {
	p.mu.Lock()
	fn()
	p.mu.Unlock()
	_, _, _ = postMessage.Call(p.hwnd, wmRefresh, 0, 0)
}

func (p *panel) do(job func() error) {
	p.mu.Lock()
	p.busy = true
	p.mu.Unlock()
	p.refresh()
	p.jobs <- job
}

func (p *panel) work() {
	for job := range p.jobs {
		err := job()
		st, stErr := p.api.status()
		p.update(func() { p.busy, p.failed, p.status, p.err = false, err != nil, st, stErr })
	}
}

func (p *panel) poll() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		st, err := p.api.status()
		p.update(func() { p.status, p.err = st, err })
		select {
		case <-p.stopPoll:
			return
		case <-t.C:
		}
	}
}

func (p *panel) command(id, code int) {
	switch {
	case id == idConnect:
		p.mu.Lock()
		connect := p.status.State != "connected"
		p.mu.Unlock()
		p.do(func() error { return p.api.toggle(connect) })
	case id == idTest:
		p.do(func() error {
			ms, err := p.api.latency()
			p.update(func() { p.latency = ms })
			return err
		})
	case id >= idFirstChoice && code == cbnSelChange:
		i := id - idFirstChoice
		n, _, _ := sendMessage.Call(p.choices[i], cbGetCurSel, 0, 0)
		s := p.services[i]
		route := append([]config.Route{config.RouteAuto}, s.Routes...)[n]
		p.do(func() error { return p.api.setRoute(s.ID, route) })
	}
}

func (p *panel) proc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmCommand:
		p.command(int(wParam&0xffff), int(wParam>>16&0xffff))
		return 0
	case wmRefresh:
		p.refresh()
		return 0
	case wmDPIChanged:
		p.layout()
		return 0
	case wmCtlStatic, wmCtlButton, wmCtlEdit, wmCtlListBox:
		color := p.color(0xeef2f7, 0x0b1220)
		if lParam == p.errorText {
			color = p.color(0xf87171, 0xbe123c)
		}
		_, _, _ = gdi32.NewProc("SetTextColor").Call(wParam, rgb(color))
		_, _, _ = gdi32.NewProc("SetBkColor").Call(wParam, rgb(p.color(0x0f141d, 0xf2f5f9)))
		return p.brush
	case wmDestroy:
		_, _, _ = user32.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, msg, wParam, lParam)
	return r
}

// run shows the window and returns when it is closed.
func (p *panel) run() {
	go p.work()
	go p.poll()
	_, _, _ = user32.NewProc("ShowWindow").Call(p.hwnd, 1)
	_, _, _ = setFocus.Call(p.connectButton)
	getMessage, isDialog := user32.NewProc("GetMessageW"), user32.NewProc("IsDialogMessageW")
	translate, dispatch := user32.NewProc("TranslateMessage"), user32.NewProc("DispatchMessageW")
	var m message
	for {
		if r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0); int32(r) <= 0 {
			break
		}
		// Gives Tab, Enter and Alt+letter without any code of our own.
		if r, _, _ := isDialog.Call(p.hwnd, uintptr(unsafe.Pointer(&m))); r == 0 {
			_, _, _ = translate.Call(uintptr(unsafe.Pointer(&m)))
			_, _, _ = dispatch.Call(uintptr(unsafe.Pointer(&m)))
		}
	}
	close(p.stopPoll)
	close(p.jobs)
	// The class holds this panel's window procedure, so a second window needs a new one.
	_, _, _ = user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(wide(className))), 0)
}
