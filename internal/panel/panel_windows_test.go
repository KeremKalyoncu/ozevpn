//go:build windows

package panel

import (
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"ozevpn/internal/config"
	"ozevpn/internal/server"
)

func windowText(hwnd uintptr) string {
	var buf [256]uint16
	_, _, _ = user32.NewProc("GetWindowTextW").Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf[:])
}

type fixture struct {
	t      *testing.T
	panel  *Panel
	win    *window
	tunnel *fakeTunnel
	store  *fakeStore
	more   chan bool
	closed chan bool
}

// open shows the real window, unelevated, over the real API with a stand-in tunnel.
func open(t *testing.T, lang string, look ...Options) *fixture {
	t.Helper()
	cfg := config.DefaultConfig()
	cfg.SetupCompleted, cfg.DisableUpdateCheck, cfg.Language = true, true, lang
	f := &fixture{t: t, tunnel: &fakeTunnel{state: "Disconnected"}, store: &fakeStore{cfg: cfg}, more: make(chan bool, 9), closed: make(chan bool, 9)}
	srv := httptest.NewUnstartedServer(nil)
	srv.Config.Handler = fakeAPI(srv.Listener.Addr().String(), f.tunnel, f.store)
	srv.Start()
	o := Options{URL: srv.URL, Token: fakeToken, Version: server.AppVersion, OnAdvanced: func() { f.more <- true }, OnClosed: func() { f.closed <- true }}
	if len(look) > 0 {
		o.dpi, o.theme = look[0].dpi, look[0].theme
	}
	f.panel = New(o)
	f.show()
	t.Cleanup(func() {
		f.panel.Close()
		f.await("closes", func() bool { return !f.isOpen() })
		srv.Close()
	})
	return f
}

func (f *fixture) show() {
	f.t.Helper()
	if err := f.panel.Show(); err != nil {
		f.t.Fatal(err)
	}
	f.panel.mu.Lock()
	f.win = f.panel.win
	f.panel.mu.Unlock()
}

func (f *fixture) isOpen() bool {
	f.panel.mu.Lock()
	defer f.panel.mu.Unlock()
	return f.panel.win != nil
}

func (f *fixture) await(what string, ok func() bool) {
	f.t.Helper()
	for end := time.Now().Add(8 * time.Second); !ok(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			f.t.Fatalf("%s; title %q, text under it %q", what, windowText(f.win.titleText.hwnd), windowText(f.win.subText.hwnd))
		}
	}
}

func (f *fixture) stateIs(prefix string) func() bool {
	return func() bool { return strings.HasPrefix(windowText(f.win.titleText.hwnd), prefix) }
}

// ready reports whether the power button would act now; its own thread owns the window's fields.
func (f *fixture) ready() bool {
	f.win.mu.Lock()
	ok := f.win.facts.pending == 0 && f.win.facts.status.State != "" && !f.win.facts.status.connecting()
	f.win.mu.Unlock()
	if ok {
		// The buttons follow what the window last drew, which may still be the busy state.
		_, _, _ = sendMessage.Call(f.win.hwnd, wmRefresh, 0, 0)
	}
	return ok
}

// click sends what a pressed button sends its window. BM_CLICK gets lost when another window
// takes the foreground during a test.
func (f *fixture) click(c *control) {
	id, _, _ := user32.NewProc("GetDlgCtrlID").Call(c.hwnd)
	_, _, _ = postMessage.Call(f.win.hwnd, wmCommand, id, c.hwnd)
}

func (f *fixture) key(c *control, code uintptr) {
	_, _, _ = postMessage.Call(c.hwnd, wmKeyDown, code, 0)
}

// choose selects an entry as the arrow keys would.
func (f *fixture) choose(service, entry int) {
	box := f.win.choices[service].hwnd
	_, _, _ = sendMessage.Call(box, cbSetCurSel, uintptr(entry), 0)
	_, _, _ = sendMessage.Call(f.win.hwnd, wmCommand, uintptr(cbnSelChange<<16|(idFirstChoice+service)), box)
}

func (f *fixture) picked(service int) int {
	n, _, _ := sendMessage.Call(f.win.choices[service].hwnd, cbGetCurSel, 0, 0)
	return int(n)
}

