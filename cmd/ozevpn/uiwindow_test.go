package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

type fakeUI struct {
	exit   chan int
	killed atomic.Bool
}

func newFakeWindow(t *testing.T) (*uiWindow, *[]*fakeUI, *atomic.Int32, *atomic.Int32) {
	t.Helper()
	u := newUIWindow(t.TempDir(), t.TempDir())
	if err := os.MkdirAll(filepath.Dir(u.exe), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(u.exe, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var started []*fakeUI
	var closed, failed atomic.Int32
	u.webview = func() bool { return true }
	u.onClosed = func() { closed.Add(1) }
	u.fallback = func() { failed.Add(1) }
	u.start = func(_ string, args []string) (uiProcess, error) {
		if len(args) != 2 || args[0] != "-dir" || !filepath.IsAbs(args[1]) {
			t.Errorf("arguments %q", args)
		}
		f := &fakeUI{exit: make(chan int, 1)}
		started = append(started, f)
		return uiProcess{wait: func() int { return <-f.exit }, kill: func() { f.killed.Store(true); f.exit <- 1 }}, nil
	}
	return u, &started, &closed, &failed
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(2 * time.Second); !ok(); {
		if time.Now().After(end) {
			t.Fatal("timed out: " + what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestUIWindowTracksOneProgram(t *testing.T) {
	u, started, closed, failed := newFakeWindow(t)
	for range 2 {
		if err := u.open(); err != nil {
			t.Fatal(err)
		}
	}
	// The second start only brings the first forward; its exit is not a closed window.
	(*started)[1].exit <- 0
	(*started)[0].exit <- 0
	eventually(t, "closed", func() bool { return closed.Load() == 1 })
	time.Sleep(20 * time.Millisecond)
	if closed.Load() != 1 || failed.Load() != 0 {
		t.Fatalf("closed %d, failed %d", closed.Load(), failed.Load())
	}
}

func TestUIWindowFallsBackWhenItDiesAtStart(t *testing.T) {
	u, started, closed, failed := newFakeWindow(t)
	if err := u.open(); err != nil {
		t.Fatal(err)
	}
	(*started)[0].exit <- 2
	eventually(t, "fallback", func() bool { return failed.Load() == 1 })
	if closed.Load() != 0 {
		t.Fatal("a failed start is not a closed window")
	}
}

func TestUIWindowCloseKillsWithoutCallbacks(t *testing.T) {
	u, started, closed, failed := newFakeWindow(t)
	if err := u.open(); err != nil {
		t.Fatal(err)
	}
	u.close()
	eventually(t, "killed", func() bool { return (*started)[0].killed.Load() })
	time.Sleep(20 * time.Millisecond)
	if closed.Load() != 0 || failed.Load() != 0 {
		t.Fatalf("closed %d, failed %d", closed.Load(), failed.Load())
	}
	if err := u.open(); err != nil || len(*started) != 1 {
		t.Fatalf("opened again after close: %v, %d", err, len(*started))
	}
}

func TestUIWindowCannotOpen(t *testing.T) {
	u, _, _, _ := newFakeWindow(t)
	u.webview = func() bool { return false }
	if u.open() == nil {
		t.Error("opened without WebView2")
	}
	u.webview = func() bool { return true }
	u.start = func(string, []string) (uiProcess, error) { return uiProcess{}, errors.New("no shell") }
	if u.open() == nil {
		t.Error("a failed start must be reported")
	}
	u.exe += ".missing"
	if u.open() == nil {
		t.Error("opened a program that is not there")
	}
}

func TestOnlyExtractedWindowsAreClosed(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows paths")
	}
	for path, want := range map[string]bool{
		`C:\Program Files\OzeVPN\runtime\abc123\bin\ozevpn-ui.exe`:    true,
		`C:\Users\a\AppData\Local\OzeVPN\runtime\x\bin\OzeVPN-UI.exe`: true,
		`C:\src\ozevpn\ui\ozevpn-ui.exe`:                              false,
		`C:\Program Files\OzeVPN\runtime\abc123\bin\sing-box.exe`:     false,
		"": false,
	} {
		if got := ownUI(filepath.FromSlash(path)); got != want {
			t.Errorf("ownUI(%q) = %v", path, got)
		}
	}
}
