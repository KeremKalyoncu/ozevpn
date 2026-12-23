package config

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"
)

// Route is where a service's traffic leaves the machine. RouteAuto leaves it to the connection mode.
type Route string

const (
	RouteAuto   Route = ""
	RouteDirect Route = "direct" // local line, untouched (Turkish IP)
	RouteDPI    Route = "dpi"    // local line with the TLS ClientHello fragmented (Turkish IP, past SNI blocks)
	RouteTunnel Route = "tunnel" // the fast UDP-capable tunnel (WARP, or the custom server)
	RouteEurope Route = "europe" // web (TCP) through Tor's European or chosen-country exit
)

// Service is a known app whose traffic the user can pin to one route. Processes match the
// desktop app in TUN mode; Domains match it anywhere, including in a browser.
type Service struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Processes []string `json:"processes,omitempty"`
	Domains   []string `json:"domains,omitempty"`
	Routes    []Route  `json:"routes"` // choices that work for it, besides automatic
	// Suggested is the route that usually works best for it in Turkey ("" = none); the app
	// suggests it when the service starts on automatic, it never applies it unasked.
	Suggested Route `json:"suggested,omitempty"`
	// BlockedIn lists the countries (ISO 3166 alpha-2) whose courts had blocked access to the
	// service when this catalog was written. The panel shows it; routing does not depend on it.
	BlockedIn []string `json:"blocked_in,omitempty"`
}

// builtinServices is ordered from specific to generic: the engine emits rules in this order, so
// Discord opened in Chrome follows the Discord choice, not the browsers' one.
var builtinServices = []Service{
	{
		ID:        "discord",
		Name:      "Discord",
		Processes: []string{"Discord.exe", "DiscordPTB.exe", "DiscordCanary.exe"},
		Domains:   []string{"discord.com", "discord.gg", "discordapp.com", "discordapp.net", "discord.media", "discordcdn.com"},
		// Tor breaks voice and gets accounts flagged, so no Europe choice.
		Routes:    []Route{RouteDirect, RouteDPI, RouteTunnel},
		Suggested: RouteDPI, // the block is DNS+SNI, which DPI tricks pass at full speed
		BlockedIn: []string{"TR"},
	},
	{
		ID:        "roblox",
		Name:      "Roblox",
		Processes: []string{"RobloxPlayerBeta.exe", "RobloxPlayerLauncher.exe", "RobloxStudioBeta.exe"},
		Domains:   []string{"roblox.com", "rbxcdn.com", "rbx.com", "robloxlabs.com"},
		Routes:    []Route{RouteDirect, RouteDPI, RouteTunnel},
		Suggested: RouteTunnel, // games need a European exit: Turkish IPs are geo-blocked in-game
	},
	{
		ID:        "telegram",
		Name:      "Telegram",
		Processes: []string{"Telegram.exe"},
		Domains:   []string{"telegram.org", "t.me", "telegram.me", "telesco.pe"},
		// MTProto is not TLS, so fragmenting it gains nothing: no DPI choice.
		Routes: []Route{RouteDirect, RouteTunnel},
	},
	{
		ID:      "x",
		Name:    "X (Twitter)",
		Domains: []string{"x.com", "twitter.com", "twimg.com", "t.co"},
		// Throttled by SNI during unrest; fragmentation lifts that without leaving the line.
		Routes: []Route{RouteDirect, RouteDPI, RouteTunnel, RouteEurope},
	},
	{
		ID:      "instagram",
		Name:    "Instagram",
		Domains: []string{"instagram.com", "cdninstagram.com"},
		Routes:  []Route{RouteDirect, RouteDPI, RouteTunnel, RouteEurope},
	},
	{
		ID:      "youtube",
		Name:    "YouTube",
		Domains: []string{"youtube.com", "googlevideo.com", "ytimg.com", "youtu.be", "youtube-nocookie.com"},
		// Video over Tor stalls, so no Europe choice.
		Routes: []Route{RouteDirect, RouteDPI, RouteTunnel},
	},
	{
		ID:      "twitch",
		Name:    "Twitch",
		Domains: []string{"twitch.tv", "ttvnw.net", "jtvnw.net"},
		Routes:  []Route{RouteDirect, RouteTunnel},
	},
	{
		ID:        "wattpad",
		Name:      "Wattpad",
		Domains:   []string{"wattpad.com"},
		Routes:    []Route{RouteDirect, RouteDPI, RouteTunnel, RouteEurope},
		Suggested: RouteDPI, // same court-order DNS+SNI block as Discord
		BlockedIn: []string{"TR"},
	},
	{
		ID:        "spotify",
		Name:      "Spotify",
		Processes: []string{"Spotify.exe"},
		Domains:   []string{"spotify.com", "scdn.co", "spotifycdn.com", "spoti.fi"},
		Routes:    []Route{RouteDirect, RouteTunnel},
	},
	{
		ID:   "riot",
		Name: "Riot (LoL, Valorant)",
		// The match itself runs in "League of Legends.exe"; names as in Riot's firewall article:
		// https://support.riotgames.com/en-us/riot/security/configure-your-firewall
		Processes: []string{"RiotClientServices.exe", "LeagueClient.exe", "LeagueClientUx.exe", "League of Legends.exe", "VALORANT-Win64-Shipping.exe"},
		Domains:   []string{"riotgames.com", "riotcdn.net", "leagueoflegends.com", "playvalorant.com"},
		Routes:    []Route{RouteDirect, RouteTunnel},
	},
	{
		ID:        "epic",
		Name:      "Epic Games",
		Processes: []string{"EpicGamesLauncher.exe", "FortniteClient-Win64-Shipping.exe"},
		Domains:   []string{"epicgames.com", "epicgames.dev", "unrealengine.com"},
		Routes:    []Route{RouteDirect, RouteTunnel},
	},
	{
		ID:        "steam",
		Name:      "Steam",
		Processes: []string{"steam.exe", "steamwebhelper.exe"},
		Domains:   []string{"steampowered.com", "steamcommunity.com", "steamserver.net", "steamcontent.com", "steamstatic.com"},
		Routes:    []Route{RouteDirect, RouteTunnel},
	},
	{
		ID:        "browsers",
		Name:      "Web tarayıcıları",
		Processes: []string{"chrome.exe", "msedge.exe", "firefox.exe", "brave.exe", "opera.exe", "vivaldi.exe", "zen.exe"},
		// Fragmenting every site a browser opens breaks some servers, so no DPI choice here.
		Routes: []Route{RouteDirect, RouteTunnel, RouteEurope},
	},
}

