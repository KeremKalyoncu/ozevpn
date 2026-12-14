package appwatch

import (
	"strings"
	"testing"

	"ozevpn/internal/config"
)

type fakeSys struct {
	active  bool
	running map[string]bool
	started []string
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
