package panel

import (
	"errors"
	"fmt"
	"strings"

	"ozevpn/internal/config"
)

type texts struct {
	code string

	connect, disconnect, measure, more string // & marks the keyboard mnemonic

	connected, connecting, off, noAPI     string
	ready, connectingSub, noAPISub        string
	exit, scope, traffic, latency         string
	noLatency, measuring, noExit          string
	wholeSystem, browserOnly, picked, dpi string
	fullSub, smartSub, browserSub         string
	pickedSub, dpiSub                     string
	services, servicesMeta, hint          string
	openNow, open, suggested              string
	blocked, blockedIn                    string
	failed, browsers, browsersDirect      string

	routes, short, notes map[config.Route]string
}

var langs = map[string]texts{
	"tr": {
		code:    "tr",
		connect: "&Bağlan", disconnect: "Bağlantıyı &kes", measure: "&Ölç", more: "&Diğer ayarlar",
		connected: "Bağlı", connecting: "Bağlanıyor…", off: "Bağlı değil", noAPI: "Uygulamaya ulaşılamıyor",
		ready: "Hazır. Bağlanmak için vaşağa tıkla.", connectingSub: "Güvenli bağlantı kuruluyor…", noAPISub: "Yeniden deneniyor…",
		exit: "Çıkış", scope: "Kapsam", traffic: "Canlı trafik", latency: "Web gecikmesi",
		noLatency: "Ölçülmedi", measuring: "Ölçülüyor…", noExit: "—",
		wholeSystem: "Tüm sistem", browserOnly: "Tarayıcı", picked: "Seçili siteler", dpi: "Türk IP · Tam hız",
		fullSub: "Trafiğin şifreli tünelden geçiyor (e-Devlet ve TR bankalar direkt)", smartSub: "Trafiğin şifreli tünelden geçiyor (TR siteleri direkt)",
		browserSub: "Tarayıcı trafiğin şifreli tünelden geçiyor", pickedSub: "Seçtiğin siteler şifreli tünelden geçiyor",
		dpiSub:   "Trafik tünele girmiyor; engelli siteler DPI kırıcıyla açılıyor",
		services: "Servis yolları", servicesMeta: "Her uygulama kendi yolundan",
		hint:    "Seçtiğin yol bağlantı modunun önüne geçer; bankalar ve e-Devlet yine direkt kalır. Değişiklik bağlıyken anında uygulanır.",
		openNow: "Şu an açık: %s", open: "açık", blocked: "Engelli", blockedIn: "Türkiye'de engelli", suggested: "(önerilen)",
		failed: "İşlem tamamlanamadı", browsers: "Web tarayıcıları",
		browsersDirect: "Tarayıcılar tünele girmez; engelli siteler açılmaz. Avrupa'ya aldığın sitelerin de önüne geçer; kendi yolu olan servisler o yolda kalır.",
		routes:         map[config.Route]string{config.RouteAuto: "Otomatik (moda göre)", config.RouteDirect: "Direkt · Türk IP", config.RouteDPI: "DPI kırıcı · Türk IP", config.RouteTunnel: "Hızlı tünel (WARP)", config.RouteEurope: "Avrupa (Tor, web)"},
		short:          map[config.Route]string{config.RouteAuto: "Otomatik", config.RouteDirect: "Direkt", config.RouteDPI: "DPI kırıcı", config.RouteTunnel: "Tünel", config.RouteEurope: "Avrupa"},
		notes: map[config.Route]string{
			config.RouteAuto:   "Bağlantı modunun kurallarını izler.",
			config.RouteDirect: "Tünele girmez; Türk IP ve tam hat hızı. Engelliyse açılmaz.",
			config.RouteDPI:    "Engel DPI kırıcıyla aşılır, Türk IP kalır; ses ve oyun (UDP) hızlı tünelden gider.",
			config.RouteTunnel: "Hızlı tünelden, Avrupa üzerinden çıkar (ses ve oyun dahil).",
			config.RouteEurope: "Web, Tor'un Avrupa çıkışından gider: yavaş ama Avrupa IP'si. Tor yoksa hızlı tünele düşer.",
		},
	},
	"en": {
		code:    "en",
		connect: "&Connect", disconnect: "&Disconnect", measure: "Meas&ure", more: "&More settings",
		connected: "Connected", connecting: "Connecting…", off: "Not connected", noAPI: "The app cannot be reached",
		ready: "Ready. Click the lynx to connect.", connectingSub: "Establishing a secure connection…", noAPISub: "Trying again…",
		exit: "Exit", scope: "Scope", traffic: "Live traffic", latency: "Web latency",
		noLatency: "Not measured", measuring: "Measuring…", noExit: "—",
		wholeSystem: "Full system", browserOnly: "Browser", picked: "Selected sites", dpi: "Local IP · Fast",
		fullSub: "Traffic uses the encrypted tunnel (Turkish gov and banks go direct)", smartSub: "Traffic uses the encrypted tunnel (Turkish sites go direct)",
		browserSub: "Browser traffic passes through the encrypted tunnel", pickedSub: "Only selected sites pass through the encrypted tunnel",
		dpiSub:   "Traffic stays off the tunnel; blocked sites open via DPI bypass",
		services: "Per-service routes", servicesMeta: "Each app its own way",
		hint:    "Your choice overrides the connection mode; banks and e-government still go direct. Changes apply instantly while connected.",
		openNow: "Open now: %s", open: "open", blocked: "Blocked", blockedIn: "blocked in Turkey", suggested: "(suggested)",
		failed: "The action could not be completed", browsers: "Web browsers",
		browsersDirect: "Browsers stay off the tunnel; blocked sites will not open. This also overrides the sites you moved to Europe; services with their own route keep it.",
		routes:         map[config.Route]string{config.RouteAuto: "Automatic (follows mode)", config.RouteDirect: "Direct · local IP", config.RouteDPI: "DPI bypass · local IP", config.RouteTunnel: "Fast tunnel (WARP)", config.RouteEurope: "Europe (Tor, web)"},
		short:          map[config.Route]string{config.RouteAuto: "Automatic", config.RouteDirect: "Direct", config.RouteDPI: "DPI bypass", config.RouteTunnel: "Tunnel", config.RouteEurope: "Europe"},
		notes: map[config.Route]string{
			config.RouteAuto:   "Follows the connection mode's rules.",
			config.RouteDirect: "Stays off the tunnel: local IP and full line speed. Will not open if blocked.",
			config.RouteDPI:    "Blocks are bypassed with DPI tricks, keeping your local IP; voice and games (UDP) use the fast tunnel.",
			config.RouteTunnel: "Leaves through the fast tunnel via Europe (voice and games included).",
			config.RouteEurope: "Web leaves through Tor's European exit: slower, but a European IP. Falls back to the fast tunnel without Tor.",
		},
	},
}

