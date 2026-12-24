package appwatch

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"ozevpn/internal/config"
)

type fakeSys struct {
	active  bool
	running map[string]bool
	started []string
	open    []string
}

func (f *fakeSys) watcher() *Watcher {
	return New(Options{
		Services: config.Services,
		Running: func(names []string) map[string]bool {
			out := map[string]bool{}
			for _, n := range names {
				if f.running[n] {
					out[n] = true
				}
			}
			return out
		},
		Active:  func() bool { return f.active },
		OnStart: func(s config.Service) { f.started = append(f.started, s.ID) },
		OnOpen: func(svcs []config.Service) {
			for _, s := range svcs {
				f.open = append(f.open, s.ID)
			}
		},
	})
}

func TestWatcherReportsLaunchOncePerActivePeriod(t *testing.T) {
	f := &fakeSys{active: true, running: map[string]bool{}}
	w := f.watcher()

	w.Poll() // baseline
	f.running["discord.exe"] = true
	w.Poll()
	if len(f.started) != 1 || f.started[0] != "discord" {
		t.Fatalf("started = %v, want [discord]", f.started)
	}

	// Closed and reopened in the same connection: no second notice.
	f.running["discord.exe"] = false
	w.Poll()
	f.running["discord.exe"] = true
	w.Poll()
	if len(f.started) != 1 {
		t.Fatalf("reopen in the same period notified again: %v", f.started)
	}
	if len(f.open) != 1 || f.open[0] != "discord" {
		t.Fatalf("a reopened app must be tested again without a launch notice: %v", f.open)
	}

	// Disconnect, reconnect, then open: a new period notifies again.
	f.running["discord.exe"] = false
	f.active = false
	w.Poll()
	f.active = true
	w.Poll()
	f.running["discord.exe"] = true
	w.Poll()
	if len(f.started) != 2 {
		t.Fatalf("launch in a new period was not reported: %v", f.started)
	}
}

func TestWatcherIgnoresAppsOpenBeforeThePeriod(t *testing.T) {
	f := &fakeSys{active: false, running: map[string]bool{"robloxplayerbeta.exe": true}}
	w := f.watcher()
	w.Poll()
	f.active = true
	w.Poll()
	w.Poll()
	if len(f.started) != 0 {
		t.Fatalf("an app already open on connect must not be announced: %v", f.started)
	}
	if len(f.open) != 1 || f.open[0] != "roblox" {
		t.Fatalf("an app already open on connect must be handed over for a test once: %v", f.open)
	}
}

func TestWatcherSkipsSnapshotWhileInactive(t *testing.T) {
	calls := 0
	w := New(Options{
		Services: config.Services,
		Running:  func([]string) map[string]bool { calls++; return nil },
		Active:   func() bool { return false },
		OnStart:  func(config.Service) {},
	})
	w.Poll()
	w.Poll()
	if calls != 0 {
		t.Fatalf("process list read %d times while disconnected", calls)
	}
}

func TestNotice(t *testing.T) {
	discord, _ := config.ServiceByID("discord")
	browsers, _ := config.ServiceByID("browsers")
	cfg := config.DefaultConfig()

	title, text, ok := Notice(cfg, discord)
	if !ok || title != "Discord açıldı" || !strings.Contains(text, "Önerilen: DPI kırıcı") || !strings.Contains(text, "Tam Koruma") {
		t.Errorf("automatic with suggestion: %q / %q / %v", title, text, ok)
	}
	if _, _, ok := Notice(cfg, browsers); ok {
		t.Error("an automatic service without a suggestion must not notify")
	}

	cfg.ServiceRoutes = map[string]config.Route{"discord": config.RouteTunnel, "browsers": config.RouteEurope}
	if _, text, ok := Notice(cfg, discord); !ok || !strings.HasPrefix(text, "Hızlı tünel (WARP) uygulanıyor") {
		t.Errorf("pinned route: %q / %v", text, ok)
	}
	if _, text, ok := Notice(cfg, browsers); !ok || !strings.HasPrefix(text, "Avrupa (Tor, web) uygulanıyor") {
		t.Errorf("pinned browsers: %q / %v", text, ok)
	}
}

func TestNoticeFollowsPanelLanguage(t *testing.T) {
	discord, _ := config.ServiceByID("discord")
	browsers, _ := config.ServiceByID("browsers")
	cfg := config.DefaultConfig()
	cfg.Language = "en"
	cfg.Mode = config.ModeSmartSplit

	title, text, ok := Notice(cfg, discord)
	if !ok || title != "Discord opened" || !strings.Contains(text, "Suggested: DPI bypass · local IP") || !strings.Contains(text, "Hybrid Split") {
		t.Errorf("english suggestion: %q / %q / %v", title, text, ok)
	}
	cfg.ServiceRoutes = map[string]config.Route{"browsers": config.RouteEurope}
	if title, text, ok := Notice(cfg, browsers); !ok || title != "Web browsers opened" || !strings.HasPrefix(text, "Europe (Tor, web) is applied") {
		t.Errorf("english pinned browsers: %q / %q / %v", title, text, ok)
	}
	// Every language must name every route and mode, or a notice would read "Suggested: ."
	for lang, tx := range noticeTexts {
		for _, r := range []config.Route{config.RouteDirect, config.RouteDPI, config.RouteTunnel, config.RouteEurope} {
			if tx.routes[r] == "" {
				t.Errorf("%s: no label for route %q", lang, r)
			}
		}
		for _, m := range []config.Mode{config.ModeGlobalUnrestricted, config.ModeSmartSplit, config.ModeProxyPAC, config.ModeDPIBypass} {
			if tx.modes[m] == "" {
				t.Errorf("%s: no label for mode %q", lang, m)
			}
		}
	}

	cfg.Language = "de" // not offered: falls back to Turkish instead of an empty text
	if title, _, _ := Notice(cfg, discord); title != "Discord açıldı" {
		t.Errorf("unknown language fallback: %q", title)
	}
}

func TestRunningServicesSkipsSnapshotWithoutProcesses(t *testing.T) {
	webOnly := []config.Service{{ID: "wattpad", Domains: []string{"wattpad.com"}}}
	got := RunningServices(webOnly, func([]string) map[string]bool {
		t.Fatal("no process names to look for: the process list must not be read")
		return nil
	})
	if len(got) != 0 {
		t.Errorf("running = %v, want none", got)
	}
}

func TestSessionRunningFindsThisProcess(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("process list is read on Windows only")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	self := strings.ToLower(filepath.Base(exe))
	got := SessionRunning([]string{self, "surely-not-running-ozevpn.exe"})
	if !got[self] || got["surely-not-running-ozevpn.exe"] {
		t.Errorf("SessionRunning = %v, want only %s", got, self)
	}
}
