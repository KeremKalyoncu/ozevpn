package config

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"regexp"
	"strings"
	"sync"

	"ozevpn/internal/secfs"
)

var (
	validDomainRe   = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)+$`)
	validAppNameRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,122}\.exe$`)
	protectSecretFn = secfs.ProtectSecret
)

type Mode string

const (
	ModeGlobalUnrestricted Mode = "full"  // Tüm dünya (trilyonlarca site) engelsiz tünelden çıkar
	ModeSmartSplit         Mode = "smart" // Tüm dünya engelsiz + TR bankalar/indirmeler direkt
	ModeProxyPAC           Mode = "pac"   // Sadece seçili siteler yerel SOCKS5 proxy üzerinden
	// ModeDPIBypass keeps every connection on the local line (Turkish IP, full speed) like GoodbyeDPI:
	// DNS blocks fall to encrypted DoH, SNI blocks on the tunnel-preset sites to TLS fragmentation,
	// and a site group that still fails the connect-time probe moves to the tunnel.
	ModeDPIBypass Mode = "dpi"
)

// ValidMode reports whether m is one of the routing modes the engine understands.
func ValidMode(m Mode) bool {
	switch m {
	case ModeGlobalUnrestricted, ModeSmartSplit, ModeProxyPAC, ModeDPIBypass:
		return true
	}
	return false
}

// DoHServer is the Cloudflare resolver for the DNS filter level: 1.1.1.2 blocks malware,
// 1.1.1.3 also blocks adult content (https://developers.cloudflare.com/1.1.1.1/setup/#1111-for-families).
func (c Config) DoHServer() string {
	switch c.DNSFamilies {
	case "malware":
		return "1.1.1.2"
	case "full":
		return "1.1.1.3"
	}
	return "1.1.1.1"
}

type InstallStyle string

const (
	InstallResident InstallStyle = "resident"  // Windows başlangıcında otomatik & sessiz
	InstallOnDemand InstallStyle = "on_demand" // Sadece aç/kapa
)

type PresetGroup struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Enabled     bool     `json:"enabled"`
	Domains     []string `json:"domains"`
}

