package engine

import (
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"sync"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/winapi"
)

const (
	dpiProbeDelay   = 1500 * time.Millisecond // let sing-box open its inbounds first
	dpiProbeTimeout = 6 * time.Second
	// dpiControlHost is never blocked in Turkey and is not a DPI target, so it leaves plain
	// direct: if it fails too, the line is down and the probe results mean nothing.
	dpiControlHost = "www.cloudflare.com"
)

// dpiGroup is one unit of the probe: a tunnel preset, or a single custom tunnel domain. A whole
// group moves to the tunnel together, since its domains share the same servers and the same block.
type dpiGroup struct {
	name    string
	domains []string
}

func dpiProbeGroups(cfg config.Config) []dpiGroup {
	var groups []dpiGroup
	seen := map[string]bool{}
	add := func(name string, raw []string) {
		var ds []string
		for _, d := range raw {
			if d = config.CleanDomain(d); d != "" && !seen[d] {
				seen[d] = true
				ds = append(ds, d)
			}
		}
		if len(ds) > 0 {
			groups = append(groups, dpiGroup{name: name, domains: ds})
		}
	}
	for _, p := range cfg.TunnelPresets {
		// A preset pinned to a route of its own (Discord, Roblox) is not the probe's to move.
		if p.Enabled && cfg.ServiceRoute(p.ID) == config.RouteAuto {
			add(p.Name, p.Domains)
		}
	}
	for _, d := range cfg.CustomTunnel {
		add(d, []string{d})
	}
	return groups
}

// dpiTargets lists the domains the probe covers; a change in it calls for a new probe.
func dpiTargets(cfg config.Config) []string {
	var out []string
	for _, g := range dpiProbeGroups(cfg) {
		out = append(out, g.domains...)
	}
	return out
}

// dpiProbe tries each group's first domain, twice before giving up, and returns the groups that
// stayed unreachable. lineUp is false when the control host failed as well; the caller then keeps
// everything as it is instead of blaming DPI for a dead line.
func dpiProbe(groups []dpiGroup, probe func(host string) error) (failed []dpiGroup, lineUp bool) {
	ok := func(host string) bool {
		for range 2 {
			if probe(host) == nil {
				return true
			}
		}
		return false
	}
	results := make([]bool, len(groups))
	var wg sync.WaitGroup
	for i, g := range groups {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = ok(g.domains[0])
		}()
	}
	lineUp = ok(dpiControlHost)
	wg.Wait()
	if !lineUp {
		return nil, false
	}
	for i, g := range groups {
		if !results[i] {
			failed = append(failed, g)
		}
	}
	return failed, true
}

// probeViaMixed fetches https://host/ through sing-box's local mixed inbound, so the request takes
// exactly the route a browser would (fragmented direct for DPI targets). Any HTTP answer counts:
// the TLS handshake with a valid certificate is what DPI or a poisoned DNS would have stopped.
func probeViaMixed(mixedPort int, host string) error {
	tr := &http.Transport{
		Proxy:               http.ProxyURL(&url.URL{Scheme: "socks5", Host: net.JoinHostPort("127.0.0.1", strconv.Itoa(mixedPort))}),
		TLSHandshakeTimeout: dpiProbeTimeout,
		DisableKeepAlives:   true,
	}
	defer tr.CloseIdleConnections()
	client := &http.Client{
		Transport:     tr,
		Timeout:       dpiProbeTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Head("https://" + host + "/")
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

func goodbyeDPIRunning() bool {
	return len(winapi.ProcessesNamed("goodbyedpi.exe")) > 0
}

// dpiProbeLoop runs once per connect (or per change of the DPI targets) without holding m.mu, then
// moves the groups the fragmented direct route could not open to the tunnel.
func (m *Manager) dpiProbeLoop(stopCh chan struct{}, cfg config.Config, mixedPort int) {
	select {
	case <-stopCh:
		return
	case <-time.After(dpiProbeDelay):
	}
	groups := dpiProbeGroups(cfg)
	failed, lineUp := dpiProbe(groups, func(host string) error { return probeViaMixed(mixedPort, host) })

	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.running || m.stopWatch != stopCh || m.routeCfg.Mode != config.ModeDPIBypass ||
		!slices.Equal(dpiTargets(m.routeCfg), dpiTargets(cfg)) {
		return // disconnected, mode changed or targets edited meanwhile: a newer probe owns it
	}
	if !lineUp {
		m.dpiState = "offline"
		slog.Warn("dpi_probe_line_down")
		return
	}
	var domains, names []string
	for _, g := range failed {
		domains = append(domains, g.domains...)
		names = append(names, g.name)
	}
	m.dpiTunneled = names
	if len(failed) == 0 {
		m.dpiState = "direct"
		slog.Info("dpi_probe_ok", "groups", len(groups))
		return
	}
	m.dpiState = "partial"
	if slices.Equal(m.dpiTunnel, domains) {
		return
	}
	m.dpiTunnel = domains
	if _, err := m.reloadRoutingLocked(m.routeCfg); err != nil {
		slog.Warn("dpi_probe_reload_failed", "err", err)
		return
	}
	slog.Info("dpi_probe_tunneled", "groups", names)
}
