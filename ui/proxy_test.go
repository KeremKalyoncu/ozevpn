package main

import (
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

var testToken = strings.Repeat("ab", 32)

// fakeCore records what reaches it; app is what its health endpoint claims to be.
func fakeCore(t *testing.T, app string, seen *[]*http.Request) *core {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*seen = append(*seen, r.Clone(r.Context()))
		fmt.Fprintf(w, `{"ok":true,"app":%q,"version":"v1"}`, app)
	}))
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	write := func(name, data string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("ozevpn.json", fmt.Sprintf(`{"listen_addr":%q}`, strings.TrimPrefix(srv.URL, "http://")))
	write(".ozevpn_token", testToken)
	return &core{dir: dir}
}

func request(c *core, method, path string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "http://wails.localhost"+path, nil)
	r.Header.Set("Origin", "http://wails.localhost")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	r.Header.Set("Cookie", "a=b")
	r.Header.Set("X-OzeVPN-Token", "from-the-page")
	w := httptest.NewRecorder()
	c.handler().ServeHTTP(w, r)
	return w
}

func TestProxyAddsTheTokenAndDropsWebHeaders(t *testing.T) {
	var seen []*http.Request
	c := fakeCore(t, "ozevpn", &seen)
	if w := request(c, http.MethodPost, "/api/connect"); w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	got := seen[len(seen)-1]
	if got.Header.Get("X-OzeVPN-Token") != testToken {
		t.Error("token missing")
	}
	for _, name := range []string{"Origin", "Cookie", "Sec-Fetch-Site"} {
		if got.Header.Get(name) != "" {
			t.Errorf("%s reached the core", name)
		}
	}
	if seen[0].URL.Path != "/api/healthz" || seen[0].Header.Get("X-OzeVPN-Token") != "" {
		t.Error("identity must be checked first, without the token")
	}
}

func TestStaticFilesCarryNoToken(t *testing.T) {
	var seen []*http.Request
	c := fakeCore(t, "ozevpn", &seen)
	request(c, http.MethodGet, "/app/main.html")
	if seen[len(seen)-1].Header.Get("X-OzeVPN-Token") != "" {
		t.Error("token sent with a static file")
	}
}

func TestOtherProgramOnThePortGetsNothing(t *testing.T) {
	var seen []*http.Request
	c := fakeCore(t, "something-else", &seen)
	if w := request(c, http.MethodGet, "/api/status"); w.Code != http.StatusBadGateway {
		t.Fatalf("status %d", w.Code)
	}
	for _, r := range seen {
		if r.URL.Path != "/api/healthz" || r.Header.Get("X-OzeVPN-Token") != "" {
			t.Errorf("leaked: %s", r.URL.Path)
		}
	}
}

func TestOnlyListedRequestsPass(t *testing.T) {
	var seen []*http.Request
	c := fakeCore(t, "ozevpn", &seen)
	for _, bad := range [][2]string{
		{http.MethodGet, "/api/shutdown"}, {http.MethodPost, "/api/relaunch-admin"}, {http.MethodGet, "/api/connect"},
		{http.MethodPost, "/fake"}, {http.MethodPost, "/proxy.pac"}, {http.MethodGet, "/api/install/setup"},
		{http.MethodGet, "/auth"}, {http.MethodGet, "/"}, {http.MethodGet, "/app/../api/metrics"},
	} {
		if w := request(c, bad[0], bad[1]); w.Code != http.StatusForbidden {
			t.Errorf("%s %s: %d", bad[0], bad[1], w.Code)
		}
	}
	if len(seen) != 0 {
		t.Errorf("%d requests reached the core", len(seen))
	}
}

// The page may call exactly these; adding one is a deliberate change here too.
func TestAllowListIsExactlyTheDocumentedOne(t *testing.T) {
	want := []string{
		"GET /api/apps/installed", "GET /api/config", "GET /api/export/openwrt", "GET /api/healthz", "GET /api/install/status",
		"GET /api/metrics", "GET /api/netinfo", "GET /api/probe", "GET /api/services", "GET /api/services/running", "GET /api/speedtest",
		"GET /api/status", "GET /api/tor/countries", "GET /api/trace", "GET /api/update/check", "GET /api/update/status", "GET /proxy.pac",
		"POST /api/config", "POST /api/connect", "POST /api/disconnect", "POST /api/emergency-reset",
		"POST /api/install/setup", "POST /api/new-identity", "POST /api/reload", "POST /api/rescue", "POST /api/shutdown", "POST /api/update/apply",
	}
	got := slices.Sorted(maps.Keys(allowedAPI))
	if !slices.Equal(got, want) {
		t.Fatalf("allowed %q", got)
	}
}

func TestOnlyLoopbackAddressesAreUsed(t *testing.T) {
	c := &core{dir: t.TempDir()}
	if err := os.WriteFile(filepath.Join(c.dir, "ozevpn.json"), []byte(`{"listen_addr":"192.0.2.1:7777"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := c.address(); got != defaultAddr {
		t.Fatalf("address %q", got)
	}
}

func TestInstanceIDIsAValidMutexName(t *testing.T) {
	id := instanceID(`C:\Users\a b\AppData\Local\OzeVPN`)
	if strings.ContainsAny(id, `\ /:`) {
		t.Fatalf("id %q", id)
	}
	if id != instanceID(`c:\users\a b\appdata\local\ozevpn\`) || id == instanceID(`C:\other`) {
		t.Fatal("the same folder must give the same id, another folder another")
	}
}

// A measurement still running keeps a minimised window from closing under it.
func TestCoreIsBusyWhileAMeasurementRuns(t *testing.T) {
	var during []bool
	var c *core
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/healthz" {
			during = append(during, c.busy())
		}
		fmt.Fprint(w, `{"ok":true,"app":"ozevpn","version":"v1"}`)
	}))
	defer srv.Close()
	dir := t.TempDir()
	for name, data := range map[string]string{
		"ozevpn.json":   fmt.Sprintf(`{"listen_addr":%q}`, strings.TrimPrefix(srv.URL, "http://")),
		".ozevpn_token": testToken,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	c = &core{dir: dir}
	request(c, http.MethodGet, "/api/speedtest")
	request(c, http.MethodPost, "/api/rescue")
	request(c, http.MethodGet, "/api/status")
	if want := []bool{true, true, false}; !slices.Equal(during, want) {
		t.Errorf("busy while handling: %v, want %v", during, want)
	}
	if c.busy() {
		t.Error("still busy afterwards")
	}
}
