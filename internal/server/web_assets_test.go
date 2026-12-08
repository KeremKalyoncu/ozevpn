package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"ozevpn/web"
)

func TestWebAssetsEmbeddedAndServedWithETag(t *testing.T) {
	modules := []string{
		"js/main.js",
		"js/actions.js",
		"js/api.js",
		"js/helpers.js",
		"js/i18n.js",
		"js/i18n_tr.js",
		"js/i18n_en.js",
		"js/render.js",
		"js/state.js",
		"js/ui.js",
	}
	for _, m := range modules {
		if _, err := web.FS.ReadFile(m); err != nil {
			t.Fatalf("missing embedded ES module %s: %v", m, err)
		}
	}

	h := NewHandler(Options{
		Store:  newFakeStore(),
		Engine: &fakeEngine{},
	})

	// /js/main.js must return 200 with Cache-Control: no-cache and ETag
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localReq(http.MethodGet, "/js/main.js", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /js/main.js status = %d, want 200", rec.Code)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("GET /js/main.js Cache-Control = %q, want no-cache", cc)
	}
	etag := rec.Header().Get("ETag")
	if etag == "" {
		t.Fatal("GET /js/main.js missing ETag header")
	}

	// Matching If-None-Match must return 304 Not Modified
	req304 := localReq(http.MethodGet, "/js/main.js", "")
	req304.Header.Set("If-None-Match", etag)
	rec304 := httptest.NewRecorder()
	h.ServeHTTP(rec304, req304)
	if rec304.Code != http.StatusNotModified {
		t.Fatalf("GET /js/main.js with matching ETag = %d, want 304", rec304.Code)
	}

	// index.html must inject ?v=<hash> onto theme.js, style.css, and js/main.js
	recIdx := httptest.NewRecorder()
	h.ServeHTTP(recIdx, localReq(http.MethodGet, "/", ""))
	if recIdx.Code != http.StatusOK {
		t.Fatalf("GET / status = %d, want 200", recIdx.Code)
	}
	body := recIdx.Body.String()
	for _, asset := range []string{"/theme.js?v=", "/style.css?v=", "/js/main.js?v="} {
		if !strings.Contains(body, asset) {
			t.Fatalf("index.html missing cache-busted reference %q", asset)
		}
	}
}
