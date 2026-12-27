package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNotificationSettingsDefaultToOn(t *testing.T) {
	for name, c := range map[string]struct {
		file        string
		sound, mute bool
	}{
		"no file":        {"", true, true},
		"older settings": {`{"mode":"global_unrestricted"}`, true, true},
		"turned off":     {`{"notify_sound":false,"notify_mute_fullscreen":false}`, false, false},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "ozevpn.json")
			if c.file != "" {
				if err := os.WriteFile(path, []byte(c.file), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			store, err := NewStore(path)
			if err != nil {
				t.Fatal(err)
			}
			if got := store.Get(); got.NotifySound != c.sound || got.NotifyMuteFullscreen != c.mute {
				t.Errorf("sound %v, mute %v", got.NotifySound, got.NotifyMuteFullscreen)
			}
		})
	}
}
