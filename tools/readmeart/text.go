package main

// route is one line of the diagram: an example app and the way it leaves.
type route struct{ app, name, note string }

type lang struct {
	code        string
	heroLine    [2]string
	heroSub     string
	routesTitle string
	routes      [5]route
}

var langs = []lang{
	{
		code:        "tr",
		heroLine:    [2]string{"Engelli servislere", "ücretsiz, açık kaynak VPN"},
		heroSub:     "Hesap yok, reklam yok, telemetri yok",
		routesTitle: "Her uygulama kendi yolundan",
		routes: [5]route{
			{"Banka, e-Devlet", "Direkt", "Tünele hiç girmez"},
			{"Discord", "DPI kırıcı", "Türk IP'n kalır, tünel yok"},
			{"Roblox", "Hızlı tünel", "WARP; oyun ve ses için UDP"},
			{"Engelli bir site", "Avrupa", "Tor ve Snowflake, yalnız web"},
			{"Seçtiğin uygulama", "Kendi sunucun", "VLESS ya da WireGuard"},
		},
	},
	{
		code:        "en",
		heroLine:    [2]string{"Free, open-source VPN", "for blocked services"},
		heroSub:     "No account, no ads, no telemetry",
		routesTitle: "Every app takes its own route",
		routes: [5]route{
			{"Banking", "Direct", "Never enters the tunnel"},
			{"Discord", "DPI bypass", "Keeps your IP, no tunnel"},
			{"Roblox", "Fast tunnel", "WARP; UDP for games and voice"},
			{"A blocked site", "Europe", "Tor and Snowflake, web only"},
			{"Any app you pick", "Your own server", "VLESS or WireGuard"},
		},
	},
}
