//go:build windows

package panel

import (
	"fmt"
	"log/slog"
	"math"
	"reflect"
	"runtime"
	"slices"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"ozevpn/assets"
	"ozevpn/internal/appwin"
	"ozevpn/internal/config"
	"ozevpn/internal/probe"
	"ozevpn/internal/winapi"
)

const (
	wmDestroy     = 0x0002
	wmActivate    = 0x0006
	wmSetText     = 0x000C
	wmPaint       = 0x000F
	wmClose       = 0x0010
	wmEraseBkgnd  = 0x0014
	wmSysColor    = 0x0015
	wmSetting     = 0x001A
	wmDrawItem    = 0x002B
	wmKeyDown     = 0x0100
	wmSysKeyDown  = 0x0104
	wmSysChar     = 0x0106
	wmCommand     = 0x0111
	wmTimer       = 0x0113
	wmCtlListBox  = 0x0134
	wmLButtonDown = 0x0201
	wmDPIChanged  = 0x02E0
	wmRefresh     = 0x8001 // state changed in the background
	bnClicked     = 0
	cbnSelChange  = 1
	wsWindow      = 0x00CA0000 | 0x02000000 // caption, system menu, minimize; clip children

	timerMotion   = 1
	idConnect     = 100
	idMeasure     = 101
	idMore        = 102
	idFirstChoice = 200
	className     = "OzeVPNPanel"

	// Arrow keys step through a closed list one entry at a time, and every applied route restarts
	// sing-box, so a choice is applied only once it has rested.
	choiceDelayMS = 700

	frameMS   = 15
	fadeTime  = 140 * time.Millisecond
	pulseTime = 1500 * time.Millisecond
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	uxtheme  = syscall.NewLazyDLL("uxtheme.dll")
	dwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")

	createWindow  = user32.NewProc("CreateWindowExW")
	defWindowProc = user32.NewProc("DefWindowProcW")
	sendMessage   = user32.NewProc("SendMessageW")
	postMessage   = user32.NewProc("PostMessageW")
	setWindowText = user32.NewProc("SetWindowTextW")
	setWindowPos  = user32.NewProc("SetWindowPos")
	setFocus      = user32.NewProc("SetFocus")
	getDPI        = user32.NewProc("GetDpiForWindow")
	beginPaint    = user32.NewProc("BeginPaint")
	endPaint      = user32.NewProc("EndPaint")
	redrawWindow  = user32.NewProc("RedrawWindow")
	setTimer      = user32.NewProc("SetTimer")
	killTimer     = user32.NewProc("KillTimer")
	systemInfo    = user32.NewProc("SystemParametersInfoW")
	setAttribute  = dwmapi.NewProc("DwmSetWindowAttribute")
	setTheme      = uxtheme.NewProc("SetWindowTheme")
	createBrush   = gdi32.NewProc("CreateSolidBrush")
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

// colorRef is a color for GDI, which wants BGR.
func colorRef(c argb) uintptr { return uintptr(c>>16&255 | c&0xff00 | c&255<<16) }

// at reads the structure a window message points to.
func at[T any](lParam uintptr) *T { return *(**T)(unsafe.Pointer(&lParam)) }

// Options configures the window.
type Options struct {
	URL, Token string // the local API
	Version    string
	OnAdvanced func() // "More settings"
	OnClosed   func()

	// Set by tests only: look at another scale or theme than this PC's.
	dpi   int
	theme string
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
	version  string
	theme    string
	dpi      int
	pal      palette
	dark     bool
	contrast bool // a Windows contrast theme is on: use the system's own colors
	still    bool // Windows animations are off
	advanced func()

	hwnd    uintptr
	canvas  *canvas
	picture *surface
	brush   uintptr // behind the entries of an open list
	names   *comObject

	geo      geometry
	controls []*control
	byHandle map[uintptr]*control
	services []config.Service
	choices  []*control
	selected []int        // entry shown per service
	resting  map[int]bool // changed by the user, not applied yet

	powerButtonControl, measureButton, moreButton *control
	titleText, uptimeText, subText                *control
	exitText, scopeText, trafficText, latencyText *control
	headingText, hintText, sumsText, openText     *control

	shown    view
	focused  *control
	active   bool // focused has the focus now
	keyboard bool // the last input came from the keyboard: show where the focus is
	pulse    float64
	moving   bool
	lastTick time.Time

	mu       sync.Mutex
	facts    facts
	period   int // of the connection facts.exit belongs to
	language string
	noProbe  bool // the user does not want the exit to be looked up
	jobs     chan func() error
	wake     chan struct{} // the window was activated: the web panel may have changed the settings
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

// useThemedControls loads version 6 of the common controls; the older one draws parts of a list on
// its own schedule.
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
		api: newClient(o.URL, o.Token), advanced: o.OnAdvanced, version: o.Version, theme: o.theme, dpi: o.dpi,
		resting: map[int]bool{}, byHandle: map[uintptr]*control{},
		jobs: make(chan func() error, 64), wake: make(chan struct{}, 1), stopPoll: make(chan struct{}),
	}
	cfg, err := p.api.config()
	if err != nil {
		return nil, err
	}
	if p.services, err = p.api.services(); err != nil {
		return nil, err
	}
	p.takeConfig(cfg)
	p.text = textsFor(cfg.Language)
	p.selected = make([]int, len(p.services))
	p.geo = arrange(len(p.services))

	// Only this thread, not the process: the tray window already runs with its own setting.
	_, _, _ = user32.NewProc("SetThreadDpiAwarenessContext").Call(^uintptr(3)) // per monitor v2
	_, _, _ = ole32.NewProc("CoInitializeEx").Call(0, 2)
	themedControls()
	if p.canvas, err = newCanvas(assets.BrandPNG); err != nil {
		return nil, err
	}
	class := wndClass{proc: windowProc, cursor: cursor(32512), name: wide(className)}
	class.size = uint32(unsafe.Sizeof(class))
	_, _, _ = user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&class)))

	current = p
	p.hwnd, _, err = createWindow.Call(0x10000, uintptr(unsafe.Pointer(wide(className))), uintptr(unsafe.Pointer(wide("OzeVPN"))), wsWindow, 0x80000000, 0x80000000, 400, 400, 0, 0, 0, 0)
	if p.hwnd == 0 {
		p.release()
		return nil, fmt.Errorf("window: %w", err)
	}
	appwin.Brand(p.hwnd)
	p.build()
	p.applyTheme()
	p.layout(true)
	if p.picture == nil {
		_, _, _ = user32.NewProc("DestroyWindow").Call(p.hwnd)
		p.release()
		return nil, fmt.Errorf("window: no picture")
	}
	p.refresh()
	return p, nil
}

