package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"ozevpn/internal/config"
	"ozevpn/internal/engine"
)

type fakeStore struct {
	mu  sync.RWMutex
	cfg config.Config
}

func newFakeStore() *fakeStore {
	return &fakeStore{cfg: config.DefaultConfig()}
}

func (f *fakeStore) Get() config.Config {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.cfg
}

func (f *fakeStore) Update(fn func(*config.Config)) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn(&f.cfg)
	return nil
}

type fakeEngine struct {
	mu             sync.Mutex
	st             engine.EngineState
	startLogs      []string
	startErr       error
	reloadMsg      string
	reloadErr      error
	rotateMsg      string
	rotateErr      error
	stopCalls      int
	emergencyCalls int
}

func (f *fakeEngine) Status() engine.EngineState {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.st
}

func (f *fakeEngine) Start(cfg config.Config) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.startErr != nil {
		return f.startLogs, f.startErr
	}
	f.st.Running = true
	f.st.State = "Connected"
	f.st.ActiveProfile = cfg.EngineProfile
	f.st.ProxyPort = 10808
	return f.startLogs, nil
}

func (f *fakeEngine) Stop() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stopCalls++
	f.st.Running = false
	f.st.State = "Disconnected"
}

func (f *fakeEngine) EmergencyReset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.emergencyCalls++
	f.st.Running = false
	f.st.State = "Disconnected"
}

func (f *fakeEngine) ReloadRouting(cfg config.Config) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.reloadErr != nil {
		return "", f.reloadErr
	}
	if f.reloadMsg != "" {
		return f.reloadMsg, nil
	}
	return "reloaded", nil
}

func (f *fakeEngine) RotateTorIdentity() (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.rotateErr != nil {
		return "", f.rotateErr
	}
	if f.rotateMsg != "" {
		return f.rotateMsg, nil
	}
	return "rotated", nil
}

func (f *fakeEngine) TorGeoFiles() (string, string)           { return "", "" }
func (f *fakeEngine) ProbeProxies() map[config.Route]*url.URL { return nil }
func (f *fakeEngine) OpSeq() uint64                           { return 1 }
func (f *fakeEngine) StopForHandoff() bool                    { return false }

func authedFakeReq(method, path, body, tok string) *http.Request {
	req := localReq(method, path, body)
	req.Header.Set("Origin", "http://127.0.0.1:7777")
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	if tok != "" {
		req.Header.Set("X-OzeVPN-Token", tok)
	}
	return req
}

func TestFakeInterfacesControlPlaneLifecycle(t *testing.T) {
	const tok = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	st := newFakeStore()
	_ = st.Update(func(c *config.Config) {
		c.CustomServer = "vless://11111111-2222-3333-4444-555555555555@eu.example.com:443?security=tls"
	})
	eng := &fakeEngine{
		st:        engine.EngineState{State: "Disconnected", SingBoxReady: true},
		startLogs: []string{"started"},
		rotateMsg: "new-ip-ok",
		reloadMsg: "reload-ok",
	}
	h := NewHandler(Options{
		Store:        st,
		Engine:       eng,
		SessionToken: tok,
		ListenAddr:   "127.0.0.1:7777",
	})

	// 1. /api/healthz works without auth token and reports ready state
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localReq(http.MethodGet, "/api/healthz", ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"app":"ozevpn"`) {
		t.Fatalf("healthz unexpected: %d %s", rec.Code, rec.Body.String())
	}

	// 2. GET /api/config redacts CustomServer secret
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, authedFakeReq(http.MethodGet, "/api/config", "", tok))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/config failed: %d", rec.Code)
	}
	var gotCfg config.Config
	if err := json.Unmarshal(rec.Body.Bytes(), &gotCfg); err != nil {
		t.Fatal(err)
	}
	if !gotCfg.CustomServerSet || gotCfg.CustomServer != "" {
		t.Fatalf("expected CustomServer redacted, got set=%v val=%q", gotCfg.CustomServerSet, gotCfg.CustomServer)
	}

	// 3. POST /api/config sanitizes custom_bypass_apps and preserves valid entries
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, authedFakeReq(http.MethodPost, "/api/config", `{"custom_bypass_apps":["OBS64","C:\\Games\\steam.exe","../bad.exe"]}`, tok))
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/config failed: %d %s", rec.Code, rec.Body.String())
	}
	apps := st.Get().CustomBypassApps
	if len(apps) != 2 || apps[0] != "obs64.exe" || apps[1] != "steam.exe" {
		t.Fatalf("expected sanitized custom_bypass_apps, got %#v", apps)
	}

	// 4. POST /api/new-identity rejects when disconnected
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, authedFakeReq(http.MethodPost, "/api/new-identity", "", tok))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when disconnected, got %d", rec.Code)
	}

	// 5. POST /api/connect transitions fake engine to Connected
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, authedFakeReq(http.MethodPost, "/api/connect", "", tok))
	if rec.Code != http.StatusOK || !eng.Status().Running {
		t.Fatalf("connect failed: %d %s", rec.Code, rec.Body.String())
	}

	// 6. GET /api/status reflects Connected state
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, authedFakeReq(http.MethodGet, "/api/status", "", tok))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"Connected"`) {
		t.Fatalf("status unexpected: %d %s", rec.Code, rec.Body.String())
	}

	// 7. POST /api/reload and /api/new-identity succeed while connected
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, authedFakeReq(http.MethodPost, "/api/reload", "", tok))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "reload-ok") {
		t.Fatalf("reload failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, authedFakeReq(http.MethodPost, "/api/new-identity", "", tok))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "new-ip-ok") {
		t.Fatalf("new-identity failed: %d %s", rec.Code, rec.Body.String())
	}

	// 8. POST /api/disconnect and /api/emergency-reset
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, authedFakeReq(http.MethodPost, "/api/disconnect", "", tok))
	if rec.Code != http.StatusOK || eng.Status().Running || eng.stopCalls != 1 {
		t.Fatalf("disconnect unexpected: %d running=%v stops=%d", rec.Code, eng.Status().Running, eng.stopCalls)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, authedFakeReq(http.MethodPost, "/api/emergency-reset", "", tok))
	if rec.Code != http.StatusOK || eng.emergencyCalls != 1 {
		t.Fatalf("emergency-reset unexpected: %d calls=%d", rec.Code, eng.emergencyCalls)
	}

	// 9. POST /api/connect surfaces engine error cleanly
	eng.startErr = errors.New("boom")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, authedFakeReq(http.MethodPost, "/api/connect", "", tok))
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "boom") {
		t.Fatalf("expected 500 boom on connect failure, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestApplyIncomingConfigKeepsTrayHint(t *testing.T) {
	c := config.Config{TrayHintShown: true}
	applyIncomingConfig(&c, config.Config{})
	if !c.TrayHintShown {
		t.Fatal("saving settings from the panel must not reset the tray hint")
	}
}