func (f *fixture) reloads() int {
	f.tunnel.mu.Lock()
	defer f.tunnel.mu.Unlock()
	return f.tunnel.reloads
}

func TestConnectAndMeasure(t *testing.T) {
	f := open(t, "tr")
	hold := make(chan struct{})
	release := sync.OnceFunc(func() { close(hold) })
	t.Cleanup(release) // a failed test must not leave the connection hanging
	f.tunnel.hold = hold
	f.await("starts disconnected", f.stateIs("Bağlı değil"))
	f.await("button ready", f.ready)
	f.click(f.win.powerButtonControl)
	f.await("shows connecting", f.stateIs("Bağlanıyor"))
	// Must be ignored while connecting. The tunnel is held and the click is sent, not posted:
	// on a slow machine a posted one could arrive after the connection and rightly end it.
	id, _, _ := user32.NewProc("GetDlgCtrlID").Call(f.win.powerButtonControl.hwnd)
	_, _, _ = sendMessage.Call(f.win.hwnd, wmCommand, id, f.win.powerButtonControl.hwnd)
	f.win.mu.Lock()
	pending := f.win.facts.pending
	f.win.mu.Unlock()
	if pending != 1 {
		t.Errorf("%d jobs while connecting, want only the first click's", pending)
	}
	release()
	f.await("connects", func() bool { return windowText(f.win.titleText.hwnd) == "Bağlı" })
	f.await("offers disconnect", func() bool { return f.ready() && windowText(f.win.powerButtonControl.hwnd) == langs["tr"].disconnect })
	f.await("shows the exit", func() bool { return windowText(f.win.exitText.hwnd) == "Çıkış: Almanya" })
	f.click(f.win.measureButton)
	f.await("shows latency", func() bool { return windowText(f.win.latencyText.hwnd) == "Web gecikmesi: 31 ms" })
	f.await("button ready again", f.ready)
	f.click(f.win.powerButtonControl)
	f.await("disconnects", f.stateIs("Bağlı değil"))

	f.click(f.win.moreButton)
	select {
	case <-f.more:
	case <-time.After(3 * time.Second):
		t.Error("the web panel was not asked for")
	}
}

func TestFailedConnectionSaysWhy(t *testing.T) {
	f := open(t, "tr")
	f.tunnel.mu.Lock()
	f.tunnel.startErr = errors.New("internet yok")
	f.tunnel.mu.Unlock()
	f.await("button ready", f.ready)
	f.click(f.win.powerButtonControl)
	f.await("shows the reason", func() bool { return windowText(f.win.subText.hwnd) == "internet yok" })
	f.await("can be tried again", f.ready)
}

func TestPowerButtonIgnoresNonClickNotification(t *testing.T) {
	f := open(t, "tr")
	f.await("starts disconnected", f.stateIs("Bağlı değil"))
	f.await("button ready", f.ready)
	id, _, _ := user32.NewProc("GetDlgCtrlID").Call(f.win.powerButtonControl.hwnd)
	// BN_DOUBLECLICKED = 5
	_, _, _ = sendMessage.Call(f.win.hwnd, wmCommand, uintptr(5<<16)|id, f.win.powerButtonControl.hwnd)
	f.win.mu.Lock()
	pending := f.win.facts.pending
	f.win.mu.Unlock()
	if pending != 0 {
		t.Fatalf("expected BN_DOUBLECLICKED to be ignored, got pending=%d", pending)
	}
	if got := windowText(f.win.titleText.hwnd); !strings.HasPrefix(got, "Bağlı değil") {
		t.Fatalf("expected window to remain disconnected, got %q", got)
	}
}

