package appwatch

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"sync"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/probe"
)

const (
	// The current path may be Tor, and a sleeping Tor takes over 20 s: a shorter wait would
	// report a working service as broken.
	currentTimeout = 30 * time.Second
	// adviseTimeout covers the current-path test plus the ladder, each possibly waking Tor.
	adviseTimeout = 65 * time.Second
)

// Advisor checks whether a launched service opens on its current path and, if not, tells which
// route does. It only tells: no setting changes. Web (TCP) only, so voice and game UDP
// problems go unnoticed.
type Advisor struct {
	// Current is the proxy that takes the same path a browser would; nil while disconnected.
	Current func() *url.URL
	// Routes are the per-route test proxies of the running connection.
	Routes func() map[config.Route]*url.URL
	Config func() config.Config
	Test   func(ctx context.Context, domain string, paths []probe.Path) probe.RescueReport
	Notify func(title, text string) bool

	mu      sync.Mutex
	advised map[string]bool // services already advised about in this session
}

// Check tests svc and notifies when it does not open but another of its routes would.
func (a *Advisor) Check(ctx context.Context, svc config.Service) {
	if len(svc.Domains) == 0 || a.wasAdvised(svc.ID) {
		return
	}
	current := a.Current()
	if current == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, adviseTimeout)
	defer cancel()
	host := svc.Domains[0]
	now := a.Test(ctx, host, []probe.Path{{Name: "current", Proxy: current, Timeout: currentTimeout}})
	// A dead path (or line) says nothing about the service, so there is nothing to advise.
	if len(now.Paths) != 1 || now.Paths[0].Reachable || now.Paths[0].PathDown {
		return
	}
	cfg := a.Config()
	proxies := a.Routes()
	var paths []probe.Path
	for _, r := range []config.Route{config.RouteDirect, config.RouteDPI, config.RouteTunnel, config.RouteEurope} {
		if u := proxies[r]; u != nil && r != cfg.ServiceRoute(svc.ID) && slices.Contains(svc.Routes, r) {
			paths = append(paths, probe.Path{Name: string(r), Proxy: u})
		}
	}
	if len(paths) == 0 {
		return
	}
	best := config.Route("")
	for _, p := range a.Test(ctx, host, paths).Paths {
		if p.Reachable {
			best = config.Route(p.Path)
			break
		}
	}
	// Disconnected while testing: the result belongs to a connection that no longer exists.
	if best == "" || a.Current() == nil {
		return
	}
	title, text := advice(cfg, svc, best)
	slog.Info("route_advice", "service", svc.ID, "route", string(best))
	if !a.Notify(title, text) {
		slog.Warn("route_advice_notify_failed", "service", svc.ID)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.advised == nil {
		a.advised = map[string]bool{}
	}
	a.advised[svc.ID] = true
}

func (a *Advisor) wasAdvised(id string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.advised[id]
}

func advice(cfg config.Config, svc config.Service, route config.Route) (title, text string) {
	tx := textsFor(cfg.Language)
	return fmt.Sprintf(tx.blocked, tx.name(svc)), fmt.Sprintf(tx.works, tx.routes[route])
}
