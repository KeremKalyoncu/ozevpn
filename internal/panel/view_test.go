package panel

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/probe"
)

func TestView(t *testing.T) {
	tr := langs["tr"]
	services := []config.Service{{ID: "discord", Name: "Discord"}, {ID: "browsers", Name: "x"}, {ID: "steam", Name: "Steam"}}
	on := status{State: "Connected", Admin: true, Uptime: 3725, Down: 2411725, Up: 1024, TotalDown: 1 << 30}
	country := func(code string) string { return "ülke " + code }
	for name, c := range map[string]struct {
		in   facts
		want view
	}{
		"before the first answer": {facts{}, view{title: "…", busy: true, exit: "—", scope: tr.browserOnly, traffic: "—"}},
		"off":                     {facts{status: status{State: "Disconnected", Admin: true}}, view{title: tr.off, sub: tr.ready, exit: "—", scope: tr.wholeSystem, traffic: "—"}},
		"last start failed":       {facts{status: status{State: "Disconnected", LastError: "neden"}}, view{title: tr.off, sub: "neden", bad: true, exit: "—", scope: tr.browserOnly, traffic: "—"}},
		"connecting hides an old failure": {facts{status: status{State: "Connecting", Admin: true}, failed: errors.New("x"), pending: 1},
			view{phase: phaseConnecting, title: tr.connecting, sub: tr.connectingSub, busy: true, exit: "—", scope: tr.wholeSystem, traffic: "—"}},
		"on, full": {facts{status: on, exit: probe.TraceInfo{Location: "DE"}},
			view{phase: phaseOn, title: tr.connected, sub: tr.fullSub, uptime: "01:02:05", exit: "ülke DE", scope: tr.wholeSystem, traffic: "↓ 2.3 MB/s · ↑ 1.0 KB/s · 1.00 GB"}},
		"on, Tor exit, smart": {facts{status: on, mode: config.ModeSmartSplit, exit: probe.TraceInfo{Location: "NL", ViaTor: true}},
			view{phase: phaseOn, title: tr.connected, sub: tr.smartSub, uptime: "01:02:05", exit: "ülke NL · Tor", scope: tr.wholeSystem, traffic: "↓ 2.3 MB/s · ↑ 1.0 KB/s · 1.00 GB"}},
		"action failed": {facts{status: on, mode: config.ModeProxyPAC, failed: errors.New("http")},
			view{phase: phaseOn, title: tr.connected, sub: tr.failed, bad: true, uptime: "01:02:05", exit: "—", scope: tr.picked, traffic: "↓ 2.3 MB/s · ↑ 1.0 KB/s · 1.00 GB"}},
		"no answer": {facts{status: on, mode: config.ModeDPIBypass, err: errors.New("gone")},
			view{phase: phaseBroken, title: tr.noAPI, sub: tr.noAPISub, busy: true, exit: "—", scope: tr.dpi, traffic: "—"}},
	} {
		c.want.counts, c.want.latency = [5]int{4: 3}, tr.noLatency
		if got := tr.view(c.in, services, country); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", name, got, c.want)
		}
	}

	got := tr.view(facts{
		routes: map[string]config.Route{"discord": config.RouteDPI, "steam": config.RouteDirect}, running: []string{"browsers", "discord"}, latency: 42,
	}, services, country)
	if got.counts != [5]int{1, 1, 0, 0, 1} || got.openNow != "Şu an açık: Discord → DPI kırıcı · Web tarayıcıları → Otomatik" || got.latency != "42 ms" {
		t.Errorf("routes: %+v", got)
	}
	if v := tr.view(facts{testing: true, latency: 42}, nil, country); v.latency != tr.measuring {
		t.Errorf("while measuring: %q", v.latency)
	}
}