// release frees what the window does not free itself.
func (p *window) release() {
	current = nil
	_, _, _ = user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(wide(className))), 0)
	p.picture.free()
	p.canvas.free()
	p.names.release()
	if p.brush != 0 {
		_, _, _ = deleteObject.Call(p.brush)
	}
	_, _, _ = ole32.NewProc("CoUninitialize").Call()
}

func cursor(id uintptr) uintptr {
	h, _, _ := user32.NewProc("LoadCursorW").Call(0, id)
	return h
}

// applyTheme reads the Windows theme; it runs again when the user changes it.
func (p *window) applyTheme() {
	var animate int32 = 1
	_, _, _ = systemInfo.Call(0x1042, 0, uintptr(unsafe.Pointer(&animate)), 0)
	p.still = animate == 0
	p.contrast = highContrast()
	light, _ := winapi.DWORD(winapi.CurrentUser, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "AppsUseLightTheme")
	p.dark = light == 0 && !p.contrast
	switch p.theme {
	case "dark", "light":
		p.dark, p.contrast = p.theme == "dark", false
	}
	switch {
	case p.contrast:
		p.pal = contrastPalette()
	case p.dark:
		p.pal = darkPalette
	default:
		p.pal = lightPalette
	}
	if p.brush != 0 {
		_, _, _ = deleteObject.Call(p.brush)
	}
	p.brush, _, _ = createBrush.Call(colorRef(p.pal.raised))

	if uxtheme.Load() == nil {
		// Ordinal 135, SetPreferredAppMode, is undocumented but is the only way to get dark
		// drop-down lists.
		if f, _, _ := kernel32.NewProc("GetProcAddress").Call(uxtheme.Handle(), 135); f != 0 {
			_, _, _ = syscall.SyscallN(f, 1) // follow the Windows setting
		}
	}
	dark, name := int32(0), "Explorer"
	if p.dark {
		dark, name = 1, "DarkMode_Explorer"
	}
	for _, box := range p.choices {
		// The list is a window of its own; its frame and scroll bar are the only parts left to Windows.
		_, _, _ = setTheme.Call(box.list, uintptr(unsafe.Pointer(wide(name))), 0)
	}
	_, _, _ = setAttribute.Call(p.hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4)
	caption := uint32(colorRef(p.pal.canvas)) // Windows 11 only; older versions ignore it
	if p.contrast {
		caption = 0xFFFFFFFF // the system's own
	}
	_, _, _ = setAttribute.Call(p.hwnd, 35, uintptr(unsafe.Pointer(&caption)), 4)
}

