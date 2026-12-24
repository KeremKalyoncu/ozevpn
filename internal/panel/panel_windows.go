//go:build windows

package panel

import (
	"fmt"
	"log/slog"
	"runtime"
	"slices"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"ozevpn/internal/appwin"
	"ozevpn/internal/config"
	"ozevpn/internal/winapi"
)

const (
	wmDestroy     = 0x0002
	wmActivate    = 0x0006
	wmClose       = 0x0010
	wmSetFont     = 0x0030
	wmCommand     = 0x0111
	wmTimer       = 0x0113
	wmCtlEdit     = 0x0133
	wmCtlListBox  = 0x0134
	wmCtlButton   = 0x0135
	wmCtlStatic   = 0x0138
	wmDPIChanged  = 0x02E0
	wmRefresh     = 0x8001 // state changed in the background
	cbAddString   = 0x0143
	cbGetCurSel   = 0x0147
	cbSetCurSel   = 0x014E
	cbDropped     = 0x0157
	cbnSelChange  = 1
	wsChild       = 0x40000000 | 0x10000000 // visible
	wsTabStop     = 0x00010000
	wsWindow      = 0x00CA0000 | 0x02000000 // caption, system menu, minimize; clip children
	cbsDropDown   = 0x0003 | 0x00200000     // a fixed list with a scroll bar
	idConnect     = 100
	idTest        = 101
	idMore        = 102
	idFirstChoice = 200
	width         = 440 // of one column, in 96-DPI units
	rowsTop       = 224
	rowHeight     = 34
	className     = "OzeVPNPanel"

	// Arrow keys step through a closed list one entry at a time, and every applied route restarts
	// sing-box, so a choice is applied only once it has rested.
	choiceDelayMS = 700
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

// Options configures the window.
type Options struct {
	URL, Token string // the local API
	OnAdvanced func() // "More settings"
	OnClosed   func()
}

// Panel opens the window when asked; there is at most one.
type Panel struct {
	opts Options
	mu   sync.Mutex
	win  *window
}

// New prepares the panel without opening anything.
func New(o Options) *Panel { return &Panel{opts: o} }

// Show opens the window, or brings the open one to the front.
func (p *Panel) Show() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.win == nil {
		ready := make(chan error)
		go p.run(ready)
		if err := <-ready; err != nil {
			return err
		}
	}
	appwin.Focus(p.win.hwnd)
	return nil
}

// Close asks an open window to close, as its X button would.
func (p *Panel) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.win != nil {
		_, _, _ = postMessage.Call(p.win.hwnd, wmClose, 0, 0)
	}
}

func (p *Panel) run(ready chan<- error) {
	// Never unlocked: Windows then ends the thread together with its DPI and window state.
	runtime.LockOSThread()
	w, err := newWindow(p.opts)
	if err == nil {
		p.win = w // Show holds mu until ready is answered
	}
	ready <- err
	if err != nil {
		return
	}
	w.loop()
	p.mu.Lock()
	p.win = nil
	p.mu.Unlock()
	if p.opts.OnClosed != nil {
		p.opts.OnClosed()
	}
}

// window belongs to the thread that created it. Background goroutines only write the fields under
// mu and post wmRefresh.
type window struct {
	api      *client
	text     texts
	dark     bool
	contrast bool // a Windows contrast theme is on: keep the system's own colors
	advanced func()

	hwnd                                             uintptr
	fonts                                            [2]uintptr
	brush                                            uintptr
	controls                                         []control
	stateText, speedText, latencyText                uintptr
	connectButton, testButton, moreButton, errorText uintptr
	choices                                          []uintptr
	resting                                          map[int]bool // changed by the user, not applied yet
	services                                         []config.Service
	shown                                            map[uintptr]string

	mu       sync.Mutex
	status   status
	err      error // of the last status call
	latency  int64
	pending  int
	failed   error
	routes   map[string]config.Route
	jobs     chan func() error
	wake     chan struct{} // the window was activated: the web panel may have changed the routes
	stopPoll chan struct{}
}

// current is the one open window. Windows callbacks cannot be freed, so all windows share one.
var (
	current    *window
	windowProc = syscall.NewCallback(func(hwnd, msg, wParam, lParam uintptr) uintptr {
		if w := current; w != nil && (w.hwnd == 0 || w.hwnd == hwnd) {
			return w.proc(hwnd, msg, wParam, lParam)
		}
		r, _, _ := defWindowProc.Call(hwnd, msg, wParam, lParam)
		return r
	})
	themedControls = sync.OnceFunc(useThemedControls)
)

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

