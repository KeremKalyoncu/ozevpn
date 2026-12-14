package server

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"ozevpn/internal/config"
	"ozevpn/internal/engine"
	"ozevpn/internal/warp"
)

// The setup wizard used to store any mode string it was sent; an unknown mode then reached the
// engine. It must be validated like /api/config.
func TestInstallSetupRejectsUnknownMode(t *testing.T) {
	tmp := t.TempDir()
	store, err := config.NewStore(filepath.Join(tmp, "ozevpn.json"))
	if err != nil {
		t.Fatal(err)
	}
	h := testHandler(store, engine.NewManager(tmp, warp.NewClient()))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localReq(http.MethodPost, "/api/install/setup", `{"mode":"bogus"}`))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown mode: status %d, want 400", rec.Code)
	}
	if got := store.Get(); got.Mode == "bogus" || got.SetupCompleted {
		t.Fatalf("unknown mode was stored: mode=%q setup=%v", got.Mode, got.SetupCompleted)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localReq(http.MethodPost, "/api/install/setup", `{"mode":"dpi"}`))
	if rec.Code != http.StatusOK {
		t.Fatalf("dpi mode: status %d (%s), want 200", rec.Code, rec.Body.String())
	}
	if got := store.Get().Mode; got != config.ModeDPIBypass {
		t.Fatalf("mode = %q, want dpi", got)
	}
}