// layout places everything for the current monitor.
func (p *window) layout(center bool) {
	own, _, _ := getDPI.Call(p.hwnd)
	dpi := int(own)
	if p.dpi != 0 {
		dpi = p.dpi
	}
	var screen struct {
		size       uint32
		full, work [4]int32
		flags      uint32
	}
	screen.size = uint32(unsafe.Sizeof(screen))
	monitor, _, _ := user32.NewProc("MonitorFromWindow").Call(p.hwnd, 2)
	_, _, _ = user32.NewProc("GetMonitorInfoW").Call(monitor, uintptr(unsafe.Pointer(&screen)))
	var frame [4]int32
	_, _, _ = user32.NewProc("AdjustWindowRectExForDpi").Call(uintptr(unsafe.Pointer(&frame)), wsWindow, 0, 0, own)
	frameW, frameH := int(frame[2]-frame[0]), int(frame[3]-frame[1])
	workW, workH := int(screen.work[2]-screen.work[0]), int(screen.work[3]-screen.work[1])

	scale := p.geo.fitScale(dpi, workW-frameW, workH-frameH)
	w, h := int(math.Ceil(float64(p.geo.w*scale))), int(math.Ceil(float64(p.geo.h*scale)))
	picture, err := newSurface(w, h)
	if err != nil {
		slog.Warn("panel_layout_failed", "error", err)
		return
	}
	p.picture.free()
	p.picture = picture
	p.canvas.scale = scale
	p.canvas.dropLogos()
	p.placeControls()

	x, y, flags := 0, 0, uintptr(0x2|0x4|0x10)
	if center {
		x, y, flags = int(screen.work[0])+(workW-w-frameW)/2, int(screen.work[1])+(workH-h-frameH)/2, 0x4|0x10
	}
	_, _, _ = setWindowPos.Call(p.hwnd, 0, uintptr(x), uintptr(y), uintptr(w+frameW), uintptr(h+frameH), flags)
	p.render(rect{0, 0, p.geo.w, p.geo.h})
}

// render draws one part of the window's picture and lets the controls copy it to the screen.
func (p *window) render(part rect) {
	if p.picture == nil {
		return
	}
	err := p.canvas.draw(p.picture, part, p.scene)
	if err != nil {
		if err = p.canvas.draw(p.picture, part, p.scene); err != nil {
			slog.Warn("panel_draw_failed", "error", err)
		}
	}
	s := float64(p.canvas.scale)
	px := [4]int32{int32(math.Floor(float64(part.x) * s)), int32(math.Floor(float64(part.y) * s)), int32(math.Ceil(float64(part.right()) * s)), int32(math.Ceil(float64(part.bottom()) * s))}
	const invalidate, noErase, allChildren = 0x1, 0x20, 0x80
	_, _, _ = redrawWindow.Call(p.hwnd, uintptr(unsafe.Pointer(&px)), 0, invalidate|noErase|allChildren)
}

func (p *window) renderAll() { p.render(rect{0, 0, p.geo.w, p.geo.h}) }

// takeConfig keeps the settings the window shows. The caller holds mu once the window is open.
func (p *window) takeConfig(cfg config.Config) {
	p.facts.mode, p.facts.routes = cfg.Mode, cfg.ServiceRoutes
	p.language, p.noProbe = cfg.Language, cfg.DisableStartupNetProbe
}