func TestRoutes(t *testing.T) {
	f := open(t, "en")
	first := f.win.services[0]
	saved := func() config.Route { return f.store.Get().ServiceRoutes[first.ID] }

	// Stepping through the list with the arrow keys must reload the tunnel once, not per step.
	for i := range offered(first) {
		f.choose(0, i)
	}
	last := len(first.Routes)
	f.await("saves the last choice", func() bool { return saved() == first.Routes[last-1] })
	f.await("applies it", func() bool { return f.reloads() > 0 })
	time.Sleep(time.Second)
	if n := f.reloads(); n != 1 {
		t.Errorf("%d reloads for one choice", n)
	}
	if f.picked(0) != last {
		t.Errorf("list shows entry %d, want %d", f.picked(0), last)
	}

	// Another window (the web panel) changed the route: shown when this one is activated again.
	_ = f.store.Update(func(c *config.Config) { c.ServiceRoutes = nil })
	_, _, _ = postMessage.Call(f.win.hwnd, wmActivate, 1, 0)
	f.await("shows the new route", func() bool { return f.picked(0) == 0 })

	// A choice made right before closing is not lost.
	f.choose(0, 1)
	f.panel.Close()
	f.await("closes", func() bool { return !f.isOpen() })
	f.await("saved on close", func() bool { return saved() == first.Routes[0] })

	f.show()
	f.await("opens again with the saved route", func() bool { return f.picked(0) == 1 })
	if got := windowText(f.win.moreButton.hwnd); got != langs["en"].more {
		t.Errorf("language: %q", got)
	}
}

// TestSummaryMatchesTheTiles: the counts and the "open now" line say what the tiles say, also while
// a choice is still being saved and for a saved route the catalog does not offer.
func TestSummaryMatchesTheTiles(t *testing.T) {
	f := open(t, "tr")
	tr := langs["tr"]
	matches := func() bool {
		counts := map[config.Route]int{}
		for i, s := range f.win.services {
			counts[offered(s)[f.picked(i)]]++
		}
		var want []string
		for _, r := range summaryRoutes {
			want = append(want, fmt.Sprintf("%s: %d", tr.short[r], counts[r]))
		}
		return windowText(f.win.sumsText.hwnd) == strings.Join(want, ", ")
	}
	check := func(when string) {
		t.Helper()
		if !matches() {
			t.Errorf("%s: summary %q does not match the tiles", when, windowText(f.win.sumsText.hwnd))
		}
	}
	check("at first")

	youtube := slices.IndexFunc(f.win.services, func(s config.Service) bool { return s.ID == "youtube" })
	steam := slices.IndexFunc(f.win.services, func(s config.Service) bool { return s.ID == "steam" })
	_ = f.store.Update(func(c *config.Config) {
		c.ServiceRoutes = map[string]config.Route{"youtube": config.RouteEurope, "steam": config.RouteDirect}
	})
	_, _, _ = postMessage.Call(f.win.hwnd, wmActivate, 1, 0)
	f.await("takes the new routes", func() bool { return f.picked(steam) == 1 })
	f.await("ignores a route YouTube does not offer", func() bool { return f.picked(youtube) == 0 && matches() })

	f.choose(youtube, 2)
	check("right after a choice")
	f.await("saves it", func() bool {
		return f.store.Get().ServiceRoutes["youtube"] == f.win.services[youtube].Routes[1] && f.ready()
	})
	check("after saving")
}

func TestKeyboard(t *testing.T) {
	f := open(t, "en")
	f.await("button ready", f.ready)
	open := func() bool { return f.win.choices[0].isOpen() }
	f.key(f.win.choices[0], vkReturn)
	f.await("Enter opens a list", open)
	f.key(f.win.choices[0], 0x1B)
	f.await("Escape closes it", func() bool { return !open() })
	_, _, _ = sendMessage.Call(f.win.choices[0].hwnd, wmMouseWheel, 0xFF880000, 0)
	if f.picked(0) != 0 {
		t.Error("the wheel changed a closed list")
	}
	f.key(f.win.powerButtonControl, vkReturn)
	f.await("Enter connects", f.stateIs("Connected"))
	f.await("button ready", f.ready)
	_, _, _ = postMessage.Call(f.win.hwnd, wmSysChar, 'c', 0)
	f.await("Alt+C disconnects", f.stateIs("Not connected"))
}