func highContrast() bool {
	type info struct {
		size, flags uint32
		scheme      *uint16
	}
	var i info
	i.size = uint32(unsafe.Sizeof(i))
	r, _, _ := user32.NewProc("SystemParametersInfoW").Call(0x42, uintptr(i.size), uintptr(unsafe.Pointer(&i)), 0)
	return r != 0 && i.flags&1 != 0
}

func newWindow(o Options) (*window, error) {
	p := &window{
		api: newClient(o.URL, o.Token), advanced: o.OnAdvanced, contrast: highContrast(),
		resting: map[int]bool{}, shown: map[uintptr]string{},
		jobs: make(chan func() error, 64), wake: make(chan struct{}, 1), stopPoll: make(chan struct{}),
	}
	cfg, err := p.api.config()
	if err != nil {
		return nil, err
	}
	if p.services, err = p.api.services(); err != nil {
		return nil, err
	}
	p.routes = cfg.ServiceRoutes
	p.text = langs["tr"]
	if cfg.Language == "en" {
		p.text = langs["en"]
	}
	light, _ := winapi.DWORD(winapi.CurrentUser, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "AppsUseLightTheme")
	p.dark = light == 0 && !p.contrast

	// Only this thread, not the process: the tray window already runs with its own setting.
	_, _, _ = user32.NewProc("SetThreadDpiAwarenessContext").Call(^uintptr(3)) // per monitor v2
	themedControls()
	if p.dark && uxtheme.Load() == nil {
		// Ordinal 135, SetPreferredAppMode, is undocumented but is the only way to get dark
		// drop-down lists.
		if f, _, _ := kernel32.NewProc("GetProcAddress").Call(uxtheme.Handle(), 135); f != 0 {
			_, _, _ = syscall.SyscallN(f, 1) // follow the Windows setting
		}
	}
	background := uintptr(16) // COLOR_BTNFACE + 1
	if !p.contrast {
		p.brush, _, _ = createBrush.Call(rgb(p.color(0x0f141d, 0xf2f5f9)))
		background = p.brush
	}
	cursor, _, _ := user32.NewProc("LoadCursorW").Call(0, 32512)
	class := wndClass{proc: windowProc, cursor: cursor, background: background, name: wide(className)}
	class.size = uint32(unsafe.Sizeof(class))
	_, _, _ = user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&class)))

	current = p
	p.hwnd, _, err = createWindow.Call(0x10000, uintptr(unsafe.Pointer(wide(className))), uintptr(unsafe.Pointer(wide("OzeVPN"))), wsWindow, 0x80000000, 0x80000000, width, 400, 0, 0, 0, 0)
	if p.hwnd == 0 {
		p.release()
		return nil, fmt.Errorf("window: %w", err)
	}
	if p.dark {
		on := int32(1)
		_, _, _ = dwmapi.NewProc("DwmSetWindowAttribute").Call(p.hwnd, 20, uintptr(unsafe.Pointer(&on)), 4)
	}
	appwin.Brand(p.hwnd)
	p.build()
	p.layout()
	p.refresh()
	return p, nil
}

// release frees what the window does not free itself.
func (p *window) release() {
	current = nil
	// The class keeps its background brush, which belongs to this window's theme.
	_, _, _ = user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(wide(className))), 0)
	for _, h := range []uintptr{p.fonts[0], p.fonts[1], p.brush} {
		if h != 0 {
			_, _, _ = deleteObject.Call(h)
		}
	}
}

func (p *window) color(dark, light uint32) uint32 {
	if p.dark {
		return dark
	}
	return light
}

