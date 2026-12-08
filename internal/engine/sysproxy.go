package engine

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"ozevpn/internal/procutil"
	"ozevpn/internal/winapi"
)

var (
	reRedactedKV    = regexp.MustCompile(`(?i)("?(?:private_key|pre_shared_key|password|uuid|secret|token)"?\s*[:=]\s*"?)([^",\s\r\n}]+)`)
	reRedactedWGKey = regexp.MustCompile(`[A-Za-z0-9+/]{42,43}=`)
)

// RedactSecrets masks private keys, UUIDs, passwords, and WireGuard keys before returning
// child process logs or error messages to the UI/audit logs.
func RedactSecrets(s string) string {
	if s == "" {
		return ""
	}
	s = reRedactedKV.ReplaceAllString(s, `${1}[REDACTED]`)
	s = reRedactedWGKey.ReplaceAllString(s, `[REDACTED_KEY]`)
	return s
}

var allowedCustomJSONTypes = map[string]bool{
	"vless":       true,
	"wireguard":   true,
	"trojan":      true,
	"hysteria2":   true,
	"tuic":        true,
	"shadowsocks": true,
}

func validateCustomJSONOutbound(obj map[string]any) error {
	typ, _ := obj["type"].(string)
	typ = strings.ToLower(strings.TrimSpace(typ))
	if !allowedCustomJSONTypes[typ] {
		return fmt.Errorf("güvenlik politikası: özel JSON outbound tipi '%s' izinli değil (izinli: vless, wireguard, trojan, hysteria2, tuic, shadowsocks)", typ)
	}
	if tlsMap, ok := obj["tls"].(map[string]any); ok {
		if ins, _ := tlsMap["insecure"].(bool); ins {
			return fmt.Errorf("güvenlik politikası: tls.insecure=true (sertifika doğrulamasını atlama) yasaktır")
		}
	}
	return nil
}

