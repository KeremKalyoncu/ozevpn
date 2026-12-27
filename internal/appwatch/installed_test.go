package appwatch

import (
	"path/filepath"
	"slices"
	"testing"

	"ozevpn/internal/config"
)

func TestInstalledReportsCatalogIDsOnly(t *testing.T) {
	env := map[string]string{"LOCALAPPDATA": `C:\u\local`, "APPDATA": `C:\u\roaming`, "ProgramFiles(x86)": `C:\pf86`}
	present := map[string]bool{
		filepath.Join(`C:\u\local`, "Discord", "Update.exe"): true,
		filepath.Join(`C:\pf86`, "Steam", "steam.exe"):       true,
	}
	exists := func(path string) bool { return present[path] }
	running := func(names []string) map[string]bool { return map[string]bool{"telegram.exe": true} }

	got := Installed(config.Services(), func(name string) string { return env[name] }, exists, running)
	// Found by a file, found because it is open, and the browser every Windows has.
	want := []string{"discord", "telegram", "steam", "browsers"}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("installed %q, want %q", got, want)
	}
}

func TestInstalledIgnoresUnsetFolders(t *testing.T) {
	probed := []string{}
	Installed(config.Services(), func(string) string { return "" },
		func(path string) bool { probed = append(probed, path); return false },
		func([]string) map[string]bool { return nil })
	// An empty variable must not turn into a path relative to the current folder.
	for _, path := range probed {
		if !filepath.IsAbs(path) {
			t.Errorf("relative path probed: %s", path)
		}
	}
}
