package server

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"ozevpn/internal/engine"
	"ozevpn/internal/updater"
	"ozevpn/internal/warp"
)

// fakeSignedRelease serves a GitHub-like latest release with a signed manifest and exe.
func fakeSignedRelease(t *testing.T, tag string, exe []byte) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(exe)
	manifest, err := updater.BuildManifest(tag, map[string]string{updater.ExeAsset: hex.EncodeToString(sum[:])})
	if err != nil {
		t.Fatal(err)
	}
	sig := updater.SignatureEncode(ed25519.Sign(priv, manifest))
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dl := "http://" + r.Host + "/dl/" + tag + "/"
		switch r.URL.Path {
		case "/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{"tag_name": tag, "assets": []map[string]string{
				{"name": updater.ExeAsset, "browser_download_url": dl + updater.ExeAsset},
				{"name": updater.ManifestAsset, "browser_download_url": dl + updater.ManifestAsset},
				{"name": updater.SignatureAsset, "browser_download_url": dl + updater.SignatureAsset},
			}})
		case "/dl/" + tag + "/" + updater.ExeAsset:
			_, _ = w.Write(exe)
		case "/dl/" + tag + "/" + updater.ManifestAsset:
			_, _ = w.Write(manifest)
		case "/dl/" + tag + "/" + updater.SignatureAsset:
			_, _ = w.Write(sig)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(ts.Close)
	prevURL, prevVer, prevPrefix, prevKey, prevExe := latestReleaseAPIURL, AppVersion, updateAssetPrefix, updatePublicKey, updateExePath
	latestReleaseAPIURL, AppVersion, updateAssetPrefix, updatePublicKey = ts.URL+"/latest", "v6.2.2", ts.URL+"/dl/", pub
	t.Cleanup(func() {
		latestReleaseAPIURL, AppVersion, updateAssetPrefix, updatePublicKey, updateExePath = prevURL, prevVer, prevPrefix, prevKey, prevExe
	})
}

func applyReq(t *testing.T, opts Options) *httptest.ResponseRecorder {
	t.Helper()
	opts.Store = newTestStore(t)
	opts.Engine = engine.NewManager(t.TempDir(), warp.NewClient())
	opts.SessionToken = "tok"
	opts.ListenAddr = "127.0.0.1:7777"
	req := localReq(http.MethodPost, "/api/update/apply", "")
	req.Header.Set("X-OzeVPN-Token", "tok")
	rec := httptest.NewRecorder()
	NewHandler(opts).ServeHTTP(rec, req)
	return rec
}

func TestUpdateApplyRequiresAuth(t *testing.T) {
	h := testAuthedHandler(newTestStore(t), engine.NewManager(t.TempDir(), warp.NewClient()), "tok")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localReq(http.MethodPost, "/api/update/apply", ""))
	if rec.Code != http.StatusUnauthorized && rec.Code != http.StatusForbidden {
		t.Fatalf("unauthenticated apply got %d", rec.Code)
	}
}

func TestUpdateApplyRefusesDevBuildAndMissingHandoff(t *testing.T) {
	if rec := applyReq(t, Options{Build: BuildInfo{Commit: "abc1234"}}); rec.Code != http.StatusNotImplemented {
		t.Fatalf("no handoff callback: got %d", rec.Code)
	}
	if rec := applyReq(t, Options{OnUpdateStaged: func(*updater.Staged) {}}); rec.Code != http.StatusConflict {
		t.Fatalf("dev build: got %d", rec.Code)
	}
}

func TestUpdateApplyStagesVerifiedBinaryAndHandsOff(t *testing.T) {
	fakeSignedRelease(t, "v6.2.3", []byte("MZ new build"))
	exe := filepath.Join(t.TempDir(), "OzeVPN.exe")
	if err := os.WriteFile(exe, []byte("MZ old build"), 0o755); err != nil {
		t.Fatal(err)
	}
	updateExePath = func() (string, error) { return exe, nil }

	got := make(chan *updater.Staged, 1)
	rec := applyReq(t, Options{Build: BuildInfo{Commit: "abc1234"}, OnUpdateStaged: func(st *updater.Staged) { got <- st }})
	if rec.Code != http.StatusOK {
		t.Fatalf("apply: %d %s", rec.Code, rec.Body.String())
	}
	select {
	case st := <-got:
		if st.Version != "v6.2.3" {
			t.Fatalf("staged %+v", st)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("handoff callback not called")
	}
	if b, _ := os.ReadFile(exe); string(b) != "MZ new build" {
		t.Fatalf("exe not swapped: %q", b)
	}
	if b, _ := os.ReadFile(updater.OldPath(exe)); string(b) != "MZ old build" {
		t.Fatalf("previous exe not kept for rollback: %q", b)
	}
}

func TestUpdateApplyRejectsTamperedBinary(t *testing.T) {
	fakeSignedRelease(t, "v6.2.3", []byte("MZ new build"))
	updatePublicKey, _, _ = ed25519.GenerateKey(rand.Reader) // manifest signed by another key
	exe := filepath.Join(t.TempDir(), "OzeVPN.exe")
	if err := os.WriteFile(exe, []byte("MZ old build"), 0o755); err != nil {
		t.Fatal(err)
	}
	updateExePath = func() (string, error) { return exe, nil }
	called := false
	rec := applyReq(t, Options{Build: BuildInfo{Commit: "abc1234"}, OnUpdateStaged: func(*updater.Staged) { called = true }})
	if rec.Code != http.StatusBadGateway || called {
		t.Fatalf("got %d called=%v body=%s", rec.Code, called, rec.Body.String())
	}
	if b, _ := os.ReadFile(exe); string(b) != "MZ old build" {
		t.Fatal("exe modified despite failed verification")
	}
}
