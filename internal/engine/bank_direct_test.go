package engine

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"ozevpn/internal/config"
)

type testConn struct {
	process, domain, network string
	port                     int
}

func ruleStrings(v any) []string {
	if s, ok := v.(string); ok {
		return []string{s}
	}
	raw, _ := v.([]any)
	out := make([]string, 0, len(raw))
	for _, x := range raw {
		s, _ := x.(string)
		out = append(out, s)
	}
	return out
}

func matchesSuffix(domain string, suffixes []string) bool {
	return slices.ContainsFunc(suffixes, func(s string) bool {
		return domain == s || strings.HasSuffix(domain, "."+s)
	})
}

// firstMatch walks the rules as sing-box does for a connection to a public address and returns the
// first one that routes or rejects it, or -1 when it falls through to route.final. It fails on a
// field it does not know, so a new kind of condition cannot be skipped over unnoticed.
func firstMatch(t *testing.T, rules []map[string]any, c testConn) int {
	t.Helper()
	for i, r := range rules {
		match := true
		for k, v := range r {
			switch k {
			case "outbound", "action", "tls_fragment", "tls_record_fragment":
			case "process_name":
				match = match && slices.Contains(ruleStrings(v), c.process)
			case "domain_suffix":
				match = match && matchesSuffix(c.domain, ruleStrings(v))
			case "network":
				match = match && v == c.network
			case "port":
				match = match && v == float64(c.port)
			case "protocol":
				match = match && v == "dns" && c.port == 53
			case "process_path", "ip_is_private", "inbound":
				match = false // a browser on the TUN reaching a public address
			default:
				t.Fatalf("rule %d has a field the evaluator does not know: %q in %v", i, k, r)
			}
		}
		if match && r["action"] != "sniff" {
			return i
		}
	}
	return -1
}

var bankTestModes = []config.Mode{
	config.ModeGlobalUnrestricted, config.ModeSmartSplit, config.ModeProxyPAC, config.ModeDPIBypass,
}

// Banks and e-Devlet reject or flag foreign exits, so they leave on the local line in every mode,
// whatever else is selected.
func TestBanksGoDirectInEveryMode(t *testing.T) {
	pinSets := []map[string]config.Route{
		nil,
		{"browsers": config.RouteTunnel, "discord": config.RouteTunnel},
		{"browsers": config.RouteEurope},
	}
	domains := []string{"ziraatbank.com.tr", "www.ziraatbank.com.tr", "turkiye.gov.tr"}

	for _, mode := range bankTestModes {
		for _, profile := range []string{"hybrid_eu", "tor_eu", "warp_fast", "custom"} {
			for _, admin := range []bool{true, false} {
				for _, country := range []string{"", "de"} {
					for _, pins := range pinSets {
						name := fmt.Sprintf("%s/%s/admin=%v/country=%s/pins=%v", mode, profile, admin, country, pins)
						t.Run(name, func(t *testing.T) {
							cfg := config.DefaultConfig()
							cfg.Mode = mode
							cfg.EngineProfile = profile
							cfg.TorExitCountry = country
							cfg.ServiceRoutes = pins

							opts := adminWarpOpts()
							opts.IsAdmin = admin
							switch profile {
							case "tor_eu":
								opts.WarpAvailable, opts.WarpWG = false, nil
							case "custom":
								cfg.CustomServer = "vless://11111111-2222-3333-4444-555555555555@eu.example.com:443?security=tls"
								opts = BuildOptions{IsAdmin: admin}
							}
							assertBanksDirect(t, buildDoc(t, cfg, opts), pins, domains)
						})
					}
				}
			}
		}
	}
}

func assertBanksDirect(t *testing.T, d sbDoc, pins map[string]config.Route, domains []string) {
	t.Helper()
	bankRule := findDomainRule(d.Route.Rules, "gov.tr", map[string]any{"outbound": "direct"})

	for _, domain := range domains {
		for _, c := range []testConn{
			{"chrome.exe", domain, "tcp", 443},
			{"chrome.exe", domain, "udp", 443},
		} {
			i := firstMatch(t, d.Route.Rules, c)
			if i < 0 {
				t.Errorf("%s %s: no rule matched, leaves by route.final %q", c.network, domain, d.Route.Final)
				continue
			}
			r := d.Route.Rules[i]
			if r["outbound"] != "direct" || r["tls_fragment"] != nil || r["action"] == "reject" {
				t.Errorf("%s %s: first match is not plain direct: %v", c.network, domain, r)
			}
		}

		server := d.DNS.Final
		for _, r := range d.DNS.Rules {
			if matchesSuffix(domain, ruleDomains(r)) {
				server, _ = r["server"].(string)
				break
			}
		}
		if server != "dns-direct" {
			t.Errorf("DNS for %s = %q, want dns-direct", domain, server)
		}
	}

	for _, svc := range config.Services() {
		if _, pinned := pins[svc.ID]; !pinned {
			continue
		}
		for i, r := range d.Route.Rules {
			own := (len(svc.Processes) > 0 && slices.Equal(ruleStrings(r["process_name"]), svc.Processes)) ||
				(len(svc.Domains) > 0 && slices.Equal(ruleDomains(r), svc.Domains))
			if own && (bankRule < 0 || bankRule > i) {
				t.Errorf("bank rule (%d) must come before the pinned %s rule (%d)", bankRule, svc.ID, i)
				break
			}
		}
	}
}

// Only banks are promoted to every mode: the video, download and user lists stay a Hibrit TR and
// DPI choice, so Full and PAC keep those sites off the local line.
func TestOtherDirectListsStayOutOfFullAndPAC(t *testing.T) {
	for _, mode := range bankTestModes {
		cfg := config.DefaultConfig()
		cfg.Mode = mode
		cfg.CustomBypass = []string{"example.com.tr"}
		rules := buildDoc(t, cfg, adminWarpOpts()).Route.Rules

		want := mode == config.ModeSmartSplit || mode == config.ModeDPIBypass
		for _, d := range []string{"youtube.com", "steamcontent.com", "example.com.tr"} {
			if got := findDomainRule(rules, d, map[string]any{"outbound": "direct"}) >= 0; got != want {
				t.Errorf("%s: direct rule for %s = %v, want %v", mode, d, got, want)
			}
		}
	}
}
