package appwatch

import (
	"path/filepath"

	"ozevpn/internal/config"
)

// installMarks are files or folders that exist when an app of the catalog is installed, as an
// environment variable and the path below it.
var installMarks = map[string][][2]string{
	"discord": {{"LOCALAPPDATA", `Discord\Update.exe`}, {"LOCALAPPDATA", `DiscordPTB\Update.exe`}, {"LOCALAPPDATA", `DiscordCanary\Update.exe`}},
	"roblox":  {{"LOCALAPPDATA", `Roblox\Versions`}, {"ProgramFiles(x86)", `Roblox\Versions`}},
	"telegram": {
		{"APPDATA", `Telegram Desktop\Telegram.exe`},
	},
	"spotify": {{"APPDATA", `Spotify\Spotify.exe`}, {"LOCALAPPDATA", `Microsoft\WindowsApps\Spotify.exe`}},
	"riot":    {{"ProgramData", `Riot Games`}},
	"epic":    {{"ProgramFiles(x86)", `Epic Games\Launcher`}, {"ProgramFiles", `Epic Games\Launcher`}},
	"steam":   {{"ProgramFiles(x86)", `Steam\steam.exe`}, {"ProgramFiles", `Steam\steam.exe`}},
}

// Installed lists the catalog apps found on this computer. It returns catalog ids and nothing
// else: no paths or program names leave this function.
func Installed(services []config.Service, getenv func(string) string, exists func(string) bool,
	running func([]string) map[string]bool) []string {
	open := RunningServices(services, running)
	ids := []string{}
	for _, s := range services {
		// Every supported Windows has a browser.
		found := s.ID == "browsers" || open[s.ID]
		for _, mark := range installMarks[s.ID] {
			if found {
				break
			}
			if base := getenv(mark[0]); base != "" {
				found = exists(filepath.Join(base, mark[1]))
			}
		}
		if found {
			ids = append(ids, s.ID)
		}
	}
	return ids
}
