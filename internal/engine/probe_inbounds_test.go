package engine

import (
	"encoding/json"
	"testing"

	"ozevpn/internal/config"
)

// In TUN mode ozevpn.exe's own connections follow the routing rules, so a "direct" test dialed
// from the process leaves through the tunnel. Each route needs a test inbound pinned to it.
func TestProbeInboundsPinEachRoute(t *testing.T) {
	b, err := BuildSingBoxConfig(config.DefaultConfig(), BuildOptions{
		WarpAvailable: true, TorAvailable: true, IsAdmin: true, ProbeProxies: newProbeProxies(),
	})
	if err != nil {
		t.Fatal(err)
	}
	var sb struct {
		Inbounds []struct {
			Tag, Listen string
			Users       []struct{ Username, Password string }
		}
		Route struct {
			Rules []struct {
				Inbound     []string
				Outbound    string
				Action      string
				TLSFragment bool     `json:"tls_fragment"`
				Domains     []string `json:"domain_suffix"`
			}
		}
	}
	if err := json.Unmarshal(b, &sb); err != nil {
		t.Fatal(err)
	}
	for _, in := range sb.Inbounds {
		if in.Tag == "mixed-in" || in.Tag == "tun-in" {
			continue
		}
		if in.Listen != "127.0.0.1" || len(in.Users) != 1 || in.Users[0].Password == "" {
			t.Errorf("%s must be loopback only and password protected", in.Tag)
		}
	}
	want := map[string]string{"probe-direct": "direct", "probe-dpi": "direct", "probe-tunnel": "warp-fast", "probe-europe": "tor-eu"}
	got := map[string]string{}
	for _, r := range sb.Route.Rules {
		if len(r.Inbound) == 1 {
			got[r.Inbound[0]] = r.Outbound
			if r.TLSFragment != (r.Inbound[0] == "probe-dpi") {
				t.Errorf("%s: tls_fragment = %v", r.Inbound[0], r.TLSFragment)
			}
			continue
		}
		// Every test rule must come before the first domain rule, or a pinned list would win.
		if len(r.Domains) > 0 && len(got) != len(want) {
			t.Fatalf("domain rule %v precedes the probe rules", r.Domains)
		}
	}
	for tag, out := range want {
		if got[tag] != out {
			t.Errorf("%s -> %q, want %q", tag, got[tag], out)
		}
	}
}

func TestProbeInboundsSkipMissingExits(t *testing.T) {
	proxies := newProbeProxies()
	cfg := config.DefaultConfig()
	cfg.EngineProfile = "tor_eu"
	b, err := BuildSingBoxConfig(cfg, BuildOptions{TorAvailable: true, ProbeProxies: proxies})
	if err != nil {
		t.Fatal(err)
	}
	got := probeProxiesIn(b, proxies)
	if _, ok := got[config.RouteTunnel]; ok {
		t.Error("tor_eu has no fast tunnel to test")
	}
	if got[config.RouteEurope] == nil || got[config.RouteDirect] == nil || got[config.RouteDPI] == nil {
		t.Errorf("got %v", got)
	}
}
