package updater

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLatestTagViaRedirect(t *testing.T) {
	var location string
	status := http.StatusFound
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodHead {
			t.Errorf("method %s, want HEAD", r.Method)
		}
		if location != "" {
			w.Header().Set("Location", location)
		}
		w.WriteHeader(status)
	}))
	defer srv.Close()
	page := srv.URL + "/KeremKalyoncu/ozevpn/releases/latest"

	cases := []struct {
		name, loc string
		status    int
		want      string
		wantErr   bool
	}{
		{"ok", srv.URL + "/KeremKalyoncu/ozevpn/releases/tag/v6.2.9", http.StatusFound, "v6.2.9", false},
		{"other repo", srv.URL + "/evil/ozevpn/releases/tag/v9.9.9", http.StatusFound, "", true},
		{"bad tag", srv.URL + "/KeremKalyoncu/ozevpn/releases/tag/v6.2.9-evil", http.StatusFound, "", true},
		{"path traversal", srv.URL + "/KeremKalyoncu/ozevpn/releases/tag/../../x/v1.0.0", http.StatusFound, "", true},
		{"no redirect", "", http.StatusOK, "", true},
	}
	for _, c := range cases {
		location, status = c.loc, c.status
		got, err := LatestTagViaRedirect(context.Background(), nil, page, "test")
		if (err != nil) != c.wantErr || got != c.want {
			t.Errorf("%s: got %q err=%v, want %q wantErr=%v", c.name, got, err, c.want, c.wantErr)
		}
	}
}

func TestReleaseAssetsFor(t *testing.T) {
	a := releaseAssetsFor(DefaultAssetPrefix, "v6.2.9")
	if a[ExeAsset] != DefaultAssetPrefix+"v6.2.9/OzeVPN.exe" || len(a) != 3 {
		t.Fatalf("unexpected assets: %v", a)
	}
}
