package server

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"

	"ozevpn/web"
)

func TestAppAssetsAreServedWithoutSessionAndListNothing(t *testing.T) {
	h := NewHandler(Options{Store: newFakeStore(), Engine: &fakeEngine{}, SessionToken: GenerateSessionToken()})
	get := func(path string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, localReq(http.MethodGet, path, ""))
		return rec
	}
	for _, path := range []string{"/app/main.html", "/app/app.js", "/app/app.css", "/app/logic.js", "/app/i18n.js"} {
		rec := get(path)
		if rec.Code != http.StatusOK {
			t.Errorf("%s: %d", path, rec.Code)
		}
		if rec.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s: no CSP", path)
		}
	}
	if code := get("/app/").Code; code != http.StatusNotFound {
		t.Errorf("directory listing: %d", code)
	}
	if code := get("/api/status").Code; code != http.StatusUnauthorized {
		t.Errorf("API without token: %d", code)
	}
}

func TestAppAssetsBudget(t *testing.T) {
	total := 0
	err := fs.WalkDir(web.AppFS, "app", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := web.AppFS.ReadFile(path)
		total += len(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if total > 150*1024 {
		t.Fatalf("web/app exceeds 150 KB: %d bytes", total)
	}
}