func TestExitWatch(t *testing.T) {
	var w exitWatch
	now := time.Unix(1000, 0)
	step := func(after time.Duration, s status, known, allowed, want bool, period int) {
		t.Helper()
		now = now.Add(after)
		if got := w.next(s, known, allowed, now); got != want || w.period != period {
			t.Fatalf("ask %v in period %d, want %v in %d", got, w.period, want, period)
		}
	}
	on := func(up int64) status { return status{State: "Connected", Uptime: up} }
	step(0, status{State: "Connecting"}, false, true, false, 0)
	step(0, on(0), false, true, false, 0) // too early
	step(2*time.Second, on(2), false, false, false, 0)
	step(time.Second, on(3), false, true, true, 0)
	step(time.Second, on(4), false, true, false, 0) // still waiting for the answer
	step(exitRetry, on(34), false, true, true, 0)
	step(exitRetry, on(64), true, true, false, 0) // known
	tor := on(65)
	tor.TorAlive = true
	step(time.Second, tor, true, true, false, 1) // the old answer no longer counts
	tor.Uptime = 68
	step(3*time.Second, tor, false, true, true, 1)
	step(time.Second, status{State: "Disconnected"}, true, true, false, 2)
	step(time.Second, status{State: "Disconnected"}, false, true, false, 2)
	step(time.Second, on(0), false, true, false, 2)
}

func TestGeometry(t *testing.T) {
	overlap := func(a, b rect) bool {
		return a.x < b.right() && b.x < a.right() && a.y < b.bottom() && b.y < a.bottom()
	}
	for _, n := range []int{0, 1, 13, 18, 19, 40} {
		g := arrange(n)
		hero := []rect{g.power.inset(-9), g.title, g.sub, g.exit, g.scope, g.traffic, g.latency, g.measure}
		side := append([]rect{g.heading, g.hint, g.sums, g.now}, g.tiles...)
		if len(g.tiles) != n {
			t.Fatalf("%d services: %d tiles", n, len(g.tiles))
		}
		for _, group := range []struct {
			card  rect
			parts []rect
		}{{g.hero, hero}, {g.services, side}, {rect{0, 0, g.w, g.h}, []rect{g.logo, g.brand, g.more, g.hero, g.services}}} {
			for i, a := range group.parts {
				if a.x < group.card.x || a.y < group.card.y || a.right() > group.card.right() || a.bottom() > group.card.bottom() {
					t.Errorf("%d services: %+v leaves its card %+v", n, a, group.card)
				}
				for _, b := range group.parts[i+1:] {
					if overlap(a, b) {
						t.Errorf("%d services: %+v and %+v overlap", n, a, b)
					}
				}
			}
		}
	}
}

func TestFitScale(t *testing.T) {
	g := arrange(13)
	for _, c := range []struct {
		dpi, w, h int
		full      bool
	}{{96, 1366, 689, true}, {120, 1920, 1000, true}, {144, 1920, 984, true}, {192, 3840, 2000, true}, {192, 1920, 970, false}} {
		s := g.fitScale(c.dpi, c.w, c.h)
		if g.w*s > float32(c.w)+0.5 || g.h*s > float32(c.h)+0.5 || (s == float32(c.dpi)/96) != c.full {
			t.Errorf("%d DPI on %dx%d: scale %.2f", c.dpi, c.w, c.h, s)
		}
	}
}

func TestBothLanguagesAreComplete(t *testing.T) {
	for code, l := range langs {
		v := reflect.ValueOf(l)
		for i := range v.NumField() {
			if f := v.Field(i); f.Kind() == reflect.String && f.String() == "" {
				t.Errorf("%s: %s is empty", code, v.Type().Field(i).Name)
			}
		}
		if l.code != code {
			t.Errorf("%s calls itself %q", code, l.code)
		}
		for _, r := range summaryRoutes {
			if l.routes[r] == "" || l.short[r] == "" || l.notes[r] == "" {
				t.Errorf("%s: missing text for route %q", code, r)
			}
		}
	}
	if textsFor("de").code != "tr" {
		t.Error("an unknown language must fall back to Turkish")
	}
}

func TestSizesAndTimes(t *testing.T) {
	for in, want := range map[int64]string{0: "0 B", 1023: "1023 B", 1536: "1.5 KB", 5 << 20: "5.0 MB", 3 << 29: "1.50 GB"} {
		if got := size(in); got != want {
			t.Errorf("size(%d) = %q, want %q", in, got, want)
		}
	}
	for in, want := range map[int64]string{0: "00:00", 754: "12:34", 3600: "01:00:00"} {
		if got := duration(in); got != want {
			t.Errorf("duration(%d) = %q, want %q", in, got, want)
		}
	}
}