func (p *window) add(class, text string, style uintptr, id, x, y, w, h int, bold bool) uintptr {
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

func (p *window) build() {
	p.stateText = p.add("STATIC", "", 0, 0, 20, 18, 400, 28, true)
	p.speedText = p.add("STATIC", "", 0, 0, 20, 50, 400, 20, false)
	p.latencyText = p.add("STATIC", "", 0, 0, 20, 74, 400, 20, false)
	p.connectButton = p.add("BUTTON", p.text.connect, wsTabStop|1, idConnect, 20, 104, 196, 36, false)
	p.testButton = p.add("BUTTON", p.text.test, wsTabStop, idTest, 224, 104, 196, 36, false)
	p.errorText = p.add("STATIC", "", 0, 0, 20, 146, 400, 38, false)
	p.add("STATIC", p.text.services, 0, 0, 20, 190, 230, 28, true)
	p.moreButton = p.add("BUTTON", p.text.more, wsTabStop, idMore, 250, 188, 170, 30, false)
	for i, s := range p.services {
		name := s.Name
		if s.ID == "browsers" {
			name = p.text.browsers
		}
		y := rowsTop + i*rowHeight
		// The label comes right before its list, which is how Windows names the list for
		// screen readers.
		p.add("STATIC", name, 0, 0, 20, y+4, 180, 22, false)
		box := p.add("COMBOBOX", "", wsTabStop|cbsDropDown, idFirstChoice+i, 210, y, 210, 220, false)
		for _, r := range offered(s) {
			_, _, _ = sendMessage.Call(box, cbAddString, 0, uintptr(unsafe.Pointer(wide(p.text.routes[r]))))
		}
		p.choices = append(p.choices, box)
	}
}

// offered are the entries of a service's list, in order.
func offered(s config.Service) []config.Route {
	return append([]config.Route{config.RouteAuto}, s.Routes...)
}

// columns are 2 when one column of services would not fit the screen's height.
func columns(rows, dpi, workHeight int) int {
	if (rowsTop+rows*rowHeight+60)*dpi/96 > workHeight {
		return 2
	}
	return 1
}

// layout places everything for the current monitor's DPI.
func (p *window) layout() {
	dpi, _, _ := getDPI.Call(p.hwnd)
	px := func(v int) uintptr { return uintptr(v * int(dpi) / 96) }
	var screen struct {
		size       uint32
		full, work [4]int32
		flags      uint32
	}
	screen.size = uint32(unsafe.Sizeof(screen))
	monitor, _, _ := user32.NewProc("MonitorFromWindow").Call(p.hwnd, 2)
	_, _, _ = user32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&screen)))
	cols := columns(len(p.services), int(dpi), int(screen.work[3]-screen.work[1]))
	perCol := (len(p.services) + cols - 1) / cols
	old := p.fonts
	for i, spec := range [2][2]int{{15, 400}, {20, 700}} {
		p.fonts[i], _, _ = createFont.Call(-px(spec[0]), 0, 0, 0, uintptr(spec[1]), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide("Segoe UI"))))
	}
	for _, c := range p.controls {
		font := p.fonts[0]
		if c.bold {
			font = p.fonts[1]
		}
		if row := (c.y - rowsTop) / rowHeight; c.y >= rowsTop && row >= perCol {
			c.x, c.y = c.x+width-20, c.y-perCol*rowHeight
		}
		_, _, _ = sendMessage.Call(c.hwnd, wmSetFont, font, 1)
		_, _, _ = setWindowPos.Call(c.hwnd, 0, px(c.x), px(c.y), px(c.w), px(c.h), 0x4|0x10)
	}
	for _, f := range old {
		if f != 0 {
			_, _, _ = deleteObject.Call(f)
		}
	}
	rect := [4]int32{0, 0, int32(px(cols*(width-20) + 20)), int32(px(rowsTop + perCol*rowHeight + 14))}
	_, _, _ = user32.NewProc("AdjustWindowRectExForDpi").Call(uintptr(unsafe.Pointer(&rect)), wsWindow, 0, 0, dpi)
	_, _, _ = setWindowPos.Call(p.hwnd, 0, 0, 0, uintptr(rect[2]-rect[0]), uintptr(rect[3]-rect[1]), 0x2|0x4|0x10)
}

func (p *window) setText(hwnd uintptr, s string) {
	if p.shown[hwnd] != s { // rewriting the same text flickers and makes screen readers repeat it
		p.shown[hwnd] = s
		_, _, _ = setWindowText.Call(hwnd, uintptr(unsafe.Pointer(wide(s))))
	}
}

func (p *window) refresh() {
	p.mu.Lock()
	st, err, latency, busy, failed, routes := p.status, p.err, p.latency, p.pending > 0, p.failed, p.routes
	p.mu.Unlock()
	p.setText(p.stateText, p.text.state(st, err))
	p.setText(p.speedText, fmt.Sprintf(p.text.speed, rate(st.Down), rate(st.Up)))
	if latency > 0 {
		p.setText(p.latencyText, fmt.Sprintf(p.text.latency, latency))
	} else {
		p.setText(p.latencyText, p.text.noLatency)
	}
	label := p.text.connect
	if st.connected() {
		label = p.text.disconnect
	}
	p.setText(p.connectButton, label)
	p.setText(p.errorText, p.text.failure(failed))
	if !busy {
		p.showRoutes(routes)
	}
	focus, _, _ := getFocus.Call()
	for _, b := range []uintptr{p.connectButton, p.testButton} {
		on := uintptr(1)
		if busy || err != nil || st.connecting() || st.State == "" {
			on = 0
		}
		was, _, _ := user32.NewProc("IsWindowEnabled").Call(b)
		if was != on {
			if on == 0 && focus == b {
				// A disabled control that keeps the focus swallows the keyboard.
				_, _, _ = setFocus.Call(p.moreButton)
			}
			_, _, _ = enableWindow.Call(b, on)
		}
	}
}