// textsFor returns Turkish for an unknown language, as the web panel does.
func textsFor(lang string) texts {
	if t, ok := langs[lang]; ok {
		return t
	}
	return langs["tr"]
}

func (t texts) serviceName(s config.Service) string {
	if s.ID == "browsers" {
		return t.browsers
	}
	return s.Name
}

func (t texts) failure(err error) string {
	var api apiError
	switch {
	case err == nil:
		return ""
	case errors.As(err, &api):
		return api.Error()
	}
	return t.failed
}

func duration(sec int64) string {
	if sec >= 3600 {
		return fmt.Sprintf("%02d:%02d:%02d", sec/3600, sec/60%60, sec%60)
	}
	return fmt.Sprintf("%02d:%02d", sec/60, sec%60)
}

func size(bytes int64) string {
	switch b := float64(bytes); {
	case bytes < 1<<10:
		return fmt.Sprintf("%d B", bytes)
	case bytes < 1<<20:
		return fmt.Sprintf("%.1f KB", b/(1<<10))
	case bytes < 1<<30:
		return fmt.Sprintf("%.1f MB", b/(1<<20))
	default:
		return fmt.Sprintf("%.2f GB", b/(1<<30))
	}
}

// entry is one line of a service's list.
func (t texts) entry(s config.Service, r config.Route) string {
	if r != config.RouteAuto && r == s.Suggested {
		return t.routes[r] + " " + t.suggested
	}
	return t.routes[r]
}

// plain is a button text without its mnemonic mark.
func plain(s string) string { return strings.ReplaceAll(s, "&", "") }
