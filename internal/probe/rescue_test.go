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