// showRoutes selects the saved routes, except in a list the user is working with.
func (p *window) showRoutes(routes map[string]config.Route) {
	for i, s := range p.services {
		want := uintptr(max(0, slices.Index(offered(s), routes[s.ID])))
		have, _, _ := sendMessage.Call(p.choices[i], cbGetCurSel, 0, 0)
		if open, _, _ := sendMessage.Call(p.choices[i], cbDropped, 0, 0); have != want && open == 0 && !p.resting[i] {
			_, _, _ = sendMessage.Call(p.choices[i], cbSetCurSel, want, 0)
		}
	}
}

func (p *window) update(fn func()) {
	p.mu.Lock()
	fn()
	p.mu.Unlock()
	_, _, _ = postMessage.Call(p.hwnd, wmRefresh, 0, 0)
}

func (p *window) do(job func() error) {
	p.mu.Lock()
	p.pending++
	p.mu.Unlock()
	p.refresh()
	p.jobs <- job
}

func (p *window) work() {
	for job := range p.jobs {
		err := job()
		if err != nil {
			slog.Warn("panel_action_failed", "error", err)
		}
		st, stErr := p.api.status()
		cfg, cfgErr := p.api.config()
		p.update(func() {
			p.pending--
			p.failed, p.status, p.err = err, st, stErr
			if cfgErr == nil {
				p.routes = cfg.ServiceRoutes
			}
		})
	}
}

func (p *window) poll() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		if hidden, _, _ := user32.NewProc("IsIconic").Call(p.hwnd); hidden == 0 {
			st, err := p.api.status()
			p.update(func() { p.status, p.err = st, err })
		}
		select {
		case <-p.stopPoll:
			return
		case <-p.wake:
			if cfg, err := p.api.config(); err == nil {
				p.update(func() { p.routes = cfg.ServiceRoutes })
			}
		case <-t.C:
		}
	}
}

func (p *window) command(id, code int) {
	switch {
	case id == idConnect:
		p.mu.Lock()
		connect := !p.status.connected()
		p.mu.Unlock()
		p.do(func() error { return p.api.toggle(connect) })
	case id == idTest:
		p.do(func() error {
			ms, err := p.api.latency()
			p.update(func() { p.latency = ms })
			return err
		})
	case id == idMore && p.advanced != nil:
		go p.advanced()
	case id >= idFirstChoice && id < idFirstChoice+len(p.choices) && code == cbnSelChange:
		p.resting[id-idFirstChoice] = true
		_, _, _ = user32.NewProc("SetTimer").Call(p.hwnd, uintptr(id), choiceDelayMS, 0)
	}
}

// applyChoice saves the route the user settled on.
func (p *window) applyChoice(i int) {
	_, _, _ = user32.NewProc("KillTimer").Call(p.hwnd, uintptr(idFirstChoice+i))
	if !p.resting[i] {
		return
	}
	delete(p.resting, i)
	n, _, _ := sendMessage.Call(p.choices[i], cbGetCurSel, 0, 0)
	s := p.services[i]
	list := offered(s)
	if int(n) >= len(list) {
		return
	}
	p.mu.Lock()
	same := p.routes[s.ID] == list[n]
	p.mu.Unlock()
	if !same {
		p.do(func() error { return p.api.setRoute(s.ID, list[n]) })
	}
}

func (p *window) proc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmCommand:
		p.command(int(wParam&0xffff), int(wParam>>16&0xffff))
		return 0
	case wmRefresh:
		p.refresh()
		return 0
	case wmTimer:
		p.applyChoice(int(wParam) - idFirstChoice)
		return 0
	case wmActivate:
		if wParam&0xffff != 0 {
			select {
			case p.wake <- struct{}{}:
			default:
			}
		}
	case wmClose:
		for i := range p.choices {
			p.applyChoice(i)
		}
	case wmDPIChanged:
		p.layout()
		return 0
	case wmCtlStatic, wmCtlButton, wmCtlEdit, wmCtlListBox:
		if p.contrast {
			break
		}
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

// loop shows the window and returns when it is closed.
func (p *window) loop() {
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
	close(p.jobs) // a choice made just before closing is still saved
	p.release()
}