// BuiltinCatalogVersion is the version of builtinServices, as yyyymmddNN. A downloaded catalog
// replaces the built-in one only when its version is higher. Raise it when builtinServices changes.
const BuiltinCatalogVersion int64 = 2026122301

// Catalog is a versioned service list, the form a signed remote catalog arrives in.
type Catalog struct {
	Version  int64     `json:"version"`
	Services []Service `json:"services"`
}

var (
	catalogMu sync.RWMutex
	active    = Catalog{Version: BuiltinCatalogVersion, Services: builtinServices}
)

// Services returns a copy of the active service catalog, in rule order.
func Services() []Service {
	catalogMu.RLock()
	defer catalogMu.RUnlock()
	return slices.Clone(active.Services)
}

// CatalogVersion returns the version of the active catalog.
func CatalogVersion() int64 {
	catalogMu.RLock()
	defer catalogMu.RUnlock()
	return active.Version
}

// ServiceByID returns the catalog entry with that id.
func ServiceByID(id string) (Service, bool) {
	catalogMu.RLock()
	defer catalogMu.RUnlock()
	for _, s := range active.Services {
		if s.ID == id {
			return s, true
		}
	}
	return Service{}, false
}

// ApplyCatalog makes c the active catalog when it is valid and newer than the active one. It
// reports whether c was applied; an older or equal version is not an error, so a stale download
// or cache simply keeps what runs now.
func ApplyCatalog(c Catalog) (bool, error) {
	if err := ValidateCatalog(c); err != nil {
		return false, err
	}
	catalogMu.Lock()
	defer catalogMu.Unlock()
	if c.Version <= active.Version {
		return false, nil
	}
	active = Catalog{Version: c.Version, Services: slices.Clone(c.Services)}
	return true, nil
}

var (
	serviceIDRe = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)
	countryRe   = regexp.MustCompile(`^[A-Z]{2}$`)
)

// Limits for a catalog; a signed one is trusted, but a slip must not make every rule huge.
const (
	maxCatalogServices  = 200
	maxServiceProcesses = 50
	maxServiceDomains   = 300
)

