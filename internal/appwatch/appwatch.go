// Package appwatch notices when a catalog app (Discord, Roblox, ...) starts while the VPN is
// connected, so the tray can say which route it takes.
package appwatch

import (
	"context"
	"strings"
	"time"

	"ozevpn/internal/config"
)

// DefaultInterval is how often the process list is read: one Toolhelp snapshot, cheap, and
// quick enough that the notice shows while the app is still opening.
const DefaultInterval = 3 * time.Second

// Options wires the watcher to the system. Running returns the lowercase image names among names
// that have a running process. Active reports whether launches should be watched (connected and
// notices enabled); OnStart is called for a service that started during the active period.
type Options struct {
	Interval time.Duration
	Services func() []config.Service
	Running  func(names []string) map[string]bool
	Active   func() bool
	OnStart  func(svc config.Service)
}

// Watcher keeps what it saw at the last poll. It reports a service at most once per active period,
// and never for an app that was already open when the period began.
type Watcher struct {
	opts     Options
	prev     map[string]bool // service id -> running at the last poll; nil while inactive
	notified map[string]bool
}

func New(opts Options) *Watcher {
	if opts.Interval <= 0 {
		opts.Interval = DefaultInterval
	}
	return &Watcher{opts: opts}
}

// Run polls until ctx is done.
func (w *Watcher) Run(ctx context.Context) {
	t := time.NewTicker(w.opts.Interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			w.Poll()
		}
	}
}

// Poll reads the process list once and reports services that started since the last poll.
func (w *Watcher) Poll() {
	if !w.opts.Active() {
		w.prev, w.notified = nil, nil // a new active period starts from a fresh baseline
		return
	}
	svcs := w.opts.Services()
	var names []string
	for _, s := range svcs {
		for _, p := range s.Processes {
			names = append(names, strings.ToLower(p))
		}
	}
	running := w.opts.Running(names)
	now := map[string]bool{}
	for _, s := range svcs {
		for _, p := range s.Processes {
			if running[strings.ToLower(p)] {
				now[s.ID] = true
				break
			}
		}
	}
	first := w.prev == nil
	if first {
		w.notified = map[string]bool{}
	}
	for _, s := range svcs {
		if now[s.ID] && !first && !w.prev[s.ID] && !w.notified[s.ID] {
			w.notified[s.ID] = true
			w.opts.OnStart(s)
		}
	}
	w.prev = now
}

var routeLabels = map[config.Route]string{
	config.RouteDirect: "Direkt · Türk IP",
	config.RouteDPI:    "DPI kırıcı · Türk IP",
	config.RouteTunnel: "Hızlı tünel (WARP)",
	config.RouteEurope: "Avrupa (Tor, web)",
}

var modeLabels = map[config.Mode]string{
	config.ModeGlobalUnrestricted: "Tam Koruma",
	config.ModeSmartSplit:         "Hibrit TR",
	config.ModeProxyPAC:           "Seçili Siteler",
	config.ModeDPIBypass:          "Türk IP · Tam Hız",
}

// Notice is the tray text for svc starting under cfg. ok is false when there is nothing worth
// saying: the service is on automatic and has no suggestion (browsers open all day).
func Notice(cfg config.Config, svc config.Service) (title, text string, ok bool) {
	title = svc.Name + " açıldı"
	if r := cfg.ServiceRoute(svc.ID); r != config.RouteAuto {
		return title, routeLabels[r] + " uygulanıyor. Değiştirmek için tıkla.", true
	}
	if svc.Suggested == config.RouteAuto {
		return "", "", false
	}
	mode := modeLabels[cfg.Mode]
	if mode == "" {
		mode = modeLabels[config.ModeGlobalUnrestricted]
	}
	return title, "Şu an bağlantı modunu izliyor (" + mode + "). Önerilen: " + routeLabels[svc.Suggested] +
		". Seçmek için tıkla, Servis Yolları'ndan uygula.", true
}
