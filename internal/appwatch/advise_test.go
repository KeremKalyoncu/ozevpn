package appwatch

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/probe"
)

// fakeAdvisor answers each tested path from open and down (by path name).
type fakeAdvisor struct {
	Advisor
	open, down map[string]bool
	tested     []string
	texts      []string
	connected  bool
	short      bool // the current path was tried with too short a wait for Tor
}

func newFakeAdvisor(cfg config.Config) *fakeAdvisor {
	f := &fakeAdvisor{open: map[string]bool{}, down: map[string]bool{}, connected: true}
	u := &url.URL{Scheme: "http", Host: "127.0.0.1:1"}
	f.Current = func() *url.URL {
		if !f.connected {
			return nil
		}
		return u
	}
	f.Routes = func() map[config.Route]*url.URL {
		return map[config.Route]*url.URL{config.RouteDirect: u, config.RouteDPI: u, config.RouteTunnel: u, config.RouteEurope: u}
	}
	f.Config = func() config.Config { return cfg }
	f.Test = func(_ context.Context, domain string, paths []probe.Path) probe.RescueReport {
		rep := probe.RescueReport{Domain: domain}
		for _, p := range paths {
			f.tested = append(f.tested, p.Name)
			if p.Name == "current" && p.Timeout < 30*time.Second {
				f.short = true
			}
			rep.Paths = append(rep.Paths, probe.RescuePath{Path: p.Name, Reachable: f.open[p.Name], PathDown: f.down[p.Name]})
		}
		return rep
	}
	f.Notify = func(title, text string) bool { f.texts = append(f.texts, title+" | "+text); return true }
	return f
}

var testService = config.Service{
	ID: "discord", Name: "Discord", Domains: []string{"discord.com"},
	Routes: []config.Route{config.RouteDirect, config.RouteDPI, config.RouteTunnel},
}

func TestAdvisorSuggestsTheCheapestWorkingRouteOnce(t *testing.T) {
	f := newFakeAdvisor(config.Config{ServiceRoutes: map[string]config.Route{"discord": config.RouteDirect}})
	f.open["dpi"], f.open["tunnel"] = true, true
	f.Check(context.Background(), testService)
	f.Check(context.Background(), testService)
	if f.short {
		t.Error("the current path must wait long enough for a sleeping Tor")
	}
	// The pinned route is not offered again and europe is not one of the service's routes.
	if got := strings.Join(f.tested, ","); got != "current,dpi,tunnel" {
		t.Errorf("tested %q", got)
	}
	if len(f.texts) != 1 || !strings.Contains(f.texts[0], "Discord") || !strings.Contains(f.texts[0], "DPI kırıcı") {
		t.Errorf("notices = %v", f.texts)
	}
}

func TestAdvisorStaysQuiet(t *testing.T) {
	cases := map[string]func(*fakeAdvisor){
		"opens":          func(f *fakeAdvisor) { f.open["current"], f.open["dpi"] = true, true },
		"dead path":      func(f *fakeAdvisor) { f.down["current"], f.open["dpi"] = true, true },
		"no route opens": func(*fakeAdvisor) {},
		"disconnected":   func(f *fakeAdvisor) { f.connected, f.open["dpi"] = false, true },
	}
	for name, setup := range cases {
		f := newFakeAdvisor(config.Config{})
		setup(f)
		f.Check(context.Background(), testService)
		if len(f.texts) != 0 {
			t.Errorf("%s: notices = %v", name, f.texts)
		}
	}
	f := newFakeAdvisor(config.Config{})
	f.Check(context.Background(), config.Service{ID: "browsers"})
	if len(f.tested) != 0 {
		t.Errorf("a service without domains was tested: %v", f.tested)
	}
}

func TestAdvisorEnglish(t *testing.T) {
	f := newFakeAdvisor(config.Config{Language: "en"})
	f.open["tunnel"] = true
	f.Check(context.Background(), testService)
	if len(f.texts) != 1 || !strings.Contains(f.texts[0], "may not be opening") || !strings.Contains(f.texts[0], "Fast tunnel") {
		t.Errorf("notices = %v", f.texts)
	}
}

func TestAdvisorWaitsBeforeTestingTheSameServiceAgain(t *testing.T) {
	f := newFakeAdvisor(config.Config{})
	f.open["current"] = true
	f.Check(context.Background(), testService)
	f.Check(context.Background(), testService)
	if len(f.tested) != 1 {
		t.Fatalf("an app reopened at once was tested again: %v", f.tested)
	}
	f.checked["discord"] = time.Now().Add(-recheckAfter)
	f.open["current"], f.open["dpi"] = false, true
	if !f.Check(context.Background(), testService) {
		t.Fatal("a service that stopped opening must be found on a later launch")
	}
}

func TestAdvisorGivesOneNoticeForAppsAlreadyOpen(t *testing.T) {
	works, second := testService, testService
	works.ID, second.ID = "works", "second"
	f := newFakeAdvisor(config.Config{})
	f.open["dpi"] = true
	test := f.Test
	f.Test = func(ctx context.Context, domain string, paths []probe.Path) probe.RescueReport {
		f.open["current"] = domain == "works.example"
		return test(ctx, domain, paths)
	}
	works.Domains = []string{"works.example"}
	f.CheckOpen(context.Background(), []config.Service{works, testService, second})
	if len(f.texts) != 1 || !f.advised["discord"] {
		t.Fatalf("want one notice, for the first service that does not open: %v", f.texts)
	}
}