// A STATIC control paints itself white the moment its text changes, without waiting for wmPaint.
func TestNewTextDoesNotFlash(t *testing.T) {
	f := open(t, "tr", Options{theme: "dark"})
	// The pixels are read from the screen: a window in front (the console of a CI machine) would
	// be measured instead. Topmost, without moving, resizing or activating.
	const topmost, noSizeMoveActivate = ^uintptr(0), 0x0001 | 0x0002 | 0x0010
	if ok, _, err := setWindowPos.Call(f.win.hwnd, topmost, 0, 0, 0, 0, noSizeMoveActivate); ok == 0 {
		t.Fatal("cannot raise the window: ", err)
	}
	f.await("ready", f.ready)
	corner := func(c *control) uint32 {
		var r [4]int32
		_, _, _ = user32.NewProc("GetClientRect").Call(c.hwnd, uintptr(unsafe.Pointer(&r)))
		dc, _, _ := user32.NewProc("GetDC").Call(c.hwnd)
		color, _, _ := gdi32.NewProc("GetPixel").Call(dc, uintptr(r[2]-2), uintptr(r[3]-2))
		_, _, _ = user32.NewProc("ReleaseDC").Call(c.hwnd, dc)
		return uint32(color)
	}
	bright := func(color uint32) bool { return color&255 > 128 && color>>8&255 > 128 && color>>16&255 > 128 }
	for i, c := range f.win.controls {
		if c.list != 0 {
			continue
		}
		f.await("painted for the first time", func() bool { return !bright(corner(c)) })
		_, _, _ = setWindowText.Call(c.hwnd, uintptr(unsafe.Pointer(wide("x"))))
		if color := corner(c); bright(color) {
			t.Errorf("control %d turned %06x in the dark window", i, color)
		}
		if got := windowText(c.hwnd); got != "x" {
			t.Errorf("control %d: screen readers would hear %q", i, got)
		}
	}
}

func TestLanguageFollowsTheWebPanel(t *testing.T) {
	f := open(t, "tr")
	f.await("starts in Turkish", f.stateIs("Bağlı değil"))
	_ = f.store.Update(func(c *config.Config) { c.Language = "en" })
	_, _, _ = postMessage.Call(f.win.hwnd, wmActivate, 1, 0)
	f.await("switches to English", f.stateIs("Not connected"))
	if got := windowText(f.win.moreButton.hwnd); got != langs["en"].more {
		t.Errorf("button %q", got)
	}
	f.await("renames the heading", func() bool { return windowText(f.win.headingText.hwnd) == langs["en"].services })
}

func TestShowTwiceKeepsOneWindow(t *testing.T) {
	f := open(t, "tr")
	before := f.win
	f.show()
	if f.win != before {
		t.Fatal("a second window was opened")
	}
	f.panel.Close()
	select {
	case <-f.closed:
	case <-time.After(3 * time.Second):
		t.Fatal("OnClosed was not called")
	}
}

func TestShowFailsWithoutTheAPI(t *testing.T) {
	if err := New(Options{URL: "http://127.0.0.1:1"}).Show(); err == nil {
		t.Fatal("the caller must be told, so it can open the web panel")
	}
}

// TestLook keeps the window open for looking at it: $env:OZEVPN_PANEL_HOLD = "60s", and optionally
// _LANG (tr, en), _THEME (dark, light), _DPI (96-192) and _STATE (Connected, Connecting).
func TestLook(t *testing.T) {
	hold, err := time.ParseDuration(os.Getenv("OZEVPN_PANEL_HOLD"))
	if err != nil {
		t.Skip("set OZEVPN_PANEL_HOLD to look at the window")
	}
	dpi, _ := strconv.Atoi(os.Getenv("OZEVPN_PANEL_DPI"))
	f := open(t, os.Getenv("OZEVPN_PANEL_LANG"), Options{dpi: dpi, theme: os.Getenv("OZEVPN_PANEL_THEME")})
	_ = f.store.Update(func(c *config.Config) {
		c.ServiceRoutes = map[string]config.Route{"discord": config.RouteDPI, "roblox": config.RouteTunnel, "wattpad": config.RouteEurope, "steam": config.RouteDirect}
	})
	if err := config.ValidateConfig(f.store.Get()); err != nil {
		t.Fatal("the sample settings could not exist in the app: ", err)
	}
	if state := os.Getenv("OZEVPN_PANEL_STATE"); state != "" {
		f.tunnel.set(state)
	}
	_, _, _ = postMessage.Call(f.win.hwnd, wmActivate, 1, 0)
	time.Sleep(hold)
}
