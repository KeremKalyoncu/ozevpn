package engine

import (
	"encoding/json"
	"net"
	"net/url"

	"ozevpn/internal/config"
)

// probeRoutes are the routes "why doesn't it open" tests, cheapest first.
var probeRoutes = []config.Route{config.RouteDirect, config.RouteDPI, config.RouteTunnel, config.RouteEurope}

const probeTagPrefix = "probe-"

// newProbeProxies reserves a loopback port and a password per route. Without the password any
// local program could use the direct inbound to step outside the tunnel.
func newProbeProxies() map[config.Route]*url.URL {
	proxies := map[config.Route]*url.URL{}
	var open []net.Listener
	// Held open until all are picked, so no two routes get the same port.
	defer func() {
		for _, ln := range open {
			_ = ln.Close()
		}
	}()
	for _, r := range probeRoutes {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return nil
		}
		open = append(open, ln)
		proxies[r] = &url.URL{Scheme: "http", Host: ln.Addr().String(), User: url.UserPassword("probe", generateTelemetrySecret())}
	}
	return proxies
}

// probeInboundsAndRules builds one inbound per route that exists on these exits, and the rule
// that pins it there whatever the domain, mode or pinned services say.
func probeInboundsAndRules(proxies map[config.Route]*url.URL, exits exitConfig) (inbounds, rules []map[string]any) {
	for _, route := range probeRoutes {
		u := proxies[route]
		if u == nil {
			continue
		}
		tag := probeTagPrefix + string(route)
		match := map[string]any{"inbound": []string{tag}}
		var rule map[string]any
		switch route {
		case config.RouteDirect:
			rule = map[string]any{"inbound": []string{tag}, "outbound": "direct"}
		case config.RouteDPI:
			rule = fragmentedDirect(match)
		case config.RouteTunnel:
			if exits.defaultOut == "tor-eu" {
				continue
			}
			rule = map[string]any{"inbound": []string{tag}, "outbound": exits.defaultOut}
		case config.RouteEurope:
			if exits.euOut != "tor-eu" {
				continue
			}
			rule = map[string]any{"inbound": []string{tag}, "outbound": exits.euOut}
		}
		port, err := net.LookupPort("tcp", u.Port())
		if err != nil {
			continue
		}
		password, _ := u.User.Password()
		inbounds = append(inbounds, map[string]any{
			"type":        "mixed",
			"tag":         tag,
			"listen":      "127.0.0.1",
			"listen_port": port,
			"users":       []map[string]any{{"username": u.User.Username(), "password": password}},
		})
		rules = append(rules, rule)
	}
	return inbounds, rules
}

// probeProxiesIn keeps the proxies whose inbound made it into a built configuration.
func probeProxiesIn(sbConfig []byte, proxies map[config.Route]*url.URL) map[config.Route]*url.URL {
	var sb struct {
		Inbounds []struct{ Tag string }
	}
	if err := json.Unmarshal(sbConfig, &sb); err != nil {
		return nil
	}
	out := map[config.Route]*url.URL{}
	for _, in := range sb.Inbounds {
		for route, u := range proxies {
			if in.Tag == probeTagPrefix+string(route) {
				out[route] = u
			}
		}
	}
	return out
}

// ProbeProxies returns the test proxy of each route; empty while disconnected.
func (m *Manager) ProbeProxies() map[config.Route]*url.URL {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.running {
		return nil
	}
	return m.probeProxies
}
