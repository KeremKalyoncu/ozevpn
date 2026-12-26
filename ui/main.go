// Command ozevpn-ui is the main window of OzeVPN. It runs only while the window is open, without
// administrator rights, and talks to the running OzeVPN. See docs/UI-PLAN.md.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// version is set to the core's version by the build; "dev" skips the comparison.
var version = "dev"

// browserArgs is filled only by test builds (debug.go); a shipped window has no debugging port.
var browserArgs []string

const (
	minimisedLimit = 5 * time.Minute
	watchEvery     = 10 * time.Second
	watchFailures  = 3
	idleRetry      = 30 * time.Second
)

// The window and taskbar icon comes from rsrc_windows_amd64.syso. To rebuild it, from the
// repository root: go run ./tools/winicon, then in ui/:
//
//	wails3 generate syso -arch amd64 -icon icon.ico -manifest app.manifest -out rsrc_windows_amd64.syso
func main() {
	dir := flag.String("dir", filepath.Join(os.Getenv("LOCALAPPDATA"), "OzeVPN"), "OzeVPN veri klasörü")
	flag.Parse()

	c := &core{dir: *dir}
	var window *application.WebviewWindow
	app := application.New(application.Options{
		Name:   "OzeVPN",
		Assets: application.AssetOptions{Handler: c.handler()},
		Windows: application.WindowsOptions{
			AdditionalBrowserArgs: browserArgs,
			// Next to the settings it belongs to, instead of a folder in the roaming profile.
			WebviewUserDataPath: filepath.Join(*dir, "webview"),
		},
		SingleInstance: &application.SingleInstanceOptions{
			// One window per data folder, so a development copy does not focus the installed one.
			UniqueID: instanceID(*dir),
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				window.Restore()
				window.Focus()
			},
		},
	})
	window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "OzeVPN", Width: 900, Height: 720, MinWidth: 420, MinHeight: 480, URL: "/app/main.html",
		BackgroundColour: application.NewRGB(8, 10, 15),
	})

	var mu sync.Mutex
	var idle *time.Timer
	window.OnWindowEvent(events.Common.WindowMinimise, func(*application.WindowEvent) {
		mu.Lock()
		defer mu.Unlock()
		if idle != nil {
			idle.Stop()
		}
		idle = time.AfterFunc(minimisedLimit, func() { quitWhenIdle(c.busy, app.Quit, idleRetry) })
	})
	window.OnWindowEvent(events.Common.WindowUnMinimise, func(*application.WindowEvent) {
		mu.Lock()
		defer mu.Unlock()
		if idle != nil {
			idle.Stop()
		}
	})

	go watch(c, app.Quit)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// quitWhenIdle closes the window, after a running measurement or update has finished.
func quitWhenIdle(busy func() bool, quit func(), retry time.Duration) {
	for busy() {
		time.Sleep(retry)
	}
	quit()
}

// instanceID is a mutex name for the data folder: Windows refuses backslashes in such names.
func instanceID(dir string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(filepath.Clean(dir))))
	return "ozevpn-ui-" + hex.EncodeToString(sum[:8])
}

// watch closes the window when the core is gone or was replaced by another version: after an
// update the new core starts its own interface.
func watch(c *core, quit func()) {
	failures := 0
	for range time.Tick(watchEvery) {
		h, err := probe(context.Background(), c.address())
		if err != nil {
			c.token.Store(nil)
			if failures++; failures >= watchFailures {
				quit()
			}
			continue
		}
		failures = 0
		if version != "dev" && h.Version != version {
			quit()
		}
	}
}
