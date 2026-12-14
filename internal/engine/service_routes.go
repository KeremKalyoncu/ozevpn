package engine

import "ozevpn/internal/config"

// fragmentedDirect is the DPI route: the TLS ClientHello leaves split across TCP segments and TLS
// records, so DPI that matches the SNI never sees the name whole.
func fragmentedDirect(match map[string]any) map[string]any {
	r := map[string]any{
		"network":             "tcp",
		"action":              "route",
		"outbound":            "direct",
		"tls_fragment":        true,
		"tls_record_fragment": true,
	}
	for k, v := range match {
		r[k] = v
	}
	return r
}

// servicePlan is the sing-box form of the user's pinned service routes. specific rules match a
// service's own domains or app; generic rules match a whole app whatever it opens (browsers), so
// they go after the direct lists, which must still win inside them.
type servicePlan struct {
	specific, generic, dns []map[string]any
}

// serviceRouteRules turns the user's pinned service routes into sing-box rules and the DNS rules
// that go with them. They run ahead of the mode's own routing, so a pinned service always leaves
// the way the user chose. sing-box ANDs process_name with domain_suffix inside one rule, so each
// service gets separate process and domain rules; process rules need TUN (admin) mode.
func serviceRouteRules(cfg config.Config, opts BuildOptions, exits exitConfig) servicePlan {
	var plan servicePlan
	for _, svc := range config.Services() {
		route := cfg.ServiceRoute(svc.ID)
		if route == config.RouteAuto {
			continue
		}
		var matches []map[string]any
		if opts.IsAdmin && len(svc.Processes) > 0 {
			matches = append(matches, map[string]any{"process_name": svc.Processes})
		}
		if len(svc.Domains) > 0 {
			matches = append(matches, map[string]any{"domain_suffix": svc.Domains})
		}
		if len(matches) == 0 {
			continue
		}
		if route == config.RouteEurope && (exits.euOut == "" || exits.euOut == exits.defaultOut) {
			route = config.RouteTunnel // no separate Europe exit on this profile: keep it tunneled
		}
		target := &plan.specific
		if len(svc.Domains) == 0 {
			target = &plan.generic
		}
		for _, m := range matches {
			*target = append(*target, serviceRules(route, m, exits)...)
		}
		if (route == config.RouteDirect || route == config.RouteDPI) && len(svc.Domains) > 0 {
			// Resolve on the local line too, so CDNs answer with nearby (Turkish) edge nodes.
			plan.dns = append(plan.dns, map[string]any{"domain_suffix": svc.Domains, "server": "dns-direct"})
		}
	}
	return plan
}

func serviceRules(route config.Route, match map[string]any, exits exitConfig) []map[string]any {
	with := func(extra map[string]any) map[string]any {
		r := map[string]any{}
		for k, v := range match {
			r[k] = v
		}
		for k, v := range extra {
			r[k] = v
		}
		return r
	}
	// udpOut is where a service's UDP goes when its TCP takes a TCP-only or fragmenting path:
	// voice and game traffic need the fast tunnel, and DPI tricks only work on TCP anyway.
	udpOut := "direct"
	if exits.defaultSupportsUDP {
		udpOut = exits.defaultOut
	}
	switch route {
	case config.RouteDirect:
		return []map[string]any{with(map[string]any{"outbound": "direct"})}
	case config.RouteDPI:
		return []map[string]any{
			// QUIC would bypass the fragmenting; refusing it makes browsers fall back to TCP.
			with(map[string]any{"network": "udp", "port": 443, "action": "reject"}),
			fragmentedDirect(match),
			with(map[string]any{"network": "udp", "outbound": udpOut}),
		}
	case config.RouteEurope:
		return []map[string]any{
			with(map[string]any{"network": "udp", "port": 443, "action": "reject"}),
			with(map[string]any{"network": "tcp", "outbound": exits.euOut}),
			with(map[string]any{"network": "udp", "outbound": udpOut}),
		}
	default: // RouteTunnel
		r := with(map[string]any{"outbound": exits.defaultOut})
		if !exits.defaultSupportsUDP {
			r["network"] = "tcp"
		}
		return []map[string]any{r}
	}
}

// bankPresetID is the bypass preset that holds banks and e-Devlet.
const bankPresetID = "tr_gov_bank"

// splitBypass separates the bank and e-Devlet domains, which no route may override, from the
// rest of the direct list.
func splitBypass(cfg config.Config) (banks, rest []string) {
	isBank := map[string]bool{}
	for _, p := range cfg.BypassPresets {
		if p.ID != bankPresetID || !p.Enabled {
			continue
		}
		for _, d := range p.Domains {
			if d = config.CleanDomain(d); d != "" && !isBank[d] {
				isBank[d] = true
				banks = append(banks, d)
			}
		}
	}
	for _, d := range cfg.ActiveBypassDomains() {
		if !isBank[d] {
			rest = append(rest, d)
		}
	}
	return banks, rest
}
