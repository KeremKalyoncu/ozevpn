package main

import (
	"log/slog"

	"ozevpn/internal/config"
)

// hintStillRunning says, the first time the panel window is closed, that OzeVPN stays in the
// tray. It is marked as shown only if the notice could be delivered.
func hintStillRunning(store *config.Store, notify func(title, text string) bool) {
	cfg := store.Get()
	if cfg.TrayHintShown {
		return
	}
	title, text := "OzeVPN çalışmaya devam ediyor", "Tamamen kapatmak için tepsi simgesine sağ tıklayıp Çıkış'ı seç."
	if cfg.Language == "en" {
		title, text = "OzeVPN is still running", "To close it completely, right-click the tray icon and choose Quit."
	}
	if !notify(title, text) {
		return
	}
	if err := store.Update(func(c *config.Config) { c.TrayHintShown = true }); err != nil {
		slog.Warn("tray_hint_save_failed", "error", err.Error())
	}
}

// notifier shows notices on OzeVPN's own card and falls back to the Windows notification.
func notifier(card, balloon func(title, text string) bool) func(title, text string) bool {
	return func(title, text string) bool {
		return card(title, text) || balloon(title, text)
	}
}