func isLoopbackHostname(h string) bool {
	h = strings.ToLower(strings.Trim(strings.TrimSpace(h), "[]"))
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

// IsAdmin reports whether this process runs elevated (full administrator token) on Windows.
func IsAdmin() bool {
	if runtime.GOOS != "windows" {
		return false
	}
	return winapi.IsElevated()
}

func runHidden(name string, args ...string) *exec.Cmd {
	bin := name
	if runtime.GOOS == "windows" && !strings.ContainsAny(name, `\/`) {
		if !strings.HasSuffix(strings.ToLower(name), ".exe") {
			bin = procutil.System32(name + ".exe")
		} else {
			bin = procutil.System32(name)
		}
	}
	cmd := exec.Command(bin, args...)
	procutil.HideWindow(cmd)
	return cmd
}

const internetSettingsKey = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`

// EnableSystemProxy configures Windows WinINET HTTP/HTTPS proxy to 127.0.0.1:<port>
// with local LAN bypasses, and tells running apps about the change right away.
func EnableSystemProxy(port int) error {
	if runtime.GOOS != "windows" {
		return nil
	}
	if err := winapi.SetString(winapi.CurrentUser, internetSettingsKey, "ProxyServer", fmt.Sprintf("127.0.0.1:%d", port)); err != nil {
		return err
	}
	if err := winapi.SetString(winapi.CurrentUser, internetSettingsKey, "ProxyOverride", "localhost;127.*;10.*;172.16.*;192.168.*;<local>"); err != nil {
		return err
	}
	if err := winapi.SetDWORD(winapi.CurrentUser, internetSettingsKey, "ProxyEnable", 1); err != nil {
		return err
	}
	_ = winapi.DeleteValue(winapi.CurrentUser, internetSettingsKey, "AutoConfigURL")
	winapi.InternetSettingsChanged()
	return nil
}

// FlushDNSCache clears the Windows OS DNS resolver cache on tunnel state transitions
// to prevent stale ISP DNS records from leaking or breaking split-DNS policies.
func FlushDNSCache() {
	if runtime.GOOS != "windows" {
		return
	}
	winapi.FlushDNS()
}

// DisableSystemProxy restores Windows WinINET proxy settings to direct.
func DisableSystemProxy() error {
	if runtime.GOOS != "windows" {
		return nil
	}
	_ = winapi.SetDWORD(winapi.CurrentUser, internetSettingsKey, "ProxyEnable", 0)
	_ = winapi.DeleteValue(winapi.CurrentUser, internetSettingsKey, "AutoConfigURL")
	winapi.InternetSettingsChanged()
	return nil
}

// IsSystemProxyPointingTo checks if Windows ProxyEnable=1 and ProxyServer targets our local port.
func IsSystemProxyPointingTo(port int) bool {
	if runtime.GOOS != "windows" {
		return false
	}
	if v, ok := winapi.DWORD(winapi.CurrentUser, internetSettingsKey, "ProxyEnable"); !ok || v != 1 {
		return false
	}
	srv, ok := winapi.String(winapi.CurrentUser, internetSettingsKey, "ProxyServer")
	return ok && strings.Contains(srv, fmt.Sprintf("127.0.0.1:%d", port))
}

// RelaunchAsAdmin triggers a Windows UAC elevation prompt to restart ozevpn.exe with TUN privileges.
// Passes -no-browser -takeover so the elevated process waits for the old process to release the port
// and seamlessly takes over the existing UI window without spawning a duplicate browser window.
// Optional allowlisted extra flags (e.g. "-install-admin-task", "-autoconnect") may also be forwarded.
func RelaunchAsAdmin(listenAddr string, extraArgs ...string) error {
	if runtime.GOOS != "windows" {
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	args := []string{"-no-browser", "-takeover"}
	if addr := strings.TrimSpace(listenAddr); addr != "" {
		args = append(args, "-addr", addr)
	}
	for _, a := range extraArgs {
		switch a {
		case "-install-admin-task", "-autoconnect":
			args = append(args, a)
		}
	}
	return winapi.RunAsAdmin(exe, args)
}

// runtimeChildPattern matches only the binaries OzeVPN extracts from its embedded runtime
// (<root>\runtime\<12 hex>\bin\...), wherever the app is installed. It is also used as a
// PowerShell -match pattern for firewall rules (fwrules.go).
const runtimeChildPattern = `\\runtime\\[0-9a-f]{12}\\bin\\(sing-box\.exe|tor\\tor\\tor\.exe|tor\\tor\\pluggable_transports\\lyrebird\.exe)$`

var runtimeChildRe = regexp.MustCompile(`(?i)` + runtimeChildPattern)

// killRuntimeProcesses ends sing-box/Tor/lyrebird processes of this Windows session for which
// match returns true. Another signed-in user's OzeVPN (fast user switching) is left alone.
func killRuntimeProcesses(match func(path string) bool) {
	if runtime.GOOS != "windows" {
		return
	}
	session := winapi.CurrentSession()
	for _, p := range winapi.ProcessesNamed("sing-box.exe", "tor.exe", "lyrebird.exe") {
		if p.Path != "" && p.Session == session && p.PID != uint32(os.Getpid()) && match(p.Path) {
			_ = winapi.Terminate(p.PID)
		}
	}
}

// KillProcessByExactPath terminates only stale child processes whose executable path
// matches exactExePath (never touches unrelated user processes).
func KillProcessByExactPath(exactExePath string) {
	if strings.TrimSpace(exactExePath) == "" {
		return
	}
	killRuntimeProcesses(func(p string) bool { return strings.EqualFold(p, exactExePath) })
}

// KillRuntimeOrphans terminates sing-box/Tor processes started from any OzeVPN runtime
// directory (left behind by an instance that did not exit normally; with the job object in
// place this is only a fallback). Used at startup and by the installer paths (-quit, -uninstall).
func KillRuntimeOrphans() {
	killRuntimeProcesses(runtimeChildRe.MatchString)
}

func runPS(script string) error {
	cmd := exec.Command(procutil.PowerShell(), "-NoProfile", "-NonInteractive", "-Command", script)
	procutil.HideWindow(cmd)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

func parseSecurePortAndSNI(u *url.URL, host string, defaultPort int) (int, url.Values, string, error) {
	port := defaultPort
	if u.Port() != "" {
		p, err := strconv.Atoi(u.Port())
		if err != nil || p < 1 || p > 65535 {
			return 0, nil, "", fmt.Errorf("geçersiz port: %s", u.Port())
		}
		port = p
	}
	q := u.Query()
	if q.Get("allowInsecure") == "1" || strings.EqualFold(q.Get("insecure"), "1") || strings.EqualFold(q.Get("insecure"), "true") {
		return 0, nil, "", fmt.Errorf("güvenlik politikası: TLS sertifika doğrulamasını kapatan insecure/allowInsecure parametresi reddedildi")
	}
	sni := strings.TrimSpace(q.Get("sni"))
	if sni == "" {
		sni = host
	}
	return port, q, sni, nil
}

// ParseCustomOutbound converts a user-provided vless://, hysteria2://, tuic://, local socks5://,
// WireGuard .conf, or raw sing-box JSON outbound into a sing-box outbound map.
func ParseCustomOutbound(rawURI string) (map[string]any, error) {
	rawURI = strings.TrimSpace(rawURI)
	if rawURI == "" {
		return nil, fmt.Errorf("sunucu linki boş")
	}
	// Check multi-line WireGuard .conf and raw JSON BEFORE url.Parse (newlines fail url.Parse)
	if strings.Contains(rawURI, "[Interface]") && strings.Contains(rawURI, "[Peer]") {
		return parseWireGuardConf(rawURI)
	}
	if strings.HasPrefix(rawURI, "{") {
		var obj map[string]any
		if err := json.Unmarshal([]byte(rawURI), &obj); err == nil && obj["type"] != nil {
			if err := validateCustomJSONOutbound(obj); err != nil {
				return nil, err
			}
			obj["tag"] = "custom-out"
			return obj, nil
		}
		return nil, fmt.Errorf("geçersiz sing-box JSON outbound")
	}
	u, err := url.Parse(rawURI)
	if err != nil {
		return nil, fmt.Errorf("geçersiz link: %w", err)
	}

	switch strings.ToLower(u.Scheme) {
	case "vless":
		uuid := u.User.Username()
		host := u.Hostname()
		if host == "" || uuid == "" {
			return nil, fmt.Errorf("vless linkinde sunucu adresi ve UUID zorunludur")
		}
		port, q, sni, err := parseSecurePortAndSNI(u, host, 443)
		if err != nil {
			return nil, err
		}
		sec := strings.ToLower(strings.TrimSpace(q.Get("security")))
		if sec != "tls" && sec != "reality" {
			return nil, fmt.Errorf("güvenlik politikası: şifresiz VLESS bağlantıları reddedilir (security=tls veya security=reality zorunludur)")
		}
		out := map[string]any{
			"type":        "vless",
			"tag":         "custom-out",
			"server":      host,
			"server_port": port,
			"uuid":        uuid,
		}
		if flow := q.Get("flow"); flow != "" {
			out["flow"] = flow
		}
		tlsObj := map[string]any{
			"enabled":     true,
			"insecure":    false,
			"server_name": sni,
		}
		if fp := q.Get("fp"); fp != "" {
			tlsObj["utls"] = map[string]any{
				"enabled":     true,
				"fingerprint": fp,
			}
		}
		if sec == "reality" {
			pbk := strings.TrimSpace(q.Get("pbk"))
			if pbk == "" {
				return nil, fmt.Errorf("VLESS Reality bağlantısı için pbk (public key) zorunludur")
			}
			tlsObj["reality"] = map[string]any{
				"enabled":    true,
				"public_key": pbk,
				"short_id":   q.Get("sid"),
			}
		}
		out["tls"] = tlsObj
		if t := strings.ToLower(q.Get("type")); t == "ws" {
			out["transport"] = map[string]any{
				"type": "ws",
				"path": q.Get("path"),
			}
		}
		if mux := strings.ToLower(strings.TrimSpace(q.Get("mux"))); mux == "1" || mux == "true" || mux == "h2mux" || mux == "smux" {
			proto := "h2mux"
			if mux == "smux" {
				proto = "smux"
			}
			out["multiplex"] = map[string]any{
				"enabled":         true,
				"protocol":        proto,
				"max_connections": 4,
				"min_streams":     4,
				"padding":         true,
			}
		}
		if q.Get("tfo") == "1" || strings.EqualFold(q.Get("tfo"), "true") {
			out["tcp_fast_open"] = true
		}
		return out, nil

	case "hysteria2", "hy2":
		password := u.User.Username()
		host := u.Hostname()
		if host == "" || password == "" {
			return nil, fmt.Errorf("hysteria2 linkinde sunucu adresi ve parola zorunludur")
		}
		port, q, sni, err := parseSecurePortAndSNI(u, host, 443)
		if err != nil {
			return nil, err
		}
		out := map[string]any{
			"type":        "hysteria2",
			"tag":         "custom-out",
			"server":      host,
			"server_port": port,
			"password":    password,
			"tls": map[string]any{
				"enabled":     true,
				"insecure":    false,
				"server_name": sni,
			},
		}
		if obfs := strings.ToLower(strings.TrimSpace(q.Get("obfs"))); obfs == "salamander" {
			obfsPw := strings.TrimSpace(q.Get("obfs-password"))
			if obfsPw == "" {
				return nil, fmt.Errorf("hysteria2 salamander obfs için obfs-password zorunludur")
			}
			out["obfs"] = map[string]any{
				"type":     "salamander",
				"password": obfsPw,
			}
		}
		if up, err := strconv.Atoi(strings.TrimSpace(q.Get("upmbps"))); err == nil && up > 0 && up <= 10000 {
			out["up_mbps"] = up
		}
		if dn, err := strconv.Atoi(strings.TrimSpace(q.Get("downmbps"))); err == nil && dn > 0 && dn <= 10000 {
			out["down_mbps"] = dn
		}
		return out, nil

	case "tuic":
		uuid := u.User.Username()
		pw, _ := u.User.Password()
		host := u.Hostname()
		if host == "" || uuid == "" || pw == "" {
			return nil, fmt.Errorf("tuic linkinde sunucu adresi, UUID ve parola zorunludur")
		}
		port, q, sni, err := parseSecurePortAndSNI(u, host, 443)
		if err != nil {
			return nil, err
		}
		cc := strings.ToLower(strings.TrimSpace(q.Get("congestion_control")))
		if cc != "cubic" && cc != "new_reno" {
			cc = "bbr"
		}
		tlsObj := map[string]any{
			"enabled":     true,
			"insecure":    false,
			"server_name": sni,
		}
		if alpn := strings.TrimSpace(q.Get("alpn")); alpn != "" {
			var parts []string
			for _, p := range strings.Split(alpn, ",") {
				if p = strings.TrimSpace(p); p != "" {
					parts = append(parts, p)
				}
			}
			if len(parts) > 0 {
				tlsObj["alpn"] = parts
			}
		}
		return map[string]any{
			"type":               "tuic",
			"tag":                "custom-out",
			"server":             host,
			"server_port":        port,
			"uuid":               uuid,
			"password":           pw,
			"congestion_control": cc,
			"tls":                tlsObj,
		}, nil

	case "socks", "socks5":
		host := u.Hostname()
		if host == "" {
			return nil, fmt.Errorf("socks5 linkinde sunucu adresi zorunludur")
		}
		if !isLoopbackHostname(host) {
			return nil, fmt.Errorf("güvenlik politikası: internet üzerinden şifresiz uzak SOCKS5 bağlantısı reddedilir (yalnız 127.0.0.1/localhost veya şifreli WireGuard/VLESS+TLS kullanın)")
		}
		port, err := strconv.Atoi(u.Port())
		if err != nil || port == 0 {
			port = 1080
		}
		out := map[string]any{
			"type":        "socks",
			"tag":         "custom-out",
			"server":      host,
			"server_port": port,
			"version":     "5",
		}
		if u.User != nil {
			out["username"] = u.User.Username()
			if pw, ok := u.User.Password(); ok {
				out["password"] = pw
			}
		}
		return out, nil

	default:
		// Accept standard WireGuard .conf text (e.g. ProtonVPN Free or custom VPS)
		if strings.Contains(rawURI, "[Interface]") && strings.Contains(rawURI, "[Peer]") {
			return parseWireGuardConf(rawURI)
		}
		// Also accept raw JSON outbound object (e.g. WireGuard/Hysteria2 sing-box JSON)
		if strings.HasPrefix(rawURI, "{") {
			var obj map[string]any
			if err := json.Unmarshal([]byte(rawURI), &obj); err == nil && obj["type"] != nil {
				if err := validateCustomJSONOutbound(obj); err != nil {
					return nil, err
				}
				obj["tag"] = "custom-out"
				return obj, nil
			}
		}
		return nil, fmt.Errorf("desteklenmeyen format '%s' (vless:// TLS/Reality, hysteria2://, tuic://, yerel socks5://, WireGuard .conf veya izinli sing-box JSON desteklenir)", u.Scheme)
	}
}

func parseWireGuardConf(conf string) (map[string]any, error) {
	var privKey, pubKey, psk, endpoint string
	var addrs []string
	for _, line := range strings.Split(conf, "\n") {
		l := strings.TrimSpace(line)
		if l == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, "[") {
			continue
		}
		kv := strings.SplitN(l, "=", 2)
		if len(kv) != 2 {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(kv[0]))
		v := strings.TrimSpace(kv[1])
		switch k {
		case "privatekey":
			privKey = v
		case "publickey":
			pubKey = v
		case "presharedkey":
			psk = v
		case "address":
			for _, a := range strings.Split(v, ",") {
				a = strings.TrimSpace(a)
				if a != "" {
					addrs = append(addrs, a)
				}
			}
		case "endpoint":
			endpoint = v
		}
	}
	if privKey == "" || pubKey == "" || endpoint == "" || len(addrs) == 0 {
		return nil, fmt.Errorf("WireGuard .conf içinde PrivateKey, PublicKey, Address ve Endpoint alanları gerekli")
	}
	host := endpoint
	port := 51820
	if idx := strings.LastIndex(endpoint, ":"); idx != -1 {
		host = endpoint[:idx]
		if p, err := strconv.Atoi(endpoint[idx+1:]); err == nil {
			port = p
		}
	}
	out := map[string]any{
		"type":            "wireguard",
		"tag":             "custom-out",
		"server":          host,
		"server_port":     port,
		"local_address":   addrs,
		"private_key":     privKey,
		"peer_public_key": pubKey,
		"mtu":             1280,
	}
	if psk != "" {
		out["pre_shared_key"] = psk
	}
	return out, nil
}
