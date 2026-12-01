package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"ozevpn/internal/engine"
	"ozevpn/internal/warp"
)

func TestTorCountriesFallbackAndConfigGuard(t *testing.T) {
	store := newTestStore(t)
	h := testAuthedHandler(store, engine.NewManager(t.TempDir(), warp.NewClient()), "tok")
	do := func(method, path, body string) *httptest.ResponseRecorder {
		req := localReq(method, path, body)
		req.Header.Set("X-OzeVPN-Token", "tok")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	rec := do(http.MethodGet, "/api/tor/countries", "")
	var got struct {
		Live      bool `json:"live"`
		Countries []struct {
			Code string `json:"code"`
		} `json:"countries"`
	}
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil || len(got.Countries) == 0 {
		t.Fatalf("countries: %d %s", rec.Code, rec.Body.String())
	}

	cfg := store.Get()
	cfg.TorExitCountry = "tr" // no Tor exits there
	b, _ := json.Marshal(cfg)
	if rec := do(http.MethodPost, "/api/config", string(b)); rec.Code != http.StatusBadRequest {
		t.Fatalf("country without exits accepted: %d", rec.Code)
	}
	cfg.TorExitCountry = "de"
	b, _ = json.Marshal(cfg)
	if rec := do(http.MethodPost, "/api/config", string(b)); rec.Code != http.StatusOK {
		t.Fatalf("de rejected: %d %s", rec.Code, rec.Body.String())
	}
	if store.Get().TorExitCountry != "de" {
		t.Fatal("country not stored")
	}
	cfg.TorExitCountry = ""
	b, _ = json.Marshal(cfg)
	if rec := do(http.MethodPost, "/api/config", string(b)); rec.Code != http.StatusOK || store.Get().TorExitCountry != "" {
		t.Fatalf("back to automatic failed: %d", rec.Code)
	}
}
