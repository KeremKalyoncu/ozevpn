package main

import (
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"ozevpn/internal/config"
)

func serveOn(t *testing.T, body string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/healthz" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return strings.TrimPrefix(srv.URL, "http://")
}

func TestProbeInstanceRecognisesOzeVPNOnly(t *testing.T) {
	if _, ok := probeInstance(serveOn(t, `{"ok":true,"app":"ozevpn","version":"v6.3.0"}`)); !ok {
		t.Fatal("current OzeVPN not recognised")
	}
	if _, ok := probeInstance(serveOn(t, `{"ok":true,"version":"v6.2.5","build_commit":"abc"}`)); !ok {
		t.Fatal("pre-6.3 OzeVPN (no app field) not recognised")
	}
	if _, ok := probeInstance(serveOn(t, `{"ok":true,"app":"terraria"}`)); ok {
		t.Fatal("foreign app recognised as OzeVPN")
	}
	if _, ok := probeInstance(serveOn(t, `not json`)); ok {
		t.Fatal("non-JSON reply recognised as OzeVPN")
	}
}

func TestChooseListenAddrMovesAwayFromForeignProgram(t *testing.T) {
	// A foreign program (no OzeVPN health endpoint) holds the configured port.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
	busy := ln.Addr().String()

	store, err := config.NewStore(filepath.Join(t.TempDir(), "ozevpn.json"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := chooseListenAddr(store, busy, false)
	if err != nil {
		t.Fatalf("chooseListenAddr: %v", err)
	}
	if got == busy || !strings.HasPrefix(got, "127.0.0.1:77") {
		t.Fatalf("expected a fallback port, got %q", got)
	}
	if store.Get().ListenAddr != got {
		t.Fatalf("fallback port not saved: %q", store.Get().ListenAddr)
	}

	if _, err := chooseListenAddr(store, busy, true); err == nil {
		t.Fatal("an explicit -addr must not be moved")
	}
}

func TestChooseListenAddrDetectsOlderInstance(t *testing.T) {
	addr := serveOn(t, `{"ok":true,"version":"v6.2.5"}`)
	store, err := config.NewStore(filepath.Join(t.TempDir(), "ozevpn.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chooseListenAddr(store, addr, false); !errors.Is(err, errOtherInstance) {
		t.Fatalf("expected errOtherInstance, got %v", err)
	}
}

func TestConfiguredListenAddrDefaults(t *testing.T) {
	if got := configuredListenAddr(filepath.Join(t.TempDir(), "missing.json")); got != defaultListenAddr {
		t.Fatalf("got %q", got)
	}
}
