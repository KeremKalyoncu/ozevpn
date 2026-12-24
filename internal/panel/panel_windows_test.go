//go:build windows

package panel

import (
	"errors"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"ozevpn/internal/config"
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
func open(t *testing.T, lang string) *fixture {
	t.Helper()
	cfg := config.DefaultConfig()
	cfg.SetupCompleted, cfg.DisableUpdateCheck, cfg.DisableStartupNetProbe, cfg.Language = true, true, true, lang
	f := &fixture{t: t, tunnel: &fakeTunnel{state: "Disconnected"}, store: &fakeStore{cfg: cfg}, more: make(chan bool, 9), closed: make(chan bool, 9)}
	srv := httptest.NewUnstartedServer(nil)
	srv.Config.Handler = fakeAPI(srv.Listener.Addr().String(), f.tunnel, f.store)
	srv.Start()
	f.panel = New(Options{URL: srv.URL, Token: fakeToken, OnAdvanced: func() { f.more <- true }, OnClosed: func() { f.closed <- true }})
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
			f.t.Fatalf("%s; state text %q, error text %q", what, windowText(f.win.stateText), windowText(f.win.errorText))
		}
	}
}

func (f *fixture) stateIs(prefix string) func() bool {
	return func() bool { return strings.HasPrefix(windowText(f.win.stateText), prefix) }
}

func (f *fixture) enabled() bool {
	r, _, _ := user32.NewProc("IsWindowEnabled").Call(f.win.connectButton)
	return r != 0
}

func (f *fixture) click(hwnd uintptr) { _, _, _ = postMessage.Call(hwnd, 0x00F5, 0, 0) }

// choose selects an entry as the arrow keys would.
func (f *fixture) choose(service, entry int) {
	_, _, _ = sendMessage.Call(f.win.choices[service], cbSetCurSel, uintptr(entry), 0)
	_, _, _ = sendMessage.Call(f.win.hwnd, wmCommand, uintptr(cbnSelChange<<16|(idFirstChoice+service)), f.win.choices[service])
}

func (f *fixture) selected(service int) int {
	n, _, _ := sendMessage.Call(f.win.choices[service], cbGetCurSel, 0, 0)
	return int(n)
}

func (f *fixture) reloads() int {
	f.tunnel.mu.Lock()
	defer f.tunnel.mu.Unlock()
	return f.tunnel.reloads
}

func TestConnectAndMeasure(t *testing.T) {
	f := open(t, "tr")
	f.await("starts disconnected", f.stateIs("Bağlı değil"))
	f.await("button ready", f.enabled)
	f.click(f.win.connectButton)
	f.await("shows connecting", f.stateIs("Bağlanıyor"))
	if f.enabled() {
		t.Error("the button must be off while connecting")
	}
	f.await("connects", f.stateIs("Bağlı · "))
	f.await("offers disconnect", func() bool { return f.enabled() && windowText(f.win.connectButton) == f.win.text.disconnect })
	f.click(f.win.testButton)
	f.await("shows latency", func() bool { return windowText(f.win.latencyText) == "Web gecikmesi: 31 ms" })
	f.await("button ready again", f.enabled)
	f.click(f.win.connectButton)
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
	f.await("button ready", f.enabled)
	f.click(f.win.connectButton)
	f.await("shows the reason", func() bool { return windowText(f.win.errorText) == "internet yok" })
	f.await("can be tried again", f.enabled)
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
	if f.selected(0) != last {
		t.Errorf("list shows entry %d, want %d", f.selected(0), last)
	}

	// Another window (the web panel) changed the route: shown when this one is activated again.
	_ = f.store.Update(func(c *config.Config) { c.ServiceRoutes = nil })
	_, _, _ = postMessage.Call(f.win.hwnd, wmActivate, 1, 0)
	f.await("shows the new route", func() bool { return f.selected(0) == 0 })

	// A choice made right before closing is not lost.
	f.choose(0, 1)
	f.panel.Close()
	f.await("closes", func() bool { return !f.isOpen() })
	f.await("saved on close", func() bool { return saved() == first.Routes[0] })

	f.show()
	f.await("opens again with the saved route", func() bool { return f.selected(0) == 1 })
	if got := windowText(f.win.moreButton); got != langs["en"].more {
		t.Errorf("language: %q", got)
	}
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

func TestColumns(t *testing.T) {
	for _, c := range []struct{ rows, dpi, height, want int }{{8, 96, 1040, 1}, {16, 96, 1040, 1}, {16, 144, 1032, 2}, {8, 192, 1032, 2}} {
		if got := columns(c.rows, c.dpi, c.height); got != c.want {
			t.Errorf("%d rows at %d DPI on %d px: %d columns, want %d", c.rows, c.dpi, c.height, got, c.want)
		}
	}
}

func TestBothLanguagesAreComplete(t *testing.T) {
	for code, l := range langs {
		for _, r := range []config.Route{config.RouteAuto, config.RouteDirect, config.RouteDPI, config.RouteTunnel, config.RouteEurope} {
			if l.routes[r] == "" {
				t.Errorf("%s: no name for route %q", code, r)
			}
		}
		if slices.Contains([]string{l.connect, l.disconnect, l.test, l.more, l.connected, l.connecting, l.off, l.noAPI, l.speed, l.latency, l.noLatency, l.services, l.failed, l.browsers}, "") {
			t.Errorf("%s: empty text", code)
		}
	}
}

// TestLook keeps the window open for looking at it: $env:OZEVPN_PANEL_HOLD = "60s".
func TestLook(t *testing.T) {
	hold, err := time.ParseDuration(os.Getenv("OZEVPN_PANEL_HOLD"))
	if err != nil {
		t.Skip("set OZEVPN_PANEL_HOLD to look at the window")
	}
	f := open(t, os.Getenv("OZEVPN_PANEL_LANG"))
	f.tunnel.set("Connected")
	time.Sleep(hold)
}
