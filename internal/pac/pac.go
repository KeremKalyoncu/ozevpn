package pac

import (
	"encoding/json"
	"fmt"
	"runtime"

	"ozevpn/internal/config"
	"ozevpn/internal/winapi"
)

// GeneratePAC creates a Proxy Auto-Config script that routes ONLY selected
// domains through the local WARP SOCKS5 proxy, leaving all other traffic 100% direct.
func GeneratePAC(cfg config.Config) string {
	domains := cfg.ActiveTunnelDomains()
	domainsJSON, _ := json.Marshal(domains)
	port := cfg.ProxyPort
	if port < 1024 || port > 65535 {
		port = 40000
	}

	proxyChain := fmt.Sprintf("SOCKS5 127.0.0.1:%d; SOCKS 127.0.0.1:%d; DIRECT", port, port)
	if cfg.KillSwitch {
		// Fail-closed PAC mode: never silently fall back to DIRECT if local proxy is down
		proxyChain = fmt.Sprintf("SOCKS5 127.0.0.1:%d; SOCKS 127.0.0.1:%d", port, port)
	}

	return fmt.Sprintf(`// OzeVPN Akıllı PAC Yönlendirme Dosyası
// Sadece seçili domainler şifreli tünele gider, geri kalan tüm internet %%100 direkt çıkar.
var TUNNEL_DOMAINS = %s;
var PROXY = "%s";

function FindProxyForURL(url, host) {
  host = host.toLowerCase();
  if (isPlainHostName(host) || shExpMatch(host, "*.local") ||
      isInNet(host, "127.0.0.0", "255.0.0.0") ||
      isInNet(host, "10.0.0.0", "255.0.0.0") ||
      isInNet(host, "192.168.0.0", "255.255.0.0") ||
      isInNet(host, "172.16.0.0", "255.240.0.0")) {
    return "DIRECT";
  }

  for (var i = 0; i < TUNNEL_DOMAINS.length; i++) {
    var d = TUNNEL_DOMAINS[i];
    if (host === d || dnsDomainIs(host, "." + d)) {
      return PROXY;
    }
  }
  return "DIRECT";
}
`, string(domainsJSON), proxyChain)
}

const internetSettingsKey = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`

// EnableWindowsPAC sets Windows system AutoConfigURL to point to OzeVPN's PAC endpoint.
func EnableWindowsPAC(pacURL string) error {
	if runtime.GOOS != "windows" {
		return nil
	}
	if err := winapi.SetString(winapi.CurrentUser, internetSettingsKey, "AutoConfigURL", pacURL); err != nil {
		return err
	}
	if err := winapi.SetDWORD(winapi.CurrentUser, internetSettingsKey, "ProxyEnable", 0); err != nil {
		return err
	}
	winapi.InternetSettingsChanged()
	return nil
}

// DisableWindowsPAC removes AutoConfigURL from Windows Internet Settings.
func DisableWindowsPAC() error {
	if runtime.GOOS != "windows" {
		return nil
	}
	err := winapi.DeleteValue(winapi.CurrentUser, internetSettingsKey, "AutoConfigURL")
	winapi.InternetSettingsChanged()
	return err
}
