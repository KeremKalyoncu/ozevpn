// Package appwatch notices when a catalog app (Discord, Roblox, ...) starts while the VPN is
// connected, so the tray can say which route it takes.
package appwatch

import (
	"context"
	"fmt"
	"strings"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/winapi"
)

// DefaultInterval is how often the process list is read: one Toolhelp snapshot, cheap, and
// quick enough that the notice shows while the app is still opening.
const DefaultInterval = 3 * time.Second

// Options wires the watcher to the system. Running returns the lowercase image names among names
// that have a running process. Active reports whether launches should be watched (connected and
// notices enabled); OnStart is called for a service that started during the active period.
// OnOpen gets the services whose launch is not announced: the ones already open when the period
// began, and one that was closed and opened again.
type Options struct {
	Interval time.Duration
	Services func() []config.Service
	Running  func(names []string) map[string]bool
	Active   func() bool
	OnStart  func(svc config.Service)
	OnOpen   func(svcs []config.Service)
}

// Watcher keeps what it saw at the last poll. It reports a start at most once per active period,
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

// RunningServices returns the ids of the services with a running app, reading the process list
// once through running (see Options.Running).
func RunningServices(svcs []config.Service, running func(names []string) map[string]bool) map[string]bool {
	var names []string
	for _, s := range svcs {
		for _, p := range s.Processes {
			names = append(names, strings.ToLower(p))
		}
	}
	now := map[string]bool{}
	if len(names) == 0 {
		return now
	}
	up := running(names)
	for _, s := range svcs {
		for _, p := range s.Processes {
			if up[strings.ToLower(p)] {
				now[s.ID] = true
				break
			}
		}
	}
	return now
}

// SessionRunning is Options.Running for the real system: processes of the current Windows
// session only, so another signed-in user's Discord does not count.
func SessionRunning(names []string) map[string]bool {
	self := winapi.CurrentSession()
	out := map[string]bool{}
	for _, p := range winapi.ProcessesNamed(names...) {
		if p.Session == self {
			out[p.Name] = true
		}
	}
	return out
}

// Poll reads the process list once and reports services that started since the last poll.
func (w *Watcher) Poll() {
	if !w.opts.Active() {
		w.prev, w.notified = nil, nil // a new active period starts from a fresh baseline
		return
	}
	svcs := w.opts.Services()
	now := RunningServices(svcs, w.opts.Running)
	first := w.prev == nil
	if first {
		w.notified = map[string]bool{}
	}
	var open []config.Service
	for _, s := range svcs {
		switch {
		case !now[s.ID] || w.prev[s.ID]:
		case first || w.notified[s.ID]:
			open = append(open, s)
		default:
			w.notified[s.ID] = true
			w.opts.OnStart(s)
		}
	}
	w.prev = now
	if len(open) > 0 {
		w.opts.OnOpen(open)
	}
}

// noticeText holds the tray strings in one language; the panel's language picks the set.
type noticeText struct {
	opened, applying, following string
	blocked, works              string
	routes                      map[config.Route]string
	modes                       map[config.Mode]string
	names                       map[string]string // catalog names that differ from the Turkish one
}

var noticeTexts = map[string]noticeText{
	"tr": {
		opened:    "%s açıldı",
		applying:  "%s uygulanıyor. Değiştirmek için tıkla.",
		following: "Şu an bağlantı modunu izliyor (%s). Önerilen: %s. Seçmek için tıkla, Servis Yolları'ndan uygula.",
		blocked:   "%s açılmıyor olabilir",
		works:     "%s yolu çalışıyor. Seçmek için tıkla, Servis Yolları'ndan uygula.",
		routes: map[config.Route]string{
			config.RouteDirect: "Direkt · Türk IP",
			config.RouteDPI:    "DPI kırıcı · Türk IP",
			config.RouteTunnel: "Hızlı tünel (WARP)",
			config.RouteEurope: "Avrupa (Tor, web)",
		},
		modes: map[config.Mode]string{
			config.ModeGlobalUnrestricted: "Tam Koruma",
			config.ModeSmartSplit:         "Hibrit TR",
			config.ModeProxyPAC:           "Seçili Siteler",
			config.ModeDPIBypass:          "Türk IP · Tam Hız",
		},
	},
	"en": {
		opened:    "%s opened",
		applying:  "%s is applied. Click to change it.",
		following: "It follows the connection mode now (%s). Suggested: %s. Click, then pick it in Per-service Routes.",
		blocked:   "%s may not be opening",
		works:     "The %s route works. Click, then pick it in Per-service Routes.",
		routes: map[config.Route]string{
			config.RouteDirect: "Direct · local IP",
			config.RouteDPI:    "DPI bypass · local IP",
			config.RouteTunnel: "Fast tunnel (WARP)",
			config.RouteEurope: "Europe (Tor, web)",
		},
		modes: map[config.Mode]string{
			config.ModeGlobalUnrestricted: "Full Protection",
			config.ModeSmartSplit:         "Hybrid Split",
			config.ModeProxyPAC:           "Selected Sites",
			config.ModeDPIBypass:          "Local IP · Full Speed",
		},
		names: map[string]string{"browsers": "Web browsers"},
	},
}

func textsFor(language string) noticeText {
	if tx, found := noticeTexts[language]; found {
		return tx
	}
	return noticeTexts["tr"]
}

func (tx noticeText) name(svc config.Service) string {
	if n := tx.names[svc.ID]; n != "" {
		return n
	}
	return svc.Name
}

// Notice is the tray text for svc starting under cfg, in the panel's language. ok is false when
// there is nothing worth saying: the service is on automatic and has no suggestion (browsers
// open all day).
func Notice(cfg config.Config, svc config.Service) (title, text string, ok bool) {
	tx := textsFor(cfg.Language)
	title = fmt.Sprintf(tx.opened, tx.name(svc))
	if r := cfg.ServiceRoute(svc.ID); r != config.RouteAuto {
		return title, fmt.Sprintf(tx.applying, tx.routes[r]), true
	}
	if svc.Suggested == config.RouteAuto {
		return "", "", false
	}
	mode := tx.modes[cfg.Mode]
	if mode == "" {
		mode = tx.modes[config.ModeGlobalUnrestricted]
	}
	return title, fmt.Sprintf(tx.following, mode, tx.routes[svc.Suggested]), true
}
