package panel

import (
	"errors"
	"fmt"

	"ozevpn/internal/config"
)

type texts struct {
	connect, disconnect, test, more   string // & marks the keyboard mnemonic
	connected, connecting, off, noAPI string
	speed, latency, noLatency         string
	services, failed, browsers        string
	routes                            map[config.Route]string
}

var langs = map[string]texts{
	"tr": {
		connect: "&Bağlan", disconnect: "Bağlantıyı &kes", test: "&Gecikme ölç", more: "&Diğer ayarlar…",
		connected: "Bağlı", connecting: "Bağlanıyor…", off: "Bağlı değil", noAPI: "Uygulamaya ulaşılamıyor",
		speed: "İndirme %s  ·  Yükleme %s", latency: "Web gecikmesi: %d ms", noLatency: "Web gecikmesi: ölçülmedi",
		services: "Servis yolları", failed: "İşlem tamamlanamadı", browsers: "Web tarayıcıları",
		routes: map[config.Route]string{config.RouteAuto: "Otomatik (moda göre)", config.RouteDirect: "Direkt · Türk IP", config.RouteDPI: "DPI kırıcı · Türk IP", config.RouteTunnel: "Hızlı tünel (WARP)", config.RouteEurope: "Avrupa (Tor, web)"},
	},
	"en": {
		connect: "&Connect", disconnect: "&Disconnect", test: "Measure &latency", more: "&More settings…",
		connected: "Connected", connecting: "Connecting…", off: "Not connected", noAPI: "The app cannot be reached",
		speed: "Download %s  ·  Upload %s", latency: "Web latency: %d ms", noLatency: "Web latency: not measured",
		services: "Per-service routes", failed: "The action could not be completed", browsers: "Web browsers",
		routes: map[config.Route]string{config.RouteAuto: "Automatic (follows mode)", config.RouteDirect: "Direct · local IP", config.RouteDPI: "DPI bypass · local IP", config.RouteTunnel: "Fast tunnel (WARP)", config.RouteEurope: "Europe (Tor, web)"},
	},
}

func (t texts) state(s status, err error) string {
	switch {
	case err != nil:
		return t.noAPI
	case s.connected():
		return fmt.Sprintf("%s · %d:%02d:%02d", t.connected, s.Uptime/3600, s.Uptime/60%60, s.Uptime%60)
	case s.connecting():
		return t.connecting
	case s.State == "": // before the first answer
		return "…"
	}
	return t.off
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

func rate(bytesPerSec int64) string {
	if bytesPerSec >= 1_000_000 {
		return fmt.Sprintf("%.1f MB/s", float64(bytesPerSec)/1e6)
	}
	return fmt.Sprintf("%d KB/s", bytesPerSec/1000)
}
