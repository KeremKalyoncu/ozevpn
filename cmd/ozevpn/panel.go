package main

import (
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"ozevpn/internal/appwin"
	"ozevpn/internal/config"
	"ozevpn/internal/panel"
	"ozevpn/internal/server"
	"ozevpn/internal/tray"
)

var (
	panelMu       sync.Mutex
	panelOpenedAt time.Time
)

// panelStartGrace is how long a just-launched panel window may take to appear. Within it a
// second request (double click, tray click while Edge is still starting) waits for that window
// instead of opening another one.
const panelStartGrace = 6 * time.Second

// mainWindow decides what "open the panel" means in the running instance.
type mainWindow struct {
	store *config.Store
	addr  string
	// ui shows the window program; nil or failing, the native window or the web panel is used.
	// ui, native and web are replaced in tests.
	ui     func() error
	native func() error
	web    func()
	// updateNews is set while the last notice was about an update, which the native window does
	// not show.
	updateNews atomic.Bool
}

func newMainWindow(store *config.Store, addr, authURL, token string, onClosed func()) (*mainWindow, *panel.Panel) {
	w := &mainWindow{store: store, addr: addr, web: func() { showWebPanel(authURL) }}
	p := panel.New(panel.Options{
		URL: "http://" + addr, Token: token, Version: server.AppVersion, // NOSONAR: loopback-only
		OnAdvanced: w.web, OnClosed: onClosed,
	})
	w.native = p.Show
	return w, p
}

// open shows the window program, or one of the older windows when it cannot run.
func (w *mainWindow) open() {
	w.waitForAPI()
	if w.openUI() {
		return
	}
	w.openOlder()
}

func (w *mainWindow) waitForAPI() {
	for end := time.Now().Add(5 * time.Second); !portOpen(w.addr) && time.Now().Before(end); {
		time.Sleep(100 * time.Millisecond) // the first start opens it before the listener is up
	}
}

func (w *mainWindow) openUI() bool {
	if w.ui == nil {
		return false
	}
	err := w.ui()
	if err != nil {
		slog.Warn("ui_window_unavailable", "error", err.Error())
	}
	return err == nil
}

// openOlder shows the native window. The setup wizard exists only in the web panel there, which
// is also the fallback when the window cannot be created.
func (w *mainWindow) openOlder() {
	if !w.store.Get().SetupCompleted {
		w.web()
		return
	}
	w.waitForAPI()
	if err := w.native(); err != nil {
		slog.Warn("native_panel_failed", "error", err)
		w.web()
	}
}

func (w *mainWindow) openFromNotice() {
	if w.updateNews.Swap(false) {
		w.waitForAPI()
		if !w.openUI() {
			w.web()
		}
		return
	}
	w.open()
}

// showInstancePanel is for a second launch: the running instance shows its own window, or, when
// it cannot be asked (no tray icon, older version), this process opens the web panel.
func showInstancePanel(targetURL string) {
	appwin.AllowForeground()
	if !tray.AskOpenPanel() {
		showWebPanel(targetURL)
	}
}

// showWebPanel shows the web panel: an open panel window is brought to the front (restored when
// minimized); only when there is none is a new one opened.
func showWebPanel(targetURL string) {
	panelMu.Lock()
	defer panelMu.Unlock()
	profile := uiProfileDir()
	if appwin.FocusPanel(profile) {
		return
	}
	if since := time.Since(panelOpenedAt); since < panelStartGrace {
		if appwin.WaitPanel(profile, panelStartGrace-since) {
			return
		}
	}
	openBrowser(targetURL)
	panelOpenedAt = time.Now()
}
