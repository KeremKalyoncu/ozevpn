package engine

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"ozevpn/internal/config"
	"ozevpn/internal/warp"
)

func countryRules(t *testing.T, cfg config.Config, admin bool) ([]map[string]any, []byte) {
	t.Helper()
	b, err := BuildSingBoxConfig(cfg, BuildOptions{
		WarpAvailable: true,
		WarpWG: &warp.NativeWGProfile{
			PrivateKey: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=", AddressV4: "172.16.0.2/32",
			PeerPubKey: "bmXOC+F1FxEMF9dyiK2H5/1SUtzH0JuVo51h2wPfgyo=", Endpoint: "162.159.192.1", Port: 2408,
		},
		TorAvailable: true, IsAdmin: admin, MixedPort: 10808, TorPort: 9055,
	})
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Route struct {
			Rules []map[string]any `json:"rules"`
		} `json:"route"`
	}
	if err := json.Unmarshal(b, &parsed); err != nil {
		t.Fatal(err)
	}
	return parsed.Route.Rules, b
}

func findRule(rules []map[string]any, pred func(map[string]any) bool) int {
	for i, r := range rules {
		if pred(r) {
			return i
		}
	}
	return -1
}

func TestExitCountryRoutesWebTCPThroughTor(t *testing.T) {
	for _, mode := range []config.Mode{config.ModeSmartSplit, config.ModeGlobalUnrestricted, config.ModeProxyPAC} {
		for _, admin := range []bool{true, false} {
			cfg := config.DefaultConfig()
			cfg.Mode = mode
			cfg.TorExitCountry = "de"
			rules, raw := countryRules(t, cfg, admin)

			tcpTor := findRule(rules, func(r map[string]any) bool {
				return r["network"] == "tcp" && r["outbound"] == "tor-eu" && r["domain_suffix"] == nil && r["process_name"] == nil
			})
			keep := findRule(rules, func(r map[string]any) bool {
				ds, _ := r["domain_suffix"].([]any)
				return r["outbound"] == "warp-fast" && len(ds) > 0 && ds[0] == "discord.com"
			})
			quic := findRule(rules, func(r map[string]any) bool {
				return r["network"] == "udp" && r["action"] == "reject" && r["port"] != nil
			})
			if tcpTor < 0 || keep < 0 || quic < 0 || !(keep < tcpTor && quic < tcpTor) {
				t.Fatalf("mode=%s admin=%v: tcpTor=%d keep=%d quic=%d", mode, admin, tcpTor, keep, quic)
			}
			if admin {
				games := findRule(rules, func(r map[string]any) bool { return r["process_name"] != nil && r["outbound"] == "warp-fast" })
				if games < 0 || games > tcpTor {
					t.Fatalf("mode=%s: game processes must stay on WARP before the Tor catch-all", mode)
				}
			}
			sbBin := filepath.Join("..", "..", "bin", "sing-box.exe")
			if _, err := os.Stat(sbBin); err == nil {
				p := filepath.Join(t.TempDir(), "country.json")
				if err := os.WriteFile(p, raw, 0o600); err != nil {
					t.Fatal(err)
				}
				if out, err := exec.Command(sbBin, "check", "-c", p).CombinedOutput(); err != nil {
					t.Fatalf("sing-box check failed (mode=%s admin=%v): %v\n%s", mode, admin, err, out)
				}
			}
		}
	}
}

func TestNoExitCountryKeepsDefaultRouting(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Mode = config.ModeSmartSplit
	rules, _ := countryRules(t, cfg, true)
	if i := findRule(rules, func(r map[string]any) bool {
		return r["network"] == "tcp" && r["outbound"] == "tor-eu" && r["domain_suffix"] == nil && r["process_name"] == nil
	}); i >= 0 {
		t.Fatal("automatic mode must not send all web traffic to Tor")
	}
}

func TestExitCountryValidationBlocksTorrcInjection(t *testing.T) {
	for _, bad := range []string{"DE", "deu", "d", "de}\nSocksPort 0.0.0.0:9050", "{us}", "de,us"} {
		c := config.DefaultConfig()
		c.TorExitCountry = bad
		if config.ValidateConfig(c) == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	c := config.DefaultConfig()
	c.TorExitCountry = "nl"
	if err := config.ValidateConfig(c); err != nil {
		t.Fatal(err)
	}
}
