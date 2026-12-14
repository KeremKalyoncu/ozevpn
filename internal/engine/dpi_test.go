package engine

import (
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"testing"

	"ozevpn/internal/config"
	"ozevpn/internal/warp"
)

type sbDoc struct {
	DNS struct {
		Servers []map[string]any `json:"servers"`
		Rules   []map[string]any `json:"rules"`
		Final   string           `json:"final"`
	} `json:"dns"`
	Route struct {
		Rules []map[string]any `json:"rules"`
		Final string           `json:"final"`
	} `json:"route"`
}

func buildDoc(t *testing.T, cfg config.Config, opts BuildOptions) sbDoc {
	t.Helper()
	b, err := BuildSingBoxConfig(cfg, opts)
	if err != nil {
		t.Fatal(err)
	}
	var d sbDoc
	if err := json.Unmarshal(b, &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func testWarpProfile() *warp.NativeWGProfile {
	return &warp.NativeWGProfile{
		PrivateKey: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		AddressV4:  "172.16.0.2/32",
		PeerPubKey: "bmXOC+F1FxEMF9dyiK2H5/1SUtzH0JuVo51h2wPfgyo=",
		Endpoint:   "162.159.192.1",
		Port:       2408,
	}
}

func adminWarpOpts() BuildOptions {
	return BuildOptions{WarpAvailable: true, WarpWG: testWarpProfile(), TorAvailable: true, IsAdmin: true, MixedPort: 10808, TorPort: 9055}
}

func ruleDomains(r map[string]any) []string {
	raw, _ := r["domain_suffix"].([]any)
	out := make([]string, 0, len(raw))
	for _, v := range raw {
		s, _ := v.(string)
		out = append(out, s)
	}
	return out
}

// findDomainRule returns the index of the first rule containing domain whose fields include want.
func findDomainRule(rules []map[string]any, domain string, want map[string]any) int {
	for i, r := range rules {
		if !slices.Contains(ruleDomains(r), domain) {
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

func TestDPIModeSendsTargetsFragmentedDirect(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Mode = config.ModeDPIBypass
	cfg.TorExitCountry = "de"
	d := buildDoc(t, cfg, adminWarpOpts())

	if d.Route.Final != "direct" {
		t.Errorf("route.final = %q, want direct (traffic stays on the local line)", d.Route.Final)
	}
	if d.DNS.Final != "dns-direct" {
		t.Errorf("dns.final = %q, want dns-direct", d.DNS.Final)
	}
	frag := findDomainRule(d.Route.Rules, "discord.com", map[string]any{"outbound": "direct", "network": "tcp", "tls_fragment": true, "tls_record_fragment": true})
	if frag < 0 {
		t.Fatalf("no fragmented direct rule for discord.com: %v", d.Route.Rules)
	}
	quic := findDomainRule(d.Route.Rules, "discord.com", map[string]any{"network": "udp", "port": float64(443), "action": "reject"})
	if quic < 0 || quic > frag {
		t.Errorf("QUIC to DPI targets must be refused before the fragment rule (quic=%d frag=%d)", quic, frag)
	}
	if bank := findDomainRule(d.Route.Rules, "gov.tr", map[string]any{"outbound": "direct"}); bank < 0 || bank > frag {
		t.Errorf("e-Devlet/bank bypass must come first, untouched (bank=%d frag=%d)", bank, frag)
	}
	for _, r := range d.Route.Rules {
		if r["network"] == "tcp" && r["outbound"] == "tor-eu" && len(ruleDomains(r)) == 0 {
			t.Errorf("exit country must not pull all TCP into Tor in DPI mode: %v", r)
		}
		if r["network"] == "udp" && r["action"] == "reject" && len(ruleDomains(r)) == 0 {
			t.Errorf("DPI mode must not reject all UDP: %v", r)
		}
	}
	// Banks are never fragmented.
	if findDomainRule(d.Route.Rules, "gov.tr", map[string]any{"tls_fragment": true}) >= 0 {
		t.Error("gov.tr must not be fragmented")
	}
}

func TestDPIModeProbeFailuresUseTunnel(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Mode = config.ModeDPIBypass
	opts := adminWarpOpts()
	opts.DPITunnelDomains = []string{"discord.com", "discord.gg"}
	d := buildDoc(t, cfg, opts)

	tun := findDomainRule(d.Route.Rules, "discord.com", map[string]any{"outbound": "warp-fast"})
	if tun < 0 {
		t.Fatalf("failed DPI target not routed to the tunnel: %v", d.Route.Rules)
	}
	if findDomainRule(d.Route.Rules, "discord.com", map[string]any{"tls_fragment": true}) >= 0 {
		t.Error("failed target is still fragmented direct")
	}
	if findDomainRule(d.Route.Rules, "roblox.com", map[string]any{"tls_fragment": true}) < 0 {
		t.Error("targets that passed the probe must stay fragmented direct")
	}
}

func TestDNSFamiliesSelectsCloudflareFilter(t *testing.T) {
	for fam, want := range map[string]string{"off": "1.1.1.1", "": "1.1.1.1", "malware": "1.1.1.2", "full": "1.1.1.3"} {
		cfg := config.DefaultConfig()
		cfg.DNSFamilies = fam
		d := buildDoc(t, cfg, adminWarpOpts())
		if len(d.DNS.Servers) == 0 {
			t.Fatal("no DNS servers")
		}
		for _, s := range d.DNS.Servers {
			if s["server"] != want {
				t.Errorf("dns_families=%q: server %v = %v, want %s", fam, s["tag"], s["server"], want)
			}
		}
	}
}

func TestAdBlockAnswersNXDOMAIN(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.AdBlockSpeed = true
	d := buildDoc(t, cfg, adminWarpOpts())
	if findDomainRule(d.DNS.Rules, adTrackerDomains[0], map[string]any{"action": "predefined", "rcode": "NXDOMAIN"}) < 0 {
		t.Fatalf("ad domains are not answered NXDOMAIN at the DNS layer: %v", d.DNS.Rules)
	}
	cfg.AdBlockSpeed = false
	d = buildDoc(t, cfg, adminWarpOpts())
	if findDomainRule(d.DNS.Rules, adTrackerDomains[0], map[string]any{}) >= 0 {
		t.Fatal("ad DNS rule present with the shield off")
	}
}

func TestDPIProbeGroups(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.TunnelPresets[1].Enabled = false // roblox
	cfg.CustomTunnel = []string{"Example.org", "discord.com"}
	groups := dpiProbeGroups(cfg)
	var names []string
	for _, g := range groups {
		names = append(names, g.name)
		if slices.Contains(g.domains, "roblox.com") {
			t.Error("disabled preset probed")
		}
	}
	if len(groups) != 3 || groups[2].name != "Example.org" || groups[2].domains[0] != "example.org" {
		t.Fatalf("groups = %v %v", names, groups)
	}
}

func TestDPIProbeDecision(t *testing.T) {
	groups := []dpiGroup{{"A", []string{"a.test"}}, {"B", []string{"b.test"}}, {"C", []string{"c.test"}}}
	var mu sync.Mutex
	calls := map[string]int{}
	probe := func(fail map[string]int) func(string) error {
		return func(h string) error {
			mu.Lock()
			defer mu.Unlock()
			calls[h]++
			if calls[h] <= fail[h] {
				return errors.New("reset")
			}
			return nil
		}
	}

	// a.test never opens, b.test opens on the retry, c.test at once.
	failed, up := dpiProbe(groups, probe(map[string]int{"a.test": 99, "b.test": 1}))
	if !up || len(failed) != 1 || failed[0].name != "A" {
		t.Fatalf("failed=%v up=%v, want only A", failed, up)
	}

	// Line down: nothing is blamed on DPI.
	calls = map[string]int{}
	failed, up = dpiProbe(groups, probe(map[string]int{"a.test": 99, "b.test": 99, "c.test": 99, dpiControlHost: 99}))
	if up || failed != nil {
		t.Fatalf("line down: failed=%v up=%v, want nil,false", failed, up)
	}
}
