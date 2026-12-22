// Command screenshots serves the real control panel with a stand-in tunnel engine
// and fixed example data, so README screenshots need no administrator rights,
// change no network settings and never show the maintainer's addresses.
//
//	go run ./tools/screenshots   then capture http://127.0.0.1:7788/
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"sync"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/engine"
	"ozevpn/internal/netinfo"
	"ozevpn/internal/probe"
	"ozevpn/internal/server"
)

const addr = "127.0.0.1:7788"

type store struct {
	mu  sync.Mutex
	cfg config.Config
}

func (s *store) Get() config.Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg
}

func (s *store) Update(fn func(*config.Config)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.cfg)
	return nil
}

type tunnel struct{}

func (tunnel) Status() engine.EngineState {
	return engine.EngineState{
		Running: true, State: "connected", ActiveProfile: "hybrid_eu", CaptureLayer: "tun",
		IsAdmin: true, KillSwitchActive: true, SingBoxReady: true, SingBoxAlive: true,
		TorReady: true, TorAlive: true, TorBridgeReady: true, WarpNativeWG: true,
		DNSProtected: true, AdBlockActive: true, ProxyPort: 40000, UptimeSec: 754,
		DownBytesPerSec: 2_450_000, UpBytesPerSec: 310_000,
		TotalDownBytes: 486_000_000, TotalUpBytes: 52_000_000,
	}
}

func (tunnel) Start(config.Config) ([]string, error)       { return nil, nil }
func (tunnel) Stop()                                       {}
func (tunnel) EmergencyReset()                             {}
func (tunnel) ReloadRouting(config.Config) (string, error) { return "", nil }
func (tunnel) RotateTorIdentity() (string, error)          { return "", nil }
func (tunnel) TorGeoFiles() (string, string)               { return "", "" }
func (tunnel) ProbeProxies() map[config.Route]*url.URL     { return nil }
func (tunnel) OpSeq() uint64                               { return 0 }
func (tunnel) StopForHandoff() bool                        { return false }

// examples replaces every endpoint that would read this PC or reach the internet.
func examples() map[string]any {
	// 203.0.113.0/24 is reserved for documentation (RFC 5737).
	trace := probe.TraceInfo{IP: "203.0.113.24", Location: "DE", Colo: "FRA", WARP: "on", HTTP: "http/2", TLS: "TLSv1.3"}
	targets := []probe.TargetResult{
		{Name: "Discord", Reachable: true, StatusCode: 200, LatencyMS: 84},
		{Name: "Roblox", Reachable: true, StatusCode: 200, LatencyMS: 112},
		{Name: "Google", Reachable: true, StatusCode: 204, LatencyMS: 46},
		{Name: "Cloudflare", Reachable: true, StatusCode: 200, LatencyMS: 31},
	}
	return map[string]any{
		"/api/netinfo":          netinfo.Info{Interface: "Wi-Fi", Gateway: "192.168.1.1", DNSServers: []string{"1.1.1.1"}, IPv6Active: true, ModemHint: "Ev modemi", Country: "TR", Colo: "IST"},
		"/api/trace":            trace,
		"/api/probe":            probe.Report{Timestamp: time.Now().Format("15:04:05"), ViaProxy: true, Trace: trace, Targets: targets},
		"/api/services/running": map[string]any{"running": []string{"discord"}},
		"/api/install/status":   map[string]any{"resident_enabled": true, "elevated_task_enabled": true},
		"/api/update/status":    map[string]any{"current": server.AppVersion, "auto_check": false, "checked": false},
		"/api/update/check":     map[string]any{"current": server.AppVersion, "update_available": false},
		"/api/tor/countries":    map[string]any{"countries": []string{}},
	}
}

func handler() http.Handler {
	cfg := config.DefaultConfig()
	cfg.SetupCompleted = true
	cfg.KillSwitch = true
	cfg.DisableUpdateCheck = true
	cfg.Language = "tr"
	cfg.ServiceRoutes = map[string]config.Route{"discord": config.RouteDPI, "roblox": config.RouteTunnel}

	panel := server.NewHandler(server.Options{Store: &store{cfg: cfg}, Engine: tunnel{}, ListenAddr: addr})
	fixed := examples()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if body, ok := fixed[r.URL.Path]; ok {
			w.Header().Set("Content-Type", "application/json")
			if err := json.NewEncoder(w).Encode(body); err != nil {
				log.Print(err)
			}
			return
		}
		panel.ServeHTTP(w, r)
	})
}

func main() {
	log.Printf("panel with example data: http://%s/", addr)
	srv := &http.Server{Addr: addr, Handler: handler(), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