// ValidateCatalog checks a catalog the way the engine relies on it: unique ids, routes the engine
// knows, a suggestion the service offers, clean process and domain names, and no domain claimed
// by two services (it would silently follow whichever comes first).
func ValidateCatalog(c Catalog) error {
	if c.Version <= 0 {
		return fmt.Errorf("katalog sürümü geçersiz: %d", c.Version)
	}
	if len(c.Services) == 0 || len(c.Services) > maxCatalogServices {
		return fmt.Errorf("katalogda %d servis var (1-%d olmalı)", len(c.Services), maxCatalogServices)
	}
	ids := map[string]bool{}
	domainOwner := map[string]string{}
	for _, s := range c.Services {
		if !serviceIDRe.MatchString(s.ID) || ids[s.ID] {
			return fmt.Errorf("geçersiz ya da tekrar eden servis kimliği: %q", s.ID)
		}
		ids[s.ID] = true
		if s.Name == "" || utf8.RuneCountInString(s.Name) > 64 {
			return fmt.Errorf("%s: servis adı boş ya da çok uzun", s.ID)
		}
		if len(s.Routes) == 0 {
			return fmt.Errorf("%s: yol seçeneği yok", s.ID)
		}
		for i, r := range s.Routes {
			if !knownRoute(r) || slices.Contains(s.Routes[:i], r) {
				return fmt.Errorf("%s: geçersiz ya da tekrar eden yol %q", s.ID, r)
			}
		}
		if s.Suggested != RouteAuto && !slices.Contains(s.Routes, s.Suggested) {
			return fmt.Errorf("%s: önerilen yol %q seçenekler arasında yok", s.ID, s.Suggested)
		}
		if len(s.Processes) > maxServiceProcesses || len(s.Domains) > maxServiceDomains {
			return fmt.Errorf("%s: çok fazla süreç ya da alan adı", s.ID)
		}
		for _, p := range s.Processes {
			if !validCatalogProcess(p) {
				return fmt.Errorf("%s: geçersiz süreç adı %q", s.ID, p)
			}
		}
		for _, d := range s.Domains {
			if d == "" || CleanDomain(d) != d {
				return fmt.Errorf("%s: alan adı temiz biçimde değil: %q", s.ID, d)
			}
			if owner, dup := domainOwner[d]; dup {
				return fmt.Errorf("%q alan adı hem %s hem %s içinde", d, owner, s.ID)
			}
			domainOwner[d] = s.ID
		}
		for _, cc := range s.BlockedIn {
			if !countryRe.MatchString(cc) {
				return fmt.Errorf("%s: blocked_in %q ISO ülke kodu değil", s.ID, cc)
			}
		}
	}
	return nil
}

// validCatalogProcess is CleanAppName plus single inner spaces, which real game executables have.
// Names typed by the user stay under the stricter rule.
func validCatalogProcess(p string) bool {
	for _, word := range strings.Split(p, " ") {
		if word == "" {
			return false
		}
	}
	return CleanAppName(strings.ReplaceAll(p, " ", "")) != ""
}

func knownRoute(r Route) bool {
	switch r {
	case RouteDirect, RouteDPI, RouteTunnel, RouteEurope:
		return true
	}
	return false
}

// PruneServiceRoutes drops pinned routes the active catalog no longer offers (a service removed
// from it, or a route taken off a service), so a saved config keeps validating after an update.
func PruneServiceRoutes(in map[string]Route) map[string]Route {
	out := map[string]Route{}
	for id, r := range in {
		if svc, ok := ServiceByID(id); ok && slices.Contains(svc.Routes, r) {
			out[id] = r
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// ServiceRoute returns the route pinned for a service, RouteAuto when none is.
func (c Config) ServiceRoute(id string) Route {
	return c.ServiceRoutes[id]
}

// UsesRoute reports whether any service is pinned to r.
func (c Config) UsesRoute(r Route) bool {
	for _, v := range c.ServiceRoutes {
		if v == r {
			return true
		}
	}
	return false
}

func validateServiceRoutes(routes map[string]Route) error {
	for id, r := range routes {
		svc, ok := ServiceByID(id)
		if !ok {
			return fmt.Errorf("bilinmeyen servis: %q", id)
		}
		if r == RouteAuto {
			continue
		}
		allowed := false
		for _, a := range svc.Routes {
			allowed = allowed || a == r
		}
		if !allowed {
			return fmt.Errorf("%s için geçersiz yol: %q", svc.Name, r)
		}
	}
	return nil
}

// CleanServiceRoutes drops automatic entries, so the stored map lists only pinned services.
func CleanServiceRoutes(in map[string]Route) map[string]Route {
	out := map[string]Route{}
	for id, r := range in {
		if r != RouteAuto {
			out[id] = r
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
