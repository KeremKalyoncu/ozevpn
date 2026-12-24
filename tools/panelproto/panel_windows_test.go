//go:build windows

package main

import (
	"net/http/httptest"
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

// TestPanelAgainstTheRealAPI presses the real controls of an unelevated window.
func TestPanelAgainstTheRealAPI(t *testing.T) {
	srv := httptest.NewUnstartedServer(nil)
	srv.Config.Handler = fakeAPI(srv.Listener.Addr().String())
	srv.Start()
	defer srv.Close()

	ready := make(chan *panel)
	closed := make(chan struct{})
	go func() {
		defer close(closed)
		p, err := newPanel(srv.URL, "tr", true)
		if err != nil {
			t.Error(err)
			close(ready)
			return
		}
		ready <- p
		p.run()
	}()
	p := <-ready
	if p == nil {
		return
	}
	defer func() {
		_, _, _ = postMessage.Call(p.hwnd, wmClose, 0, 0)
		<-closed
	}()
	await := func(what string, ok func() bool) {
		t.Helper()
		for end := time.Now().Add(8 * time.Second); !ok(); time.Sleep(20 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatalf("%s; state text %q", what, windowText(p.stateText))
			}
		}
	}
	stateIs := func(prefix string) func() bool {
		return func() bool { return strings.HasPrefix(windowText(p.stateText), prefix) }
	}
	enabled := func() bool {
		r, _, _ := user32.NewProc("IsWindowEnabled").Call(p.connectButton)
		return r != 0
	}
	click := func(hwnd uintptr) { _, _, _ = postMessage.Call(hwnd, 0x00F5, 0, 0) }

	await("starts disconnected", stateIs("Bağlı değil"))
	await("button ready", enabled)
	click(p.connectButton)
	await("shows connecting", stateIs("Bağlanıyor"))
	await("connects", stateIs("Bağlı · "))
	await("button offers disconnect", func() bool { return enabled() && windowText(p.connectButton) == p.text.disconnect })
	click(p.testButton)
	await("shows latency", func() bool { return windowText(p.latencyText) == "Web gecikmesi: 31 ms" })

	// Pick the second entry of the first service, as the keyboard would.
	want := p.services[0].Routes[0]
	_, _, _ = sendMessage.Call(p.choices[0], cbSetCurSel, 1, 0)
	_, _, _ = postMessage.Call(p.hwnd, wmCommand, cbnSelChange<<16|idFirstChoice, p.choices[0])
	await("saves the route", func() bool {
		_, routes, err := p.api.services()
		return err == nil && routes[p.services[0].ID] == want
	})
	await("button ready again", enabled)
	click(p.connectButton)
	await("disconnects", stateIs("Bağlı değil"))
}

func TestBothLanguagesAreComplete(t *testing.T) {
	for code, l := range langs {
		for _, r := range []config.Route{config.RouteAuto, config.RouteDirect, config.RouteDPI, config.RouteTunnel, config.RouteEurope} {
			if l.routes[r] == "" {
				t.Errorf("%s: no name for route %q", code, r)
			}
		}
		for _, s := range []string{l.title, l.connect, l.disconnect, l.test, l.connected, l.connecting, l.off, l.noAPI, l.speed, l.latency, l.noLatency, l.services, l.failed, l.browsers} {
			if s == "" {
				t.Errorf("%s: empty text", code)
			}
		}
	}
}