// refresh shows the current state; it draws nothing when nothing changed.
func (p *window) refresh() {
	p.mu.Lock()
	f, language := p.facts, p.language
	p.mu.Unlock()
	changed := false
	if t := textsFor(language); t.code != p.text.code {
		p.text, changed = t, true
		p.fillLists()
	}
	if f.pending == 0 && p.showRoutes(f.routes) {
		changed = true
	}
	f.routes = p.tileRoutes()
	before := p.shown
	p.shown = p.text.view(f, p.services, countryNames(p.text.code))
	if !changed && reflect.DeepEqual(before, p.shown) {
		return
	}
	p.nameControls()
	if p.shown.phase == phaseConnecting {
		p.animate()
	}
	p.renderAll()
}

// showRoutes selects the saved routes, except in a list the user is working with.
func (p *window) showRoutes(routes map[string]config.Route) (changed bool) {
	for i, s := range p.services {
		want := max(0, slices.Index(offered(s), routes[s.ID]))
		if p.selected[i] != want && !p.resting[i] && !p.choices[i].isOpen() {
			p.selected[i], changed = want, true
			_, _, _ = sendMessage.Call(p.choices[i].hwnd, cbSetCurSel, uintptr(want), 0)
		}
	}
	return changed
}

// tileRoutes are the routes the tiles show. The summary is made from them, not from the saved
// settings, which a choice reaches later.
func (p *window) tileRoutes() map[string]config.Route {
	routes := make(map[string]config.Route, len(p.services))
	for i, s := range p.services {
		routes[s.ID] = offered(s)[p.selected[i]]
	}
	return routes
}

func (p *window) isRunning(id string) bool { return slices.Contains(p.shown.running, id) }

// hint explains the route of the service under the pointer or the keyboard focus.
func (p *window) hint() string {
	for i, box := range p.choices {
		if box.hot || p.keyboard && p.active && p.focused == box && !slices.ContainsFunc(p.choices, func(c *control) bool { return c.hot }) {
			return p.text.note(p.services[i], offered(p.services[i])[p.selected[i]])
		}
	}
	return p.text.hint
}

// animate runs the motion timer until nothing moves.
func (p *window) animate() {
	if !p.moving {
		p.moving, p.lastTick = true, time.Now()
		_, _, _ = setTimer.Call(p.hwnd, timerMotion, frameMS, 0)
	}
}

func (p *window) tick() {
	passed := time.Since(p.lastTick)
	p.lastTick = time.Now()
	p.moving = false
	for _, c := range p.controls {
		want := float32(0)
		if c.hot && !c.waits(p.shown.busy) {
			want = 1
		}
		if c.heat == want {
			continue
		}
		step := float32(passed) / float32(fadeTime)
		if p.still {
			step = 1
		}
		c.heat += max(-step, min(step, want-c.heat))
		p.moving = p.moving || c.heat != want
		p.render(c.at.inset(-14))
	}
	if p.shown.phase == phaseConnecting && !p.still {
		_, p.pulse = math.Modf(p.pulse + float64(passed)/float64(pulseTime))
		p.moving = true
		p.render(p.geo.power.inset(-14))
	}
	if !p.moving {
		_, _, _ = killTimer.Call(p.hwnd, timerMotion)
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
	p.facts.pending++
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
			p.facts.pending--
			p.facts.failed, p.facts.status, p.facts.err = err, st, stErr
			if cfgErr == nil {
				p.takeConfig(cfg)
			}
		})
	}
}

func (p *window) poll() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	var exit exitWatch
	for n := 0; ; n++ {
		if hidden, _, _ := user32.NewProc("IsIconic").Call(p.hwnd); hidden == 0 {
			st, err := p.api.status()
			p.update(func() { p.facts.status, p.facts.err = st, err })
			if n%5 == 0 && err == nil {
				if running, err := p.api.running(); err == nil {
					p.update(func() { p.facts.running = running })
				}
			}
			if err == nil {
				p.mu.Lock()
				ask := exit.next(st, p.facts.exit.Location != "", !p.noProbe, time.Now())
				if p.period != exit.period {
					p.period, p.facts.exit = exit.period, probe.TraceInfo{}
				}
				p.mu.Unlock()
				if ask {
					go p.lookUpExit(exit.period)
				}
			}
		}
		select {
		case <-p.stopPoll:
			return
		case <-p.wake:
			if cfg, err := p.api.config(); err == nil {
				p.update(func() { p.takeConfig(cfg) })
			}
		case <-t.C:
		}
	}
}

