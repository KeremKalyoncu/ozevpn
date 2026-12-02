package engine

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"ozevpn/internal/config"
)

func TestWaitTorBootstrap(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "tor.log")

	t.Run("bootstrapped", func(t *testing.T) {
		_ = os.WriteFile(logPath, []byte("[notice] Bootstrapped 45%\n"), 0o600)
		go func() {
			time.Sleep(600 * time.Millisecond)
			_ = os.WriteFile(logPath, []byte("[notice] Bootstrapped 100% (done): Done\n"), 0o600)
		}()
		if !waitTorBootstrap(logPath, make(chan error), make(chan struct{}), 5*time.Second) {
			t.Fatal("want true once the log reports 100%")
		}
	})
	t.Run("tor exited", func(t *testing.T) {
		_ = os.WriteFile(logPath, []byte("starting\n"), 0o600)
		exited := make(chan error, 1)
		exited <- errors.New("exit 1")
		if waitTorBootstrap(logPath, exited, make(chan struct{}), 5*time.Second) {
			t.Fatal("want false when tor exits")
		}
	})
	t.Run("disconnected", func(t *testing.T) {
		stop := make(chan struct{})
		close(stop)
		if waitTorBootstrap(logPath, make(chan error), stop, 5*time.Second) {
			t.Fatal("want false when the connection is stopped")
		}
	})
	t.Run("timeout", func(t *testing.T) {
		start := time.Now()
		if waitTorBootstrap(logPath, make(chan error), make(chan struct{}), 700*time.Millisecond) {
			t.Fatal("want false on timeout")
		}
		if time.Since(start) > 3*time.Second {
			t.Fatal("timeout not honoured")
		}
	})
}

func TestWantsTor(t *testing.T) {
	cases := []struct {
		prof, country, custom string
		want                  bool
	}{
		{"hybrid_eu", "", "", true},
		{"tor_eu", "", "", true},
		{"warp_fast", "", "", false},
		{"warp_fast", "de", "", true},
		{"custom", "de", "vless://x", false},
	}
	for _, c := range cases {
		cfg := config.DefaultConfig()
		cfg.EngineProfile, cfg.TorExitCountry, cfg.CustomServer = c.prof, c.country, c.custom
		if got := wantsTor(cfg); got != c.want {
			t.Errorf("wantsTor(%s, %q) = %v, want %v", c.prof, c.country, got, c.want)
		}
	}
}
