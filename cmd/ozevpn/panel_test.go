package main

import (
	"errors"
	"net"
	"path/filepath"
	"testing"

	"ozevpn/internal/config"
)

func TestMainWindowChoosesThePanel(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	for _, c := range []struct {
		name          string
		setup, update bool
		nativeErr     error
		ui            string // "", "ok" or "broken"
		want          string
	}{
		{"normal", true, false, nil, "", "native"},
		{"setup wizard", false, false, nil, "", "web"},
		{"update notice", true, true, nil, "", "web"},
		{"window cannot be created", true, false, errors.New("x"), "", "native web"},
		{"window program", true, false, nil, "ok", "ui"},
		{"window program runs the wizard", false, false, nil, "ok", "ui"},
		{"window program shows updates", true, true, nil, "ok", "ui"},
		{"window program fails", true, false, nil, "broken", "ui native"},
		{"window program fails before setup", false, false, nil, "broken", "ui web"},
		{"window program fails on an update", true, true, nil, "broken", "ui web"},
	} {
		t.Run(c.name, func(t *testing.T) {
			store, err := config.NewStore(filepath.Join(t.TempDir(), "config.json"))
			if err != nil {
				t.Fatal(err)
			}
			if err := store.Update(func(cfg *config.Config) { cfg.SetupCompleted = c.setup }); err != nil {
				t.Fatal(err)
			}
			got := ""
			w := &mainWindow{store: store, addr: ln.Addr().String(),
				native: func() error {
					if got != "" {
						got += " "
					}
					got += "native"
					return c.nativeErr
				},
				web: func() {
					if got != "" {
						got += " "
					}
					got += "web"
				},
			}
			if c.ui != "" {
				w.ui = func() error {
					got += "ui"
					if c.ui == "broken" {
						return errors.New("x")
					}
					return nil
				}
			}
			w.updateNews.Store(c.update)
			w.openFromNotice()
			if got != c.want {
				t.Fatalf("opened %q, want %q", got, c.want)
			}
		})
	}
}
