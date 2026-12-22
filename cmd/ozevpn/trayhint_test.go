package main

import (
	"path/filepath"
	"strings"
	"testing"

	"ozevpn/internal/config"
)

func TestHintStillRunningShowsOnce(t *testing.T) {
	store, err := config.NewStore(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	var titles []string
	delivered := false
	notify := func(title, _ string) bool { titles = append(titles, title); return delivered }

	hintStillRunning(store, notify)
	if store.Get().TrayHintShown {
		t.Fatal("an undelivered notice must not count as shown")
	}
	delivered = true
	hintStillRunning(store, notify)
	hintStillRunning(store, notify)
	if len(titles) != 2 || !store.Get().TrayHintShown {
		t.Fatalf("notices = %v, shown = %v", titles, store.Get().TrayHintShown)
	}
}

func TestHintStillRunningEnglish(t *testing.T) {
	store, err := config.NewStore(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(c *config.Config) { c.Language = "en" }); err != nil {
		t.Fatal(err)
	}
	var got string
	hintStillRunning(store, func(title, _ string) bool { got = title; return true })
	if !strings.Contains(got, "still running") {
		t.Fatalf("title = %q", got)
	}
}
