package panel

import (
	"fmt"
	"slices"
	"strings"

	"ozevpn/internal/config"
	"ozevpn/internal/probe"
)

// phase is what the power button and the hero card are colored by.
type phase int

const (
	phaseOff phase = iota
	phaseConnecting
	phaseOn
	phaseBroken // the local API does not answer
)

// facts is everything the window knows; view turns it into what it shows.
type facts struct {
	status  status
	err     error // of the last status call
	failed  error // of the last action
	mode    config.Mode
	routes  map[string]config.Route
	running []string
	exit    probe.TraceInfo
	latency int64
	pending int
	testing bool
}

// view holds the texts of the window, so that drawing and the screen reader's names agree.
type view struct {
	phase                         phase
	title, uptime, sub            string
	bad                           bool // sub is an error
	busy                          bool // the buttons wait
	exit, scope, traffic, latency string
	openNow                       string
	running                       []string
	counts                        [5]int // services per route, in the order of summaryRoutes
}

var summaryRoutes = [5]config.Route{config.RouteDirect, config.RouteDPI, config.RouteTunnel, config.RouteEurope, config.RouteAuto}

// scopeOf says which traffic the tunnel takes, as the web panel does.
func (t texts) scopeOf(mode config.Mode, admin bool) (badge, sub string) {
	switch {
	case mode == config.ModeProxyPAC:
		return t.picked, t.pickedSub
	case mode == config.ModeDPIBypass:
		return t.dpi, t.dpiSub
	case !admin:
		return t.browserOnly, t.browserSub
	case mode == config.ModeSmartSplit:
		return t.wholeSystem, t.smartSub
	}
	return t.wholeSystem, t.fullSub
}

func (t texts) view(f facts, services []config.Service, country func(code string) string) view {
	s := f.status
	v := view{exit: t.noExit, traffic: t.noExit, latency: t.noLatency, running: f.running}
	scope, scopeSub := t.scopeOf(f.mode, s.Admin)
	v.scope = scope
	switch {
	case f.err != nil:
		v.phase, v.title, v.sub = phaseBroken, t.noAPI, t.noAPISub
	case s.State == "": // before the first answer
		v.title = "…"
	case s.connected():
		v.phase, v.title, v.sub, v.uptime = phaseOn, t.connected, scopeSub, duration(s.Uptime)
		v.traffic = fmt.Sprintf("↓ %s/s · ↑ %s/s · %s", size(s.Down), size(s.Up), size(s.TotalDown+s.TotalUp))
		if f.exit.Location != "" {
			v.exit = country(f.exit.Location)
			if f.exit.ViaTor {
				v.exit += " · Tor"
			}
		}
	case s.connecting():
		v.phase, v.title, v.sub = phaseConnecting, t.connecting, t.connectingSub
	default:
		v.title, v.sub = t.off, t.ready
		if s.LastError != "" {
			v.sub, v.bad = s.LastError, true
		}
	}
	if f.failed != nil && f.err == nil && v.phase != phaseConnecting {
		v.sub, v.bad = t.failure(f.failed), true
	}
	switch {
	case f.testing:
		v.latency = t.measuring
	case f.latency > 0:
		v.latency = fmt.Sprintf("%d ms", f.latency)
	}
	v.busy = f.pending > 0 || f.err != nil || s.connecting() || s.State == ""

	var open []string
	for _, svc := range services {
		r := f.routes[svc.ID]
		v.counts[max(0, slices.Index(summaryRoutes[:], r))]++
		if slices.Contains(f.running, svc.ID) {
			open = append(open, t.serviceName(svc)+" → "+t.short[r])
		}
	}
	if len(open) > 0 {
		v.openNow = fmt.Sprintf(t.openNow, strings.Join(open, " · "))
	}
	return v
}

// note explains the route of one service.
func (t texts) note(s config.Service, r config.Route) string {
	n := t.notes[r]
	if s.ID == "browsers" && r == config.RouteDirect {
		n = t.browsersDirect
	}
	return t.serviceName(s) + ": " + n
}

// spoken is the name a screen reader gives a service's list.
func (t texts) spoken(s config.Service, running bool) string {
	name := t.serviceName(s)
	if blocked(s) {
		name += ", " + t.blockedIn
	}
	if running {
		name += ", " + t.open
	}
	return name
}

// blocked: Turkey is the only country profile for now.
func blocked(s config.Service) bool { return slices.Contains(s.BlockedIn, "TR") }
