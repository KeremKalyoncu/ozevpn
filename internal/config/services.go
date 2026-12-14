package config

import "fmt"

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

// Services returns a copy of the service catalog, in rule order.
func Services() []Service {
	out := make([]Service, len(builtinServices))
	copy(out, builtinServices)
	return out
}

// ServiceByID returns the catalog entry with that id.
func ServiceByID(id string) (Service, bool) {
	for _, s := range builtinServices {
		if s.ID == id {
			return s, true
		}
	}
	return Service{}, false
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
