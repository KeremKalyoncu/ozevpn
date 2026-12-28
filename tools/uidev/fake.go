package main

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/installer"
	"ozevpn/internal/netinfo"
	"ozevpn/internal/probe"
)

// The real handlers for these paths reach the machine or the internet (scheduled tasks, updates,
// speed tests, process list, exit). The fake core answers them itself, so developing and testing
// the interface changes nothing outside its own data folder.
type fakes struct {
	store *config.Store
	eng   *fakeEngine

	mu    sync.Mutex
	knobs knobs
	calls map[string]int
	// resident is what the fake installer remembers.
	resident bool
}

// knobs are set by the end-to-end test through /fake to reach error, empty and slow states.
type knobs struct {
	Fail      []string `json:"fail"`       // paths that answer 500
	DelayMS   int      `json:"delay_ms"`   // added to every faked answer
	Running   []string `json:"running"`    // apps reported as open
	LastError string   `json:"last_error"` // makes the engine report a failed connection
	Update    bool     `json:"update"`     // a newer version exists
	Blocked   bool     `json:"blocked"`    // no rescue path reaches the site
	Worst     bool     `json:"worst"`      // the longest and largest values a real machine reports
}

func (f *fakes) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/fake" {
			f.control(w, r)
			return
		}
		f.mu.Lock()
		f.calls[r.Method+" "+r.URL.Path]++
		k := f.knobs
		f.mu.Unlock()
		for _, path := range k.Fail {
			if r.URL.Path == path {
				time.Sleep(time.Duration(k.DelayMS) * time.Millisecond)
				reply(w, http.StatusInternalServerError, map[string]string{"error": "sahte hata: " + path})
				return
			}
		}
		if !f.answer(w, r, k) {
			next.ServeHTTP(w, r)
		}
	})
}

