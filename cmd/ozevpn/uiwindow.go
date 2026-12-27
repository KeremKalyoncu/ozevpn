package main

import (
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"ozevpn/internal/appwin"
	"ozevpn/internal/winapi"
)

const (
	uiExeName = "ozevpn-ui.exe"
	// uiStartGrace is how long a failing exit still means the window never worked.
	uiStartGrace = 15 * time.Second
)

// uiProcess is a started window program.
type uiProcess struct {
	wait func() int // blocks, returns the exit code
	kill func()
}

// uiWindow runs the main window, a separate program that holds memory only while it is open.
type uiWindow struct {
	exe, dir string // the program and the data folder it reads
	// onClosed runs when the user closed the window, fallback when the window could not work.
	onClosed, fallback func()

	// Replaced in tests.
	start   func(exe string, args []string) (uiProcess, error)
	webview func() bool

	mu      sync.Mutex
	running *uiProcess
	closing bool
}

func newUIWindow(runtimeDir, dataDir string) *uiWindow {
	if abs, err := filepath.Abs(dataDir); err == nil {
		dataDir = abs
	}
	return &uiWindow{
		exe: filepath.Join(runtimeDir, "bin", uiExeName), dir: dataDir,
		start: startUI, webview: hasWebView2,
	}
}

// hasWebView2 reports the Edge WebView2 runtime the window is drawn with, installed for the
// machine or for this user.
// https://learn.microsoft.com/microsoft-edge/webview2/concepts/distribution
func hasWebView2() bool {
	const client = `Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`
	for _, at := range []struct {
		root winapi.Root
		path string
	}{
		{winapi.LocalMachine, `SOFTWARE\WOW6432Node\` + client},
		{winapi.LocalMachine, `SOFTWARE\` + client},
		{winapi.CurrentUser, `Software\` + client},
	} {
		if v, ok := winapi.String(at.root, at.path, "pv"); ok && v != "" && v != "0.0.0.0" {
			return true
		}
	}
	return false
}

// startUI starts the window without administrator rights. A web view is never run elevated: when
// that cannot be done, the caller uses the native window.
func startUI(exe string, args []string) (uiProcess, error) {
	var p *os.Process
	if winapi.IsElevated() {
		var err error
		if p, err = winapi.StartUnelevatedProcess(exe, args); err != nil {
			return uiProcess{}, err
		}
	} else {
		cmd := exec.Command(exe, args...)
		if err := cmd.Start(); err != nil {
			return uiProcess{}, err
		}
		p = cmd.Process
	}
	return uiProcess{
		wait: func() int {
			state, err := p.Wait()
			if err != nil {
				return -1
			}
			return state.ExitCode()
		},
		kill: func() { _ = p.Kill() },
	}, nil
}

// open shows the window. When it is already open the program started here only asks the running
// one to come to the front, and exits.
func (u *uiWindow) open() error {
	if _, err := os.Stat(u.exe); err != nil {
		return err
	}
	if !u.webview() {
		return errors.New("WebView2 is not installed")
	}
	appwin.AllowForeground()
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.closing {
		return nil
	}
	p, err := u.start(u.exe, []string{"-dir", u.dir})
	if err != nil {
		return err
	}
	if u.running != nil {
		go p.wait()
		return nil
	}
	u.running = &p
	go u.watch(&p, time.Now())
	return nil
}

func (u *uiWindow) watch(p *uiProcess, started time.Time) {
	code := p.wait()
	u.mu.Lock()
	if u.running == p {
		u.running = nil
	}
	closing := u.closing
	u.mu.Unlock()
	switch {
	case closing:
	case code != 0 && time.Since(started) < uiStartGrace:
		slog.Warn("ui_window_failed", "code", code)
		if u.fallback != nil {
			u.fallback()
		}
	case u.onClosed != nil:
		u.onClosed()
	}
}

// close ends the window; no new one is opened afterwards.
func (u *uiWindow) close() {
	if u == nil {
		return
	}
	u.mu.Lock()
	u.closing = true
	p := u.running
	u.mu.Unlock()
	if p != nil {
		p.kill()
	}
	closeStrayUIs()
}

// ownUI reports whether path is a window program extracted by OzeVPN. A copy built for
// development, elsewhere, is left alone.
func ownUI(path string) bool {
	return strings.EqualFold(filepath.Base(path), uiExeName) &&
		strings.Contains(strings.ToLower(filepath.Clean(path)), strings.ToLower(filepath.Join("OzeVPN", "runtime")+string(filepath.Separator)))
}

// closeStrayUIs ends windows this process did not start: another instance's, or one left behind.
func closeStrayUIs() {
	for _, p := range winapi.ProcessesNamed(uiExeName) {
		if ownUI(p.Path) {
			if err := winapi.Terminate(p.PID); err != nil {
				slog.Warn("ui_window_close_failed", "error", err.Error())
			}
		}
	}
}
