package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"ozevpn/internal/config"
	"ozevpn/internal/engine"
	"ozevpn/internal/warp"
)

func TestServiceRoutesAPI(t *testing.T) {
	tmp := t.TempDir()
	store, err := config.NewStore(filepath.Join(tmp, "ozevpn.json"))
	if err != nil {
		t.Fatal(err)
	}
	h := testHandler(store, engine.NewManager(tmp, warp.NewClient()))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localReq(http.MethodGet, "/api/services", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/services: %d", rec.Code)
	}
	var body struct {
		Services []config.Service `json:"services"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Services) == 0 {
		t.Fatalf("catalog not returned: %v %s", err, rec.Body.String())
	}
	if d, _ := config.ServiceByID("discord"); len(d.BlockedIn) == 0 || !strings.Contains(rec.Body.String(), `"blocked_in":["TR"]`) {
		t.Errorf("catalog must carry the blocked_in field: %s", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localReq(http.MethodPost, "/api/config", `{"service_routes":{"browsers":"dpi"}}`))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("route the service does not offer: status %d, want 400", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localReq(http.MethodPost, "/api/config", `{"service_routes":{"discord":"dpi","steam":""}}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("valid routes: status %d (%s)", rec.Code, rec.Body.String())
	}
	got := store.Get().ServiceRoutes
	if len(got) != 1 || got["discord"] != config.RouteDPI {
		t.Errorf("stored routes = %v, want only discord=dpi", got)
	}

	// The panel language is stored so tray notices can follow it.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localReq(http.MethodPost, "/api/config", `{"language":"xx"}`))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown language: status %d, want 400", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localReq(http.MethodPost, "/api/config", `{"language":"en"}`))
	if rec.Code != http.StatusOK || store.Get().Language != "en" {
		t.Errorf("language not stored: status %d, language %q", rec.Code, store.Get().Language)
	}
}

func TestServicesRunningAPI(t *testing.T) {
	saved := runningApps
	t.Cleanup(func() { runningApps = saved })
	var asked []string
	runningApps = func(names []string) map[string]bool {
		asked = names
		return map[string]bool{"discordptb.exe": true, "steam.exe": true}
	}
	tmp := t.TempDir()
	store, err := config.NewStore(filepath.Join(tmp, "ozevpn.json"))
	if err != nil {
		t.Fatal(err)
	}
	h := testHandler(store, engine.NewManager(tmp, warp.NewClient()))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localReq(http.MethodGet, "/api/services/running", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var body struct {
		Running []string `json:"running"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	// Catalog order, one entry per service, any of its processes counts.
	if strings.Join(body.Running, ",") != "discord,steam" {
		t.Errorf("running = %v, want [discord steam]", body.Running)
	}
	if !slices.Contains(asked, "discord.exe") || !slices.Contains(asked, "spotify.exe") {
		t.Errorf("process names asked = %v, want lowercase catalog names", asked)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localReq(http.MethodPost, "/api/services/running", ""))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST: status %d, want 405", rec.Code)
	}
}

func TestInstalledAppsAPI(t *testing.T) {
	saved := installedApps
	t.Cleanup(func() { installedApps = saved })
	installedApps = func() []string { return []string{"discord", "steam"} }
	tmp := t.TempDir()
	store, err := config.NewStore(filepath.Join(tmp, "ozevpn.json"))
	if err != nil {
		t.Fatal(err)
	}
	h := testHandler(store, engine.NewManager(tmp, warp.NewClient()))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localReq(http.MethodGet, "/api/apps/installed", ""))
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"installed":["discord","steam"]}` {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localReq(http.MethodPost, "/api/apps/installed", "{}"))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status %d", rec.Code)
	}
}

// A client that does not send the notification settings must not switch them off.
func TestConfigUpdateKeepsOmittedNotificationSettings(t *testing.T) {
	tmp := t.TempDir()
	store, err := config.NewStore(filepath.Join(tmp, "ozevpn.json"))
	if err != nil {
		t.Fatal(err)
	}
	h := testHandler(store, engine.NewManager(tmp, warp.NewClient()))
	post := func(body string) {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, localReq(http.MethodPost, "/api/config", body))
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
		}
	}
	post(`{"language":"en"}`)
	if got := store.Get(); !got.NotifySound || !got.NotifyMuteFullscreen {
		t.Fatalf("omitted fields switched off: %v %v", got.NotifySound, got.NotifyMuteFullscreen)
	}
	post(`{"notify_sound":false,"notify_mute_fullscreen":false}`)
	post(`{"language":"tr"}`)
	if got := store.Get(); got.NotifySound || got.NotifyMuteFullscreen {
		t.Fatalf("saved choice lost: %v %v", got.NotifySound, got.NotifyMuteFullscreen)
	}
}