func (f *fakes) control(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Method == http.MethodPost {
		var k knobs
		if err := json.NewDecoder(r.Body).Decode(&k); err != nil {
			reply(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		f.knobs = k
		f.eng.setError(k.LastError)
		f.eng.setWorst(k.Worst)
	}
	reply(w, http.StatusOK, map[string]any{"calls": f.calls, "resident": f.resident})
}

func (f *fakes) trace() probe.TraceInfo {
	if f.eng.Status().Running {
		return probe.TraceInfo{IP: "203.0.113.20", Location: "DE", Colo: "FRA", WARP: "on"}
	}
	return probe.TraceInfo{IP: "198.51.100.7", Location: "TR", Colo: "IST", WARP: "off"}
}

// answer writes the fake reply and reports whether the path is one of the faked ones.
func (f *fakes) answer(w http.ResponseWriter, r *http.Request, k knobs) bool {
	var body any
	status := http.StatusOK
	switch r.URL.Path {
	case "/api/trace":
		t := f.trace()
		if k.Worst {
			t.IP, t.Location = "2a02:4780:1234:5678:9abc:def0:1234:5678", "BA" // the longest country name
		}
		body = t
	case "/api/netinfo":
		info := netinfo.Info{Interface: "Wi-Fi", Gateway: "192.168.1.1", DNSServers: []string{"192.168.1.1"}, ModemHint: "Ev modemi", Country: "TR", Colo: "IST"}
		if k.Worst {
			info.Interface = "Realtek PCIe 2.5GbE Family Controller #2 (Hyper-V Virtual Ethernet Adapter)"
			info.ModemHint = "TurkTelekom_ZyxelVMG3625_5G_MisafirAgiUzunIsimliModem"
			info.DNSServers = []string{"2606:4700:4700::1111", "2606:4700:4700::1001", "2001:4860:4860::8888", "192.168.100.254"}
		}
		body = info
	case "/api/services/running":
		body = map[string]any{"running": append([]string{}, k.Running...)}
	case "/api/apps/installed":
		body = map[string]any{"installed": []string{"discord", "steam", "browsers"}}
	case "/api/probe":
		body = probe.Report{Timestamp: time.Now().Format(time.RFC3339), Trace: f.trace(), Targets: []probe.TargetResult{
			{Name: "Discord", Reachable: true, StatusCode: 200, LatencyMS: 61},
			{Name: "Roblox", Reachable: true, StatusCode: 200, LatencyMS: 74},
			{Name: "Pastebin", Reachable: false, Error: "zaman aşımı"},
		}}
	case "/api/speedtest":
		body = probe.SpeedResult{DownloadMbps: 87.4, PingMS: 23, JitterMS: 3, ViaProxy: f.eng.Status().Running}
	case "/api/rescue":
		var req struct {
			Domain  string `json:"domain"`
			AddToEU bool   `json:"add_to_eu"`
		}
		domain := ""
		if json.NewDecoder(r.Body).Decode(&req) == nil {
			domain = config.CleanDomain(req.Domain)
		}
		switch {
		case domain == "":
			status, body = http.StatusBadRequest, map[string]string{"error": "Geçerli bir genel alan adı girin"}
		case req.AddToEU:
			if err := f.store.Update(func(c *config.Config) { c.CustomTunnel = append(c.CustomTunnel, domain) }); err != nil {
				status, body = http.StatusInternalServerError, map[string]string{"error": err.Error()}
				break
			}
			body = map[string]any{"ok": true, "domain": domain, "message": "eklendi", "config": f.store.Get().Redacted()}
		default:
			recommended := "dpi"
			if k.Blocked {
				recommended = "none"
			}
			body = probe.RescueReport{Domain: domain, Recommended: recommended, Paths: []probe.RescuePath{
				{Path: "direct", Error: "bağlantı sıfırlandı"},
				{Path: "dpi", Reachable: !k.Blocked, LatencyMS: 92},
				{Path: "tunnel", Reachable: !k.Blocked, LatencyMS: 140},
				{Path: "europe", PathDown: true},
			}}
		}
	case "/api/tor/countries":
		body = map[string]any{"live": true, "selected": f.store.Get().TorExitCountry, "countries": []map[string]any{
			{"code": "de", "speed": "fast", "suggested": true},
			{"code": "nl", "speed": "fast", "suggested": true},
			{"code": "ch", "speed": "slow", "suggested": false},
		}}
	case "/api/install/status":
		f.mu.Lock()
		body = installer.Status{ResidentEnabled: f.resident, ElevatedTaskEnabled: f.resident, LaunchTaskEnabled: f.resident}
		f.mu.Unlock()
	case "/api/install/setup":
		status, body = f.setup(r)
	case "/api/update/status":
		body = f.update(k, map[string]any{"checked": true})
	case "/api/update/check":
		body = f.update(k, map[string]any{})
	case "/api/update/apply":
		body = map[string]any{"message": "güncelleme indirildi", "version": "v99.9.9"}
	case "/api/shutdown":
		body = map[string]any{"ok": true, "pid": 0, "message": "kapatılıyor"}
	case "/api/relaunch-admin":
		status, body = http.StatusBadRequest, map[string]string{"error": "zaten yönetici"}
	default:
		return false
	}
	time.Sleep(time.Duration(k.DelayMS) * time.Millisecond)
	reply(w, status, body)
	return true
}

func (f *fakes) setup(r *http.Request) (int, any) {
	var req struct {
		InstallStyle  config.InstallStyle `json:"install_style"`
		Mode          config.Mode         `json:"mode"`
		EngineProfile string              `json:"engine_profile"`
		ConnectNow    bool                `json:"connect_now"`
		RequireAdmin  bool                `json:"require_admin"`
	}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		return http.StatusBadRequest, map[string]string{"error": err.Error()}
	}
	err := f.store.Update(func(c *config.Config) {
		c.SetupCompleted = true
		if req.InstallStyle != "" {
			c.InstallStyle = req.InstallStyle
		}
		if req.Mode != "" {
			c.Mode = req.Mode
		}
		if req.EngineProfile != "" {
			c.EngineProfile = req.EngineProfile
		}
	})
	if err != nil {
		return http.StatusInternalServerError, map[string]string{"error": err.Error()}
	}
	f.mu.Lock()
	f.resident = strings.EqualFold(string(req.InstallStyle), "resident")
	f.mu.Unlock()
	if req.ConnectNow {
		go f.eng.Start(f.store.Get())
	}
	f.mu.Lock()
	installed := installer.Status{ResidentEnabled: f.resident, ElevatedTaskEnabled: f.resident, LaunchTaskEnabled: f.resident}
	f.mu.Unlock()
	return http.StatusOK, map[string]any{"ok": true, "config": f.store.Get().Redacted(), "install": installed, "logs": []string{}}
}

func (f *fakes) update(k knobs, extra map[string]any) map[string]any {
	latest := "v27.1.0"
	if k.Update {
		latest = "v99.9.9"
	}
	extra["current"], extra["latest"], extra["update_available"] = "v27.1.0", latest, k.Update
	extra["release_url"] = "https://github.com/KeremKalyoncu/ozevpn/releases"
	extra["install_cmd"] = "winget upgrade OzeVPN"
	return extra
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
