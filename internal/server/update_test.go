package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"ozevpn/internal/config"
)

func TestCompareSemVer(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"v6.1.2", "v6.1.2", 0},
		{"v6.1.2", "v6.2.0", -1},
		{"v6.2.0", "v6.1.9", 1},
		{"6.1.2", "v6.1.10", -1},
		{"v6.1.2-rc1", "v6.1.2", 0},
	}
	for _, tc := range cases {
		if got := compareSemVer(tc.a, tc.b); got != tc.want {
			t.Fatalf("compareSemVer(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func withFakeReleaseAPI(t *testing.T, tag string) *int {
	t.Helper()
	hits := new(int)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*hits++
		if ua := r.Header.Get("User-Agent"); !strings.HasPrefix(ua, "OzeVPN-UpdateCheck/") {
			t.Errorf("unexpected User-Agent %q", ua)
		}
		_, _ = w.Write([]byte(`{"tag_name":"` + tag + `","html_url":"https://github.com/KeremKalyoncu/ozevpn/releases/tag/` + tag + `"}`))
	}))
	t.Cleanup(ts.Close)
	prevURL, prevVer := latestReleaseAPIURL, AppVersion
	latestReleaseAPIURL, AppVersion = ts.URL, "v6.2.2"
	t.Cleanup(func() { latestReleaseAPIURL, AppVersion = prevURL, prevVer })
	return hits
}

func newTestStore(t *testing.T) *config.Store {
	t.Helper()
	st, err := config.NewStore(filepath.Join(t.TempDir(), "ozevpn.json"))
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestAutoUpdateTickNotifiesOncePerVersion(t *testing.T) {
	withFakeReleaseAPI(t, "v6.3.0")
	st := newTestStore(t)
	var got []string
	notify := func(latest, _ string) { got = append(got, latest) }

	n := autoUpdateTick(context.Background(), st, "", notify)
	n = autoUpdateTick(context.Background(), st, n, notify)
	if len(got) != 1 || got[0] != "v6.3.0" || n != "v6.3.0" {
		t.Fatalf("notifications = %v (notified=%q), want exactly one for v6.3.0", got, n)
	}
	res, _, ok := loadCachedUpdate()
	if !ok || !res.UpdateAvailable || res.Latest != "v6.3.0" {
		t.Fatalf("cached result = %+v ok=%v", res, ok)
	}
}

func TestAutoUpdateTickRespectsOptOut(t *testing.T) {
	hits := withFakeReleaseAPI(t, "v6.3.0")
	st := newTestStore(t)
	if err := st.Update(func(c *config.Config) { c.DisableUpdateCheck = true }); err != nil {
		t.Fatal(err)
	}
	called := false
	autoUpdateTick(context.Background(), st, "", func(string, string) { called = true })
	if called || *hits != 0 {
		t.Fatalf("opt-out ignored: notified=%v requests=%d", called, *hits)
	}
}

func TestAutoUpdateTickSilentWhenCurrent(t *testing.T) {
	withFakeReleaseAPI(t, "v6.2.2")
	called := false
	autoUpdateTick(context.Background(), newTestStore(t), "", func(string, string) { called = true })
	if called {
		t.Fatal("notified although running the latest version")
	}
}