func (p *window) lookUpExit(period int) {
	info, err := p.api.exit()
	if err != nil || info.Location == "" {
		return
	}
	select {
	case <-p.stopPoll: // the window is gone
	default:
		p.update(func() {
			if period == p.period {
				p.facts.exit = info
			}
		})
	}
}

func (p *window) command(id, code int) {
	switch {
	case id == idConnect && code == bnClicked && !p.shown.busy:
		connect := p.shown.phase != phaseOn
		p.do(func() error { return p.api.toggle(connect) })
	case id == idMeasure && code == bnClicked && !p.shown.busy:
		p.mu.Lock()
		p.facts.testing = true
		p.mu.Unlock()
		p.do(func() error {
			ms, err := p.api.latency()
			p.update(func() { p.facts.latency, p.facts.testing = ms, false })
			return err
		})
	case id == idMore && code == bnClicked && p.advanced != nil:
		go p.advanced()
	case id >= idFirstChoice && id < idFirstChoice+len(p.choices) && code == cbnSelChange:
		i := id - idFirstChoice
		n, _, _ := sendMessage.Call(p.choices[i].hwnd, cbGetCurSel, 0, 0)
		if int(n) >= len(offered(p.services[i])) {
			return
		}
		p.selected[i], p.resting[i] = int(n), true
		_, _, _ = setTimer.Call(p.hwnd, uintptr(id), choiceDelayMS, 0)
		p.refresh()
	}
}

// applyChoice saves the route the user settled on.
func (p *window) applyChoice(i int) {
	_, _, _ = killTimer.Call(p.hwnd, uintptr(idFirstChoice+i))
	if !p.resting[i] {
		return
	}
	delete(p.resting, i)
	s := p.services[i]
	route := offered(s)[p.selected[i]]
	p.mu.Lock()
	same := p.facts.routes[s.ID] == route
	p.mu.Unlock()
	if !same {
		p.do(func() error { return p.api.setRoute(s.ID, route) })
	}
}

func (p *window) proc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmPaint:
		p.copyTo(hwnd, 0, 0)
		return 0
	case wmEraseBkgnd:
		return 1
	case wmDrawItem:
		p.drawItem(at[drawItem](lParam))
		return 1
	case wmCtlListBox:
		return p.brush
	case wmCommand:
		p.command(int(wParam&0xffff), int(wParam>>16&0xffff))
		return 0
	case wmRefresh:
		p.refresh()
		return 0
	case wmTimer:
		if wParam == timerMotion {
			p.tick()
		} else if i := int(wParam) - idFirstChoice; i >= 0 && i < len(p.choices) {
			p.applyChoice(i)
		}
		return 0
	case wmActivate:
		if wParam&0xffff != 0 {
			select {
			case p.wake <- struct{}{}:
			default:
			}
			// Windows gives the focus to the window itself; the keyboard needs the last control.
			if p.focused != nil {
				_, _, _ = setFocus.Call(p.focused.hwnd)
				return 0
			}
		}
	case wmSetting, wmSysColor:
		p.applyTheme()
		p.renderAll()
	case wmClose:
		for i := range p.choices {
			p.applyChoice(i)
		}
	case wmDPIChanged:
		to := at[[4]int32](lParam)
		_, _, _ = setWindowPos.Call(hwnd, 0, uintptr(to[0]), uintptr(to[1]), 0, 0, 0x1|0x4|0x10)
		p.layout(false)
		return 0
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
	_, _, _ = setFocus.Call(p.powerButtonControl.hwnd)
	getMessage, isDialog := user32.NewProc("GetMessageW"), user32.NewProc("IsDialogMessageW")
	translate, dispatch := user32.NewProc("TranslateMessage"), user32.NewProc("DispatchMessageW")
	var m message
	for {
		if r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0); int32(r) <= 0 {
			break
		}
		if p.key(&m) {
			continue
		}
		// Gives Tab and Alt+letter without any code of our own.
		if r, _, _ := isDialog.Call(p.hwnd, uintptr(unsafe.Pointer(&m))); r == 0 {
			_, _, _ = translate.Call(uintptr(unsafe.Pointer(&m)))
			_, _, _ = dispatch.Call(uintptr(unsafe.Pointer(&m)))
		}
	}
	close(p.stopPoll)
	close(p.jobs) // a choice made just before closing is still saved
	p.release()
}
