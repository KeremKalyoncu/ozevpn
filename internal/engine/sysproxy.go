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

// IsAdmin checks whether the current process has Administrator privileges on Windows.
func IsAdmin() bool {
	if runtime.GOOS != "windows" {
		return false
	}
	cmd := exec.Command(procutil.System32("net.exe"), "session")
	procutil.HideWindow(cmd)
	return cmd.Run() == nil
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

// EnableSystemProxy configures Windows WinINET HTTP/HTTPS proxy to 127.0.0.1:<port>
// with local LAN bypasses so browsers and proxy-aware apps work without Admin rights.
func EnableSystemProxy(port int) error {
	if runtime.GOOS != "windows" {
		return nil
	}
	regKey := `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`
	cmds := [][]string{
		{"reg", "add", regKey, "/v", "ProxyEnable", "/t", "REG_DWORD", "/d", "1", "/f"},
		{"reg", "add", regKey, "/v", "ProxyServer", "/t", "REG_SZ", "/d", fmt.Sprintf("127.0.0.1:%d", port), "/f"},
		{"reg", "add", regKey, "/v", "ProxyOverride", "/t", "REG_SZ", "/d", "localhost;127.*;10.*;172.16.*;192.168.*;<local>", "/f"},
	}
	for _, args := range cmds {
		cmd := runHidden(args[0], args[1:]...)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
		}
	}
	_ = runHidden("reg", "delete", regKey, "/v", "AutoConfigURL", "/f").Run()
	return nil
}

// FlushDNSCache clears the Windows OS DNS resolver cache on tunnel state transitions
// to prevent stale ISP DNS records from leaking or breaking split-DNS policies.
func FlushDNSCache() {
	if runtime.GOOS != "windows" {
		return
	}
	_ = runHidden("ipconfig", "/flushdns").Run()
}

// DisableSystemProxy restores Windows WinINET proxy settings to direct.
func DisableSystemProxy() error {
	if runtime.GOOS != "windows" {
		return nil
	}
	regKey := `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`
	_ = runHidden("reg", "add", regKey, "/v", "ProxyEnable", "/t", "REG_DWORD", "/d", "0", "/f").Run()
	_ = runHidden("reg", "delete", regKey, "/v", "AutoConfigURL", "/f").Run()
	return nil
}

// IsSystemProxyPointingTo checks if Windows ProxyEnable=1 and ProxyServer targets our local port.
func IsSystemProxyPointingTo(port int) bool {
	if runtime.GOOS != "windows" {
		return false
	}
	regKey := `HKCU\Software\Microsoft\Windows\CurrentVersion\Internet Settings`
	outEnable, err := runHidden("reg", "query", regKey, "/v", "ProxyEnable").Output()
	if err != nil || !strings.Contains(strings.ToLower(string(outEnable)), "0x1") {
		return false
	}
	outSrv, err := runHidden("reg", "query", regKey, "/v", "ProxyServer").Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(outSrv), fmt.Sprintf("127.0.0.1:%d", port))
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
	escExe := strings.ReplaceAll(exe, "'", "''")
	args := []string{"'-no-browser'", "'-takeover'"}
	if strings.TrimSpace(listenAddr) != "" {
		escAddr := strings.ReplaceAll(strings.TrimSpace(listenAddr), "'", "''")
		args = append(args, "'-addr'", "'"+escAddr+"'")
	}
	for _, a := range extraArgs {
		switch a {
		case "-install-admin-task", "-autoconnect":
			args = append(args, "'"+a+"'")
		}
	}
	ps := fmt.Sprintf(`Start-Process -FilePath '%s' -ArgumentList %s -Verb RunAs`, escExe, strings.Join(args, ","))
	return runPS(ps)
}

// KillProcessByExactPath terminates only stale child processes whose executable path
// matches exactExePath (never touches unrelated user processes).
func KillProcessByExactPath(exactExePath string) {
	if runtime.GOOS != "windows" || strings.TrimSpace(exactExePath) == "" {
		return
	}
	ps := fmt.Sprintf(`Get-CimInstance Win32_Process | Where-Object { $_.ExecutablePath -eq '%s' } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }`,
		strings.ReplaceAll(exactExePath, "'", "''"))
	_ = runPS(ps)
}

// KillOzeVPNRuntimeChildren terminates stale sing-box.exe or tor.exe processes left over
// under OzeVPN's runtime directory (including across EXE version hash upgrades).
func KillOzeVPNRuntimeChildren(runtimeRoot string) {
	if runtime.GOOS != "windows" || strings.TrimSpace(runtimeRoot) == "" {
		return
	}
	esc := strings.ReplaceAll(runtimeRoot, "'", "''")
	ps := fmt.Sprintf(`Get-CimInstance Win32_Process | Where-Object { $_.ExecutablePath -and $_.ExecutablePath.StartsWith('%s', [System.StringComparison]::OrdinalIgnoreCase) -and ($_.Name -ieq 'sing-box.exe' -or $_.Name -ieq 'tor.exe') } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }`, esc)
	_ = runPS(ps)
}

// runtimeChildPattern matches only the binaries OzeVPN extracts from its embedded runtime
// (<root>\runtime\<12 hex>\bin\...), wherever the app is installed.
const runtimeChildPattern = `\\runtime\\[0-9a-f]{12}\\bin\\(sing-box\.exe|tor\\tor\\tor\.exe|tor\\tor\\pluggable_transports\\lyrebird\.exe)$`

// KillRuntimeOrphans terminates sing-box/Tor processes started from any OzeVPN runtime
// directory. Only for the installer paths (-quit, -uninstall), after the running instance has
// exited: a crashed or force-killed instance leaves them behind, and they lock {app}\runtime.
func KillRuntimeOrphans() {
	if runtime.GOOS != "windows" {
		return
	}
	ps := fmt.Sprintf(`Get-CimInstance Win32_Process -Filter "Name='sing-box.exe' OR Name='tor.exe' OR Name='lyrebird.exe'" | Where-Object { $_.ExecutablePath -match '%s' } | ForEach-Object { Stop-Process -Id $_.ProcessId -Force -ErrorAction SilentlyContinue }`, runtimeChildPattern)
	_ = runPS(ps)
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

// ParseCustomOutbound converts a user-provided vless://, socks5://, WireGuard .conf,
// or raw sing-box JSON outbound into a sing-box outbound map.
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
		port := 443
		if u.Port() != "" {
			p, err := strconv.Atoi(u.Port())
			if err != nil || p < 1 || p > 65535 {
				return nil, fmt.Errorf("geçersiz port: %s", u.Port())
			}
			port = p
		}
		q := u.Query()
		if q.Get("allowInsecure") == "1" || strings.EqualFold(q.Get("insecure"), "1") || strings.EqualFold(q.Get("insecure"), "true") {
			return nil, fmt.Errorf("güvenlik politikası: VLESS TLS sertifika doğrulamasını kapatan insecure/allowInsecure parametresi reddedildi")
		}
		sec := strings.ToLower(strings.TrimSpace(q.Get("security")))
		if sec != "tls" && sec != "reality" {
			return nil, fmt.Errorf("güvenlik politikası: şifresiz VLESS bağlantıları reddedilir (security=tls veya security=reality zorunludur)")
		}
		sni := strings.TrimSpace(q.Get("sni"))
		if sni == "" {
			sni = host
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
		return out, nil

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
		return nil, fmt.Errorf("desteklenmeyen format '%s' (vless:// TLS/Reality, yerel socks5://, WireGuard .conf veya izinli sing-box JSON desteklenir)", u.Scheme)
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
