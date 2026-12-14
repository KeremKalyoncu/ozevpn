package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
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