type Config struct {
	SetupCompleted         bool          `json:"setup_completed"`
	InstallStyle           InstallStyle  `json:"install_style"`
	EngineProfile          string        `json:"engine_profile"` // "hybrid_eu", "tor_eu", "warp_fast", "custom"
	Mode                   Mode          `json:"mode"`
	Protocol               string        `json:"protocol"`                   // "Auto", "WireGuard", "MASQUE"
	WireGuardMTU           int           `json:"wg_mtu,omitempty"`           // 0=1280 (CGNAT-safe default), or 1280/1360/1400/1420
	DNSFamilies            string        `json:"dns_families"`               // "off", "malware", "full"
	AdBlockSpeed           bool          `json:"ad_block_speed"`             // DNS-level ad & tracker blocker for faster page loads
	TorBridge              bool          `json:"tor_bridge"`                 // Use Snowflake pluggable transport if direct Tor is blocked
	TorExitCountry         string        `json:"tor_exit_country,omitempty"` // "" = automatic; else lowercase ISO alpha-2 Tor exit country for web (TCP) traffic
	KillSwitch             bool          `json:"kill_switch"`                // Admin TUN Windows Firewall fail-closed Kill Switch
	BlockLAN               bool          `json:"block_lan"`                  // Block RFC1918 LAN access while Kill Switch / TUN is active
	ShareLANProxy          bool          `json:"share_lan_proxy"`            // Allow devices on local Wi-Fi/LAN to use OzeVPN mixed proxy (default false)
	DisableStartupNetProbe bool          `json:"disable_startup_net_probe"`  // Opt-out of automatic startup external IP/country trace
	DisableUpdateCheck     bool          `json:"disable_update_check"`       // Opt-out of the daily GitHub latest-release and service catalog checks
	DisableAppNotify       bool          `json:"disable_app_notify"`         // Opt-out of the tray notice when a catalog app starts
	NotifySound            bool          `json:"notify_sound"`               // Play a sound with a notification
	NotifyMuteFullscreen   bool          `json:"notify_mute_fullscreen"`     // Hold notifications back while an app is full screen
	Language               string        `json:"language,omitempty"`         // Panel language ("tr", "en"); the tray notices follow it
	TrayHintShown          bool          `json:"tray_hint_shown,omitempty"`  // The "still running in the tray" notice was shown once
	ProxyPort              int           `json:"proxy_port"`
	ListenAddr             string        `json:"listen_addr"`
	CustomServer           string        `json:"custom_server"`                 // vless://, socks5://, WireGuard .conf veya sing-box JSON (DPAPI protected on disk)
	CustomServerSet        bool          `json:"custom_server_set,omitempty"`   // API yanıtında anahtarı sızdırmadan kayıtlı olduğunu bildirir
	ClearCustomServer      bool          `json:"clear_custom_server,omitempty"` // Açık özel sunucu silme isteği (diskte saklanmaz)
	BypassPresets          []PresetGroup `json:"bypass_presets"`
	CustomBypass           []string      `json:"custom_bypass"`
	CustomBypassApps       []string      `json:"custom_bypass_apps,omitempty"`
	TunnelPresets          []PresetGroup `json:"tunnel_presets"`
	CustomTunnel           []string      `json:"custom_tunnel"`
	// ServiceRoutes pins a catalog service (see Services) to one route, ahead of the mode's rules.
	ServiceRoutes map[string]Route `json:"service_routes,omitempty"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	cfg  Config
}

func DefaultConfig() Config {
	return Config{
		SetupCompleted:       false,
		InstallStyle:         InstallOnDemand,
		EngineProfile:        "hybrid_eu",
		Mode:                 ModeGlobalUnrestricted,
		Protocol:             "Auto",
		DNSFamilies:          "off",
		AdBlockSpeed:         true,
		NotifySound:          true,
		NotifyMuteFullscreen: true,
		ProxyPort:            40000,
		ListenAddr:           "127.0.0.1:7777",
		BypassPresets: []PresetGroup{
			{
				ID:          "tr_gov_bank",
				Name:        "e-Devlet, Kamu (.gov.tr/.edu.tr) & TR Bankalar",
				Description: "Tüm .gov.tr, .edu.tr, .bel.tr resmi kurumları ve TR bankaları direkt normal hattından gider.",
				Enabled:     true,
				Domains: []string{
					"gov.tr",
					"edu.tr",
					"bel.tr",
					"k12.tr",
					"pol.tr",
					"ziraatbank.com.tr",
					"garantibbva.com.tr",
					"isbank.com.tr",
					"akbank.com",
					"yapikredi.com.tr",
					"qnbfinansbank.com",
					"enpara.com",
					"papara.com",
					"vakifbank.com.tr",
					"halkbank.com.tr",
				},
			},
			{
				ID:          "game_cdns",
				Name:        "Steam, Epic & Riot İndirme Sunucuları",
				Description: "Büyük oyun indirmeleri VPN'e girmeden tam internet hızında iner.",
				Enabled:     true,
				Domains: []string{
					"steamcontent.com",
					"steamstatic.com",
					"download.epicgames.com",
					"fastly-download.epicgames.com",
					"riotcdn.net",
				},
			},
			{
				ID:          "video_cdn_speed",
				Name:        "4K Video, YouTube, Netflix & Büyük İndirmeler",
				Description: "Engelsiz video ve dosya sunucuları (YouTube, Netflix, Twitch, GitHub, Spotify) tünele girmeden %100 fiber hızında akar.",
				Enabled:     true,
				Domains: []string{
					"youtube.com",
					"googlevideo.com",
					"ytimg.com",
					"netflix.com",
					"nflxvideo.net",
					"twitch.tv",
					"ttvnw.net",
					"spotify.com",
					"scdn.co",
					"github.com",
					"githubusercontent.com",
					"windowsupdate.com",
					"update.microsoft.com",
				},
			},
		},
		CustomBypass: []string{},
		TunnelPresets: []PresetGroup{
			{
				ID:          "discord",
				Name:        "Discord",
				Description: "Discord web, masaüstü, medya ve sesli sohbet alan adları.",
				Enabled:     true,
				Domains: []string{
					"discord.com",
					"discord.gg",
					"discordapp.com",
					"discordapp.net",
					"discord.media",
					"discordcdn.com",
				},
			},
			{
				ID:          "roblox",
				Name:        "Roblox",
				Description: "Roblox web, API, CDN ve oyun istemcisi alan adları.",
				Enabled:     true,
				Domains: []string{
					"roblox.com",
					"rbxcdn.com",
					"rbx.com",
					"robloxlabs.com",
				},
			},
			{
				ID:          "blocked_common",
				Name:        "Sık Engellenen Servisler",
				Description: "Pastebin, Wattpad, Imgur, Archive.org vb.",
				Enabled:     true,
				Domains: []string{
					"pastebin.com",
					"wattpad.com",
					"imgur.com",
					"archive.org",
					"kick.com",
				},
			},
		},
		CustomTunnel: []string{},
	}
}

func NewStore(path string) (*Store, error) {
	s := &Store{
		path: path,
		cfg:  DefaultConfig(),
	}
	if data, err := os.ReadFile(path); err == nil {
		loaded := Config{NotifySound: true, NotifyMuteFullscreen: true} // on unless the file says otherwise
		if err := json.Unmarshal(data, &loaded); err == nil {
			if loaded.ProxyPort == 0 {
				loaded.ProxyPort = 40000
			}
			if loaded.ListenAddr == "" {
				loaded.ListenAddr = "127.0.0.1:7777"
			}
			if loaded.Protocol == "" {
				loaded.Protocol = "Auto"
			}
			if loaded.Mode == "" {
				loaded.Mode = ModeGlobalUnrestricted
			}
			if loaded.InstallStyle == "" {
				loaded.InstallStyle = InstallOnDemand
			}
			if len(loaded.BypassPresets) == 0 {
				loaded.BypassPresets = DefaultConfig().BypassPresets
			}
			if len(loaded.TunnelPresets) == 0 {
				loaded.TunnelPresets = DefaultConfig().TunnelPresets
			}
			needsMigrate := false
			if strings.TrimSpace(loaded.CustomServer) != "" {
				if !secfs.IsProtected(loaded.CustomServer) {
					needsMigrate = true
				}
				if dec, decErr := secfs.UnprotectSecret(loaded.CustomServer); decErr == nil {
					loaded.CustomServer = dec
				}
			}
			loaded.ClearCustomServer = false
			loaded.CustomBypassApps = CleanAppList(loaded.CustomBypassApps)
			s.cfg = loaded
			if needsMigrate {
				_ = s.Save()
			}
		} else if len(data) > 0 {
			// Preserve corrupt config for forensic/manual recovery instead of silently discarding it
			_ = secfs.WritePrivateFile(path+".corrupt.bak", data)
			_ = s.Save()
		}
	} else {
		_ = s.Save()
	}
	return s, nil
}

func (s *Store) Get() Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

func (s *Store) Update(fn func(*Config)) error {
	s.mu.Lock()
	fn(&s.cfg)
	s.mu.Unlock()
	return s.Save()
}

// Redacted returns a copy of Config safe to expose over GET /api/config
// without leaking private keys, UUIDs, or SOCKS5 passwords to the browser DOM.
func (c Config) Redacted() Config {
	out := c
	if strings.TrimSpace(out.CustomServer) != "" {
		out.CustomServerSet = true
		out.CustomServer = ""
	} else {
		out.CustomServerSet = false
	}
	return out
}

func (s *Store) Save() error {
	s.mu.RLock()
	toSave := s.cfg
	s.mu.RUnlock()

	toSave.ClearCustomServer = false
	toSave.CustomServerSet = false
	if strings.TrimSpace(toSave.CustomServer) != "" {
		enc, err := protectSecretFn(toSave.CustomServer)
		if err != nil {
			return fmt.Errorf("özel sunucu kimlik bilgisi şifrelenemedi (DPAPI): %w", err)
		}
		toSave.CustomServer = enc
	}
	data, err := json.MarshalIndent(toSave, "", "  ")
	if err != nil {
		return err
	}
	return secfs.WritePrivateFile(s.path, data)
}

func CleanDomain(raw string) string {
	d := strings.TrimSpace(strings.ToLower(raw))
	d = strings.TrimPrefix(d, "https://")
	d = strings.TrimPrefix(d, "http://")
	if idx := strings.Index(d, "/"); idx != -1 {
		d = d[:idx]
	}
	if idx := strings.Index(d, ":"); idx != -1 {
		d = d[:idx]
	}
	d = strings.TrimPrefix(d, "*.")
	d = strings.TrimPrefix(d, "www.")
	d = strings.TrimSpace(d)
	if len(d) == 0 || len(d) > 253 {
		return ""
	}
	if net.ParseIP(d) != nil {
		return ""
	}
	if !validDomainRe.MatchString(d) {
		return ""
	}
	return d
}

// torExitCountryRe is the only shape that may reach torrc ("ExitNodes {cc}"): no braces,
// commas or newlines can be smuggled in.
var torExitCountryRe = regexp.MustCompile(`^[a-z]{2}$`)

// ValidateConfig enforces strict enum allowlists and list-size caps for API updates.
func ValidateConfig(c Config) error {
	if c.Mode != "" && !ValidMode(c.Mode) {
		return fmt.Errorf("geçersiz mod: %s", c.Mode)
	}
	if c.EngineProfile != "" && c.EngineProfile != "hybrid_eu" && c.EngineProfile != "tor_eu" && c.EngineProfile != "warp_fast" && c.EngineProfile != "custom" {
		return fmt.Errorf("geçersiz motor profili: %s", c.EngineProfile)
	}
	if c.TorExitCountry != "" && !torExitCountryRe.MatchString(c.TorExitCountry) {
		return fmt.Errorf("geçersiz çıkış ülkesi: %q", c.TorExitCountry)
	}
	if c.Language != "" && c.Language != "tr" && c.Language != "en" {
		return fmt.Errorf("geçersiz dil: %q", c.Language)
	}
	if c.Protocol != "" && c.Protocol != "Auto" && c.Protocol != "WireGuard" && c.Protocol != "MASQUE" {
		return fmt.Errorf("geçersiz protokol: %s", c.Protocol)
	}
	switch c.WireGuardMTU {
	case 0, 1280, 1360, 1400, 1420:
	default:
		return fmt.Errorf("geçersiz WireGuard MTU: %d (izinli: 1280, 1360, 1400, 1420)", c.WireGuardMTU)
	}
	if c.DNSFamilies != "" && c.DNSFamilies != "off" && c.DNSFamilies != "malware" && c.DNSFamilies != "full" {
		return fmt.Errorf("geçersiz DNS filtresi: %s", c.DNSFamilies)
	}
	if c.InstallStyle != "" && c.InstallStyle != InstallResident && c.InstallStyle != InstallOnDemand {
		return fmt.Errorf("geçersiz kurulum stili: %s", c.InstallStyle)
	}
	if len(c.CustomBypass) > 200 || len(c.CustomTunnel) > 200 {
		return fmt.Errorf("özel domain listesi en fazla 200 öğe içerebilir")
	}
	if len(c.CustomBypassApps) > 100 {
		return fmt.Errorf("özel uygulama listesi en fazla 100 öğe içerebilir")
	}
	return validateServiceRoutes(c.ServiceRoutes)
}

// EffectiveWireGuardMTU returns the configured WireGuard/TUN MTU, defaulting to 1280 for PPPoE/CGNAT safety.
func (c Config) EffectiveWireGuardMTU() int {
	switch c.WireGuardMTU {
	case 1280, 1360, 1400, 1420:
		return c.WireGuardMTU
	default:
		return 1280
	}
}

// CleanAppName normalizes a Windows executable name (e.g. "C:\\dir\\OBS64.exe" or "obs64")
// to a safe lowercase "<name>.exe" basename suitable for sing-box process_name matching.
func CleanAppName(raw string) string {
	s := strings.TrimSpace(strings.Trim(raw, `"'`))
	if s == "" || strings.Contains(s, "..") {
		return ""
	}
	if idx := strings.LastIndexAny(s, `/\`); idx != -1 {
		s = s[idx+1:]
	}
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return ""
	}
	if !strings.HasSuffix(s, ".exe") {
		s += ".exe"
	}
	if len(s) > 128 || !validAppNameRe.MatchString(s) {
		return ""
	}
	return s
}

// CleanAppList sanitizes and deduplicates a list of executable names, capped at 100 entries.
func CleanAppList(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, raw := range in {
		name := CleanAppName(raw)
		if name != "" && !seen[name] {
			seen[name] = true
			out = append(out, name)
			if len(out) >= 100 {
				break
			}
		}
	}
	return out
}

func (c Config) ActiveBypassDomains() []string {
	seen := map[string]bool{}
	var out []string
	add := func(d string) {
		d = CleanDomain(d)
		if d != "" && !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	for _, p := range c.BypassPresets {
		if p.Enabled {
			for _, d := range p.Domains {
				add(d)
			}
		}
	}
	for _, d := range c.CustomBypass {
		add(d)
	}
	return out
}

func (c Config) ActiveTunnelDomains() []string {
	seen := map[string]bool{}
	var out []string
	add := func(d string) {
		d = CleanDomain(d)
		if d != "" && !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	for _, p := range c.TunnelPresets {
		if p.Enabled {
			for _, d := range p.Domains {
				add(d)
			}
		}
	}
	for _, d := range c.CustomTunnel {
		add(d)
	}
	return out
}
