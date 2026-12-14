package engine

import (
	"slices"
	"testing"

	"ozevpn/internal/config"
)

func ruleProcesses(r map[string]any) []string {
	raw, _ := r["process_name"].([]any)
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		s, _ := v.(string)
		out = append(out, s)
	}
	return out
}

// findProcessRule returns the index of the first rule matching process whose fields include want.
func findProcessRule(rules []map[string]any, process string, want map[string]any) int {
	for i, r := range rules {
		if !slices.Contains(ruleProcesses(r), process) {
			continue
		}
		match := true
		for k, v := range want {
			if r[k] != v {
				match = false
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// The example from the feature request: Discord like GoodbyeDPI, Roblox in the fast tunnel
// (Amsterdam), the web through Europe, all at once.
func TestServiceRoutesPinEachServiceToItsRoute(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.ServiceRoutes = map[string]config.Route{
		"discord":  config.RouteDPI,
		"roblox":   config.RouteTunnel,
		"browsers": config.RouteEurope,
	}
	d := buildDoc(t, cfg, adminWarpOpts())
	rules := d.Route.Rules

	discordWeb := findDomainRule(rules, "discord.com", map[string]any{"outbound": "direct", "tls_fragment": true, "network": "tcp"})
	if discordWeb < 0 {
		t.Fatalf("discord.com is not fragmented direct: %v", rules)
	}
	if i := findDomainRule(rules, "discord.com", map[string]any{"network": "udp", "port": float64(443), "action": "reject"}); i < 0 || i > discordWeb {
		t.Errorf("QUIC to Discord must be refused before its fragment rule (quic=%d frag=%d)", i, discordWeb)
	}
	if findProcessRule(rules, "Discord.exe", map[string]any{"network": "tcp", "outbound": "direct", "tls_fragment": true}) < 0 {
		t.Error("Discord.exe TCP is not fragmented direct")
	}
	if findProcessRule(rules, "Discord.exe", map[string]any{"network": "udp", "outbound": "warp-fast"}) < 0 {
		t.Error("Discord.exe UDP (voice) must use the fast tunnel: DPI tricks only work on TCP")
	}

	if findDomainRule(rules, "roblox.com", map[string]any{"outbound": "warp-fast"}) < 0 {
		t.Error("roblox.com is not in the fast tunnel")
	}
	if findProcessRule(rules, "RobloxPlayerBeta.exe", map[string]any{"outbound": "warp-fast"}) < 0 {
		t.Error("RobloxPlayerBeta.exe is not in the fast tunnel")
	}

	chromeTCP := findProcessRule(rules, "chrome.exe", map[string]any{"network": "tcp", "outbound": "tor-eu"})
	if chromeTCP < 0 {
		t.Fatal("browser TCP does not leave through Europe (tor-eu)")
	}
	if findProcessRule(rules, "chrome.exe", map[string]any{"network": "udp", "port": float64(443), "action": "reject"}) < 0 {
		t.Error("browser QUIC must be refused so pages fall back to TCP through Europe")
	}
	if findProcessRule(rules, "chrome.exe", map[string]any{"network": "udp", "outbound": "tor-eu"}) >= 0 {
		t.Error("Tor is TCP-only: browser UDP must never be sent to tor-eu")
	}
	if discordWeb > chromeTCP {
		t.Errorf("Discord opened in a browser must follow the Discord choice (discord=%d browser=%d)", discordWeb, chromeTCP)
	}

	if findDomainRule(d.DNS.Rules, "discord.com", map[string]any{"server": "dns-direct"}) < 0 {
		t.Error("a direct/DPI service must resolve on the local line too")
	}
	if findDomainRule(d.DNS.Rules, "roblox.com", map[string]any{"server": "dns-direct"}) >= 0 {
		t.Error("a tunneled service must not resolve on the local line")
	}
}

func TestServiceRoutesComeAfterBankBypass(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Mode = config.ModeSmartSplit
	cfg.ServiceRoutes = map[string]config.Route{"browsers": config.RouteEurope}
	rules := buildDoc(t, cfg, adminWarpOpts()).Route.Rules

	bank := findDomainRule(rules, "gov.tr", map[string]any{"outbound": "direct"})
	chrome := findProcessRule(rules, "chrome.exe", map[string]any{"network": "tcp", "outbound": "tor-eu"})
	if bank < 0 || chrome < 0 || bank > chrome {
		t.Errorf("banks and e-Devlet must stay direct even in a browser pinned to Europe (bank=%d browser=%d)", bank, chrome)
	}
}

func TestServiceRouteEuropeFallsBackToTunnelWithoutTor(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.EngineProfile = "warp_fast"
	cfg.ServiceRoutes = map[string]config.Route{"browsers": config.RouteEurope}
	opts := adminWarpOpts()
	opts.TorAvailable = false
	rules := buildDoc(t, cfg, opts).Route.Rules

	if findProcessRule(rules, "chrome.exe", map[string]any{"outbound": "warp-fast"}) < 0 {
		t.Errorf("without a Europe exit the browser must stay in the tunnel: %v", rules)
	}
	for _, r := range rules {
		if r["outbound"] == "tor-eu" {
			t.Fatalf("no rule may point at tor-eu when Tor is unavailable: %v", r)
		}
	}
}

func TestServiceRoutesWithoutAdminMatchDomainsOnly(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.ServiceRoutes = map[string]config.Route{"discord": config.RouteDirect, "browsers": config.RouteTunnel}
	opts := adminWarpOpts()
	opts.IsAdmin = false
	rules := buildDoc(t, cfg, opts).Route.Rules

	if findDomainRule(rules, "discord.com", map[string]any{"outbound": "direct"}) < 0 {
		t.Error("domain rules must work without TUN")
	}
	if findProcessRule(rules, "Discord.exe", nil) >= 0 || findProcessRule(rules, "chrome.exe", nil) >= 0 {
		t.Error("process rules need TUN (admin) mode")
	}
}

func TestServiceRoutesAutoAddsNoRules(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.ServiceRoutes = map[string]config.Route{"browsers": config.RouteAuto}
	rules := buildDoc(t, cfg, adminWarpOpts()).Route.Rules
	if findProcessRule(rules, "chrome.exe", nil) >= 0 {
		t.Error("an automatic service must leave routing to the mode")
	}
}

func TestDPIProbeSkipsPinnedServices(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Mode = config.ModeDPIBypass
	cfg.ServiceRoutes = map[string]config.Route{"discord": config.RouteTunnel}
	for _, g := range dpiProbeGroups(cfg) {
		if g.name == "Discord" {
			t.Fatal("a pinned service must not be probed or moved by the DPI probe")
		}
	}
	if slices.Contains(dpiTargets(cfg), "discord.com") {
		t.Error("dpiTargets still lists a pinned service")
	}
	if !slices.Contains(dpiTargets(cfg), "roblox.com") {
		t.Error("unpinned presets must stay probe targets")
	}
}

func TestEuropeRouteWakesTorLazily(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.EngineProfile = "warp_fast"
	if wantsTor(cfg) {
		t.Fatal("warp_fast must not want Tor until a service is pinned to Europe")
	}
	cfg.ServiceRoutes = map[string]config.Route{"browsers": config.RouteEurope}
	if !wantsTor(cfg) || !wantsLazyTor(cfg) {
		t.Errorf("Europe route on warp_fast: wantsTor=%v wantsLazyTor=%v, want both true", wantsTor(cfg), wantsLazyTor(cfg))
	}
}

// A pinned service beats the default direct lists: before this, YouTube pinned to the tunnel
// in Hibrit TR still went direct, because the video CDN list ran first.
func TestPinnedServiceBeatsDirectLists(t *testing.T) {
	for _, mode := range []config.Mode{config.ModeSmartSplit, config.ModeDPIBypass} {
		cfg := config.DefaultConfig()
		cfg.Mode = mode
		cfg.ServiceRoutes = map[string]config.Route{"youtube": config.RouteTunnel}
		rules := buildDoc(t, cfg, adminWarpOpts()).Route.Rules

		pinned := findDomainRule(rules, "youtube.com", map[string]any{"outbound": "warp-fast"})
		bypass := findDomainRule(rules, "youtube.com", map[string]any{"outbound": "direct"})
		if pinned < 0 || (bypass >= 0 && bypass < pinned) {
			t.Errorf("%s: youtube pinned to the tunnel must come before the video direct list (pin=%d direct=%d)", mode, pinned, bypass)
		}
		bank := findDomainRule(rules, "gov.tr", map[string]any{"outbound": "direct"})
		if bank < 0 || bank > pinned {
			t.Errorf("%s: banks must still come first (bank=%d pin=%d)", mode, bank, pinned)
		}
	}
}

// Browsers match every site they open, so the direct lists must still win inside them.
func TestBrowserPinKeepsDirectLists(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Mode = config.ModeSmartSplit
	cfg.CustomBypass = []string{"example.com.tr"}
	cfg.ServiceRoutes = map[string]config.Route{"browsers": config.RouteEurope}
	rules := buildDoc(t, cfg, adminWarpOpts()).Route.Rules

	chrome := findProcessRule(rules, "chrome.exe", map[string]any{"network": "tcp", "outbound": "tor-eu"})
	for _, d := range []string{"youtube.com", "example.com.tr"} {
		if i := findDomainRule(rules, d, map[string]any{"outbound": "direct"}); i < 0 || i > chrome {
			t.Errorf("%s must stay direct in a browser pinned to Europe (direct=%d browser=%d)", d, i, chrome)
		}
	}
}

func TestSplitBypass(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.CustomBypass = []string{"Example.com.tr", "gov.tr"}
	banks, rest := splitBypass(cfg)
	if !slices.Contains(banks, "gov.tr") || slices.Contains(rest, "gov.tr") {
		t.Errorf("gov.tr must be a bank domain only: banks=%v rest=%v", banks, rest)
	}
	if !slices.Contains(rest, "youtube.com") || !slices.Contains(rest, "example.com.tr") {
		t.Errorf("rest is missing the video list or the user's own entry: %v", rest)
	}

	for i := range cfg.BypassPresets {
		cfg.BypassPresets[i].Enabled = cfg.BypassPresets[i].ID != bankPresetID
	}
	banks, rest = splitBypass(cfg)
	if len(banks) != 0 {
		t.Errorf("a disabled bank preset must add nothing: %v", banks)
	}
	if !slices.Contains(rest, "gov.tr") {
		t.Errorf("gov.tr added by hand must still go direct: %v", rest)
	}
}
