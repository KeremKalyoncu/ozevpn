package main

import (
	"sync"
	"time"

	"ozevpn/internal/appwin"
)

var (
	panelMu       sync.Mutex
	panelOpenedAt time.Time
)

// panelStartGrace is how long a just-launched panel window may take to appear. Within it a
// second request (double click, tray click while Edge is still starting) waits for that window
// instead of opening another one.
const panelStartGrace = 6 * time.Second

// showPanel shows the control panel: an open panel window is brought to the front (restored
// when minimized); only when there is none is a new one opened. Every "open the panel" path
// (tray click and menu, notification click, a second launch, first start) goes through here.
func showPanel(targetURL string) {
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
