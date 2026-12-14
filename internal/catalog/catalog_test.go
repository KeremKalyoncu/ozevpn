package catalog

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ozevpn/internal/config"
)

func newKey(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

// catalogJSON renders a valid catalog of the given version; every test uses a higher version
// than the last, since the active catalog is process-wide and only moves forward.
func catalogJSON(t *testing.T, version int64) []byte {
	t.Helper()
	b, err := json.Marshal(config.Catalog{Version: version, Services: []config.Service{
		{ID: "kick", Name: "Kick", Domains: []string{"kick.com"}, Routes: []config.Route{config.RouteDirect, config.RouteDPI}, BlockedIn: []string{"TR"}},
		{ID: "browsers", Name: "Web tarayıcıları", Processes: []string{"chrome.exe"}, Routes: []config.Route{config.RouteDirect, config.RouteTunnel}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// serve publishes data and sig the way the repository does: the catalog URL and URL+".sig".
func serve(t *testing.T, data, sig []byte) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/catalog.json":
			_, _ = w.Write(data)
		case "/catalog.json.sig":
			_, _ = w.Write(sig)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL + "/catalog.json"
}

func TestVerify(t *testing.T) {
	pub, priv := newKey(t)
	otherPub, _ := newKey(t)
	data := catalogJSON(t, config.BuiltinCatalogVersion+1)
	sig := Sign(data, priv)

	c, err := Verify(data, sig, pub)
	if err != nil || c.Version != config.BuiltinCatalogVersion+1 || len(c.Services) != 2 {
		t.Fatalf("good catalog: %+v, %v", c, err)
	}

	tampered := []byte(strings.Replace(string(data), "kick.com", "evil.com", 1))
	unknownField := []byte(`{"version":5,"services":[],"extra":1}`)
	invalid := []byte(`{"version":5,"services":[]}`)
	cases := map[string]struct {
		data, sig []byte
		pub       ed25519.PublicKey
	}{
		"tampered data":    {tampered, sig, pub},
		"other key":        {data, sig, otherPub},
		"garbage sig":      {data, []byte("not base64!"), pub},
		"short sig":        {data, []byte(base64.StdEncoding.EncodeToString([]byte("short"))), pub},
		"unknown field":    {unknownField, Sign(unknownField, priv), pub},
		"fails validation": {invalid, Sign(invalid, priv), pub},
	}
	for name, c := range cases {
		if _, err := Verify(c.data, c.sig, c.pub); !errors.Is(err, ErrRejected) {
			t.Errorf("%s: err = %v, want ErrRejected", name, err)
		}
	}
}

func TestFetchAppliesCachesAndReloads(t *testing.T) {
	pub, priv := newKey(t)
	dir := t.TempDir()
	version := config.CatalogVersion() + 10
	data := catalogJSON(t, version)
	u := &Updater{Dir: dir, URL: serve(t, data, Sign(data, priv)), Pub: pub}

	applied := false
	u.tick(context.Background(), func() { applied = true })
	if !applied || config.CatalogVersion() != version {
		t.Fatalf("new catalog not applied: applied=%v version=%d", applied, config.CatalogVersion())
	}
	if _, ok := config.ServiceByID("kick"); !ok {
		t.Error("service from the downloaded catalog missing")
	}
	if ok, err := u.Fetch(context.Background()); ok || err != nil {
		t.Errorf("same version again: applied=%v err=%v, want ignored", ok, err)
	}

	// The cache holds the signed bytes; a later start verifies and applies them again. Here the
	// same version is already active, so it is accepted but changes nothing.
	if ok, err := u.LoadCache(); ok || err != nil {
		t.Errorf("cache of the active version: applied=%v err=%v", ok, err)
	}
	b, err := os.ReadFile(filepath.Join(dir, CacheFile))
	if err != nil {
		t.Fatal(err)
	}
	var e cacheEntry
	if err := json.Unmarshal(b, &e); err != nil || string(e.Data) != string(data) {
		t.Errorf("cache does not hold the downloaded bytes: %v", err)
	}
}

func TestLoadCache(t *testing.T) {
	pub, priv := newKey(t)
	dir := t.TempDir()
	u := &Updater{Dir: dir, Pub: pub}
	if ok, err := u.LoadCache(); ok || err != nil {
		t.Fatalf("no cache: applied=%v err=%v", ok, err)
	}

	version := config.CatalogVersion() + 10
	data := catalogJSON(t, version)
	if err := u.writeCache(cacheEntry{Data: data, Sig: Sign(data, priv)}); err != nil {
		t.Fatal(err)
	}
	if ok, err := u.LoadCache(); !ok || err != nil || config.CatalogVersion() != version {
		t.Fatalf("valid cache: applied=%v err=%v version=%d", ok, err, config.CatalogVersion())
	}

	// A cache edited on disk is refused like a forged download.
	newer := catalogJSON(t, version+1)
	if err := u.writeCache(cacheEntry{Data: newer, Sig: Sign(data, priv)}); err != nil {
		t.Fatal(err)
	}
	if ok, err := u.LoadCache(); ok || !errors.Is(err, ErrRejected) {
		t.Errorf("edited cache: applied=%v err=%v", ok, err)
	}
	if err := os.WriteFile(filepath.Join(dir, CacheFile), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := u.LoadCache(); err == nil {
		t.Error("corrupt cache accepted")
	}
}

func TestFetchRefusesBadDownloads(t *testing.T) {
	pub, priv := newKey(t)
	_, otherPriv := newKey(t)
	before := config.CatalogVersion()
	data := catalogJSON(t, before+100)
	huge := make([]byte, maxCatalogBytes+1)

	cases := map[string]struct {
		url      string
		rejected bool
	}{
		"signed by another key": {serve(t, data, Sign(data, otherPriv)), true},
		"not published (404)":   {serve(t, data, Sign(data, priv)) + "-missing", false},
		"too large":             {serve(t, huge, Sign(huge, priv)), false},
	}
	for name, c := range cases {
		dir := t.TempDir()
		u := &Updater{Dir: dir, URL: c.url, Pub: pub}
		ok, err := u.Fetch(context.Background())
		if ok || err == nil || errors.Is(err, ErrRejected) != c.rejected {
			t.Errorf("%s: applied=%v err=%v, want rejected=%v", name, ok, err, c.rejected)
		}
		if _, statErr := os.Stat(filepath.Join(dir, CacheFile)); statErr == nil {
			t.Errorf("%s: a refused download was cached", name)
		}
		u.tick(context.Background(), func() { t.Errorf("%s: onApplied ran", name) })
	}
	if config.CatalogVersion() != before {
		t.Errorf("a refused download changed the active catalog")
	}
}

func TestPublicKey(t *testing.T) {
	saved := publicKeyB64
	t.Cleanup(func() { publicKeyB64 = saved })

	publicKeyB64 = "\n"
	if _, ok, err := PublicKey(); ok || err != nil {
		t.Errorf("empty key file: ok=%v err=%v, want updates off", ok, err)
	}
	pub, _ := newKey(t)
	publicKeyB64 = base64.StdEncoding.EncodeToString(pub) + "\n"
	if got, ok, err := PublicKey(); !ok || err != nil || !got.Equal(pub) {
		t.Errorf("valid key: ok=%v err=%v", ok, err)
	}
	publicKeyB64 = "c2hvcnQ="
	if _, ok, err := PublicKey(); ok || err == nil {
		t.Errorf("wrong-length key: ok=%v err=%v", ok, err)
	}
}
