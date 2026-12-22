package probe

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
)

// The direct path must use the direct test inbound when there is one, not dial from the process.
func TestDomainPathsGoThroughTheirProxy(t *testing.T) {
	var hits atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodConnect && r.Host == "example.invalid:443" {
			hits.Add(1)
		}
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer proxy.Close()
	u, err := url.Parse(proxy.URL)
	if err != nil {
		t.Fatal(err)
	}
	rep := TestDomainPaths(context.Background(), "example.invalid", []Path{{Name: "direct", Proxy: u}, {Name: "dpi", Proxy: u}})
	if hits.Load() != 2 {
		t.Fatalf("proxy saw %d requests, want 2", hits.Load())
	}
	if len(rep.Paths) != 2 || rep.Paths[0].Path != "direct" || rep.Paths[1].Path != "dpi" || rep.Recommended != "none" {
		t.Fatalf("report = %+v", rep)
	}
}

func TestDomainPathsTellDeadPathFromBlockedSite(t *testing.T) {
	control := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer control.Close()
	old := controlURL
	controlURL = "http://control.invalid/generate_204"
	defer func() { controlURL = old }()

	proxy := func(controlOpens bool) *url.URL {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Host == "control.invalid" && controlOpens {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			w.WriteHeader(http.StatusBadGateway)
		}))
		t.Cleanup(srv.Close)
		u, err := url.Parse(srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		return u
	}

	rep := TestDomainPaths(context.Background(), "example.invalid",
		[]Path{{Name: "direct", Proxy: proxy(true)}, {Name: "tunnel", Proxy: proxy(false)}})
	if rep.Paths[0].Reachable || rep.Paths[0].PathDown {
		t.Errorf("blocked site on a working path = %+v", rep.Paths[0])
	}
	if rep.Paths[1].Reachable || !rep.Paths[1].PathDown {
		t.Errorf("dead path = %+v", rep.Paths[1])
	}
}
