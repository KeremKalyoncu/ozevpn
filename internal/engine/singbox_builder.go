package engine

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"slices"
	"strings"

	"ozevpn/internal/config"
	"ozevpn/internal/warp"
)

const (
	defaultMixedPort = 10808
	defaultWarpPort  = 40000
	defaultTorPort   = 9055
	defaultWGPort    = 2408
	mtuWireGuard     = 1280
	mtuTUNDefault    = 1400
	wgKeepaliveSec   = 25
)

var (
	udpGamingProcesses = []string{
		"RobloxPlayerBeta.exe",
		"RobloxPlayerLauncher.exe",
		"Discord.exe",
		"DiscordPTB.exe",
		"DiscordCanary.exe",
	}
	robloxProcesses = []string{
		"RobloxPlayerBeta.exe",
		"RobloxPlayerLauncher.exe",
	}
	defaultEUDomains = []string{
		"wattpad.com",
		"paypal.com",
		"booking.com",
	}
	// countryKeepDomains stay on the fast UDP-capable tunnel when an exit country is chosen:
	// games, voice and chat break or get flagged behind Tor exits.
	countryKeepDomains = []string{
		"discord.com", "discord.gg", "discordapp.com", "discordapp.net", "discord.media",
		"roblox.com", "rbxcdn.com", "rbx.com", "robloxlabs.com",
		"steampowered.com", "steamcommunity.com", "steamserver.net", "steamcontent.com",
		"epicgames.com", "riotgames.com", "ea.com", "playstation.net", "xboxlive.com",
		"whatsapp.com", "whatsapp.net", "telegram.org", "t.me", "signal.org",
	}
	robloxFallbackDomains = []string{
		"roblox.com",
		"rbxcdn.com",
		"rbx.com",
		"robloxlabs.com",
		"roblox.qq.com",
	}
)

// pickSafeTUNv4Subnet returns 172.19.0.1/30 unless a local interface already occupies 172.19.0.0/30,
// in which case it safely falls back to RFC 2544 benchmark space 198.18.0.1/30 to avoid subnet collision.
func pickSafeTUNv4Subnet() string {
	_, primaryNet, _ := net.ParseCIDR("172.19.0.0/30")
	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, a := range addrs {
			if ipNet, ok := a.(*net.IPNet); ok && ipNet.IP != nil {
				if ip4 := ipNet.IP.To4(); ip4 != nil && primaryNet.Contains(ip4) {
					return "198.18.0.1/30"
				}
			}
		}
	}
	return "172.19.0.1/30"
}

type BuildOptions struct {
	WarpAvailable   bool
	WarpWG          *warp.NativeWGProfile
	TorAvailable    bool
	IsAdmin         bool
	MixedPort       int
	WarpPort        int
	TorPort         int
	TelemetryAddr   string
	TelemetrySecret string
	// DirectProcessPaths are OzeVPN's own exit helpers (tor.exe, lyrebird.exe). In TUN mode their
	// connections must bypass the tunnel: a Tor restarted while connected (new identity, watchdog)
	// would otherwise dial its relays through tor-eu, i.e. through itself, and never bootstrap.
	DirectProcessPaths []string
	// DPITunnelDomains are the DPI-mode targets whose fragmented direct probe failed on this line;
	// they leave through the tunnel instead.
	DPITunnelDomains []string
	// ProbeProxies are the per-route test inbounds; routes these exits lack are left out.
	ProbeProxies map[config.Route]*url.URL
}

type dnsPlan struct {
	rules  []map[string]any
	final  string
	server string
}

type exitConfig struct {
	outbounds          []map[string]any
	endpoints          []map[string]any
	defaultOut         string
	euOut              string
	defaultSupportsUDP bool
}

// BuildSingBoxConfig produces a validated, single-source-of-truth sing-box configuration
// used by both Start() and ReloadRouting() so routing rules never drift.
func BuildSingBoxConfig(cfg config.Config, opts BuildOptions) ([]byte, error) {
	opts = normalizeBuildOptions(opts)

	exits, err := buildExits(cfg, opts)
	if err != nil {
		return nil, err
	}
	inbounds := buildInbounds(cfg, opts, len(exits.endpoints) > 0)
	rules, dns, finalOut := buildRouteAndDNSRules(cfg, opts, exits)
	probeIn, _ := probeInboundsAndRules(opts.ProbeProxies, exits)
	inbounds = append(inbounds, probeIn...)
	sbConfig := assembleSingBoxConfig(inbounds, exits, rules, dns, finalOut, opts)

	b, err := json.MarshalIndent(sbConfig, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("sing-box JSON üretilemedi: %w", err)
	}
	return b, nil
}

func normalizeBuildOptions(opts BuildOptions) BuildOptions {
	if opts.MixedPort == 0 {
		opts.MixedPort = defaultMixedPort
	}
	if opts.WarpPort == 0 {
		opts.WarpPort = defaultWarpPort
	}
	if opts.TorPort == 0 {
		opts.TorPort = defaultTorPort
	}
	return opts
}

func buildExits(cfg config.Config, opts BuildOptions) (exitConfig, error) {
	res := exitConfig{
		outbounds:  []map[string]any{{"type": "direct", "tag": "direct"}},
		defaultOut: "direct",
	}
	wgMTU := cfg.EffectiveWireGuardMTU()

	if strings.TrimSpace(cfg.CustomServer) != "" && cfg.EngineProfile == "custom" {
		return buildCustomExit(cfg.CustomServer, res, wgMTU)
	}

	if wgEp, ok := buildNativeWarpEndpoint(opts.WarpWG, wgMTU); ok {
		res.endpoints = append(res.endpoints, wgEp)
		res.defaultOut = "warp-fast"
		res.defaultSupportsUDP = true
	} else if opts.WarpAvailable {
		res.outbounds = append(res.outbounds, socksOutbound("warp-fast", opts.WarpPort))
		res.defaultOut = "warp-fast"
	}

	if opts.TorAvailable {
		res.outbounds = append(res.outbounds, socksOutbound("tor-eu", opts.TorPort))
		res.euOut = "tor-eu"
		if cfg.EngineProfile == "tor_eu" || res.defaultOut == "direct" {
			res.defaultOut = "tor-eu"
			res.defaultSupportsUDP = false
		}
	}

	if res.defaultOut == "direct" {
		return exitConfig{}, errors.New(noExitError(cfg))
	}
	return res, nil
}

func noExitError(cfg config.Config) string {
	switch cfg.EngineProfile {
	case "custom":
		return "özel sunucu adresi kayıtlı değil; Motor sekmesinden sunucu ekle ya da Hibrit motora geç"
	case "warp_fast":
		return "WARP çıkışı bu ağda yanıt vermedi; internetini kontrol et ya da Hibrit motora geç"
	case "tor_eu":
		return "Avrupa (Tor) çıkışı başlatılamadı; Ağ ayarlarından Tor köprü modunu açmayı dene"
	default:
		return "WARP ve Avrupa (Tor) çıkışları bu ağda yanıt vermedi; internet bağlantını kontrol edip tekrar dene"
	}
}

func buildCustomExit(raw string, res exitConfig, wgMTU int) (exitConfig, error) {
	customObj, err := ParseCustomOutbound(raw)
	if err != nil {
		return exitConfig{}, err
	}
	if wgMTU <= 0 {
		wgMTU = mtuWireGuard
	}
	if customObj["type"] == "wireguard" {
		// sing-box 1.11+/1.14+ uses top-level "endpoints" for WireGuard (with optional Post-Quantum PresharedKey).
		peer := map[string]any{
			"address":                       customObj["server"],
			"port":                          customObj["server_port"],
			"public_key":                    customObj["peer_public_key"],
			"allowed_ips":                   []string{"0.0.0.0/0", "::/0"},
			"persistent_keepalive_interval": wgKeepaliveSec,
		}
		if psk, ok := customObj["pre_shared_key"].(string); ok && psk != "" {
			peer["pre_shared_key"] = psk
		}
		res.endpoints = append(res.endpoints, map[string]any{
			"type":        "wireguard",
			"tag":         "custom-out",
			"mtu":         wgMTU,
			"address":     customObj["local_address"],
			"private_key": customObj["private_key"],
			"peers":       []map[string]any{peer},
		})
	} else {
		res.outbounds = append(res.outbounds, customObj)
	}
	res.defaultOut = "custom-out"
	res.defaultSupportsUDP = customObj["type"] != "http"
	res.euOut = "custom-out"
	return res, nil
}

func buildNativeWarpEndpoint(prof *warp.NativeWGProfile, wgMTU int) (map[string]any, bool) {
	if prof == nil || prof.PrivateKey == "" || prof.Endpoint == "" || prof.PeerPubKey == "" {
		return nil, false
	}
	if wgMTU <= 0 {
		wgMTU = mtuWireGuard
	}
	// Native Cloudflare WARP WireGuard delivers full Layer-3 TCP+UDP (Roblox RakNet, Discord Voice, QUIC).
	addrs := []string{prof.AddressV4}
	if prof.AddressV6 != "" {
		addrs = append(addrs, prof.AddressV6)
	}
	port := prof.Port
	if port <= 0 || port > 65535 {
		port = defaultWGPort
	}
	peer := map[string]any{
		"address":                       prof.Endpoint,
		"port":                          port,
		"public_key":                    prof.PeerPubKey,
		"allowed_ips":                   []string{"0.0.0.0/0", "::/0"},
		"persistent_keepalive_interval": wgKeepaliveSec,
	}
	if len(prof.Reserved) == 3 {
		peer["reserved"] = prof.Reserved
	}
	return map[string]any{
		"type":        "wireguard",
		"tag":         "warp-fast",
		"mtu":         wgMTU,
		"address":     addrs,
		"private_key": prof.PrivateKey,
		"peers":       []map[string]any{peer},
	}, true
}

func socksOutbound(tag string, port int) map[string]any {
	return map[string]any{
		"type":        "socks",
		"tag":         tag,
		"server":      "127.0.0.1",
		"server_port": port,
		"version":     "5",
	}
}

func buildInbounds(cfg config.Config, opts BuildOptions, hasWireGuard bool) []map[string]any {
	mixedListen := "127.0.0.1"
	if cfg.ShareLANProxy && !cfg.BlockLAN {
		mixedListen = "0.0.0.0"
	}
	inbounds := []map[string]any{
		{
			"type":        "mixed",
			"tag":         "mixed-in",
			"listen":      mixedListen,
			"listen_port": opts.MixedPort,
		},
	}
	if !opts.IsAdmin {
		return inbounds
	}
	tunMTU := mtuTUNDefault
	if hasWireGuard {
		// Match WireGuard endpoint MTU to prevent UDP fragmentation/blackholing behind PPPoE/CGNAT.
		tunMTU = cfg.EffectiveWireGuardMTU()
	}
	return append(inbounds, map[string]any{
		"type":           "tun",
		"tag":            "tun-in",
		"interface_name": "ozevpn0",
		"address":        []string{pickSafeTUNv4Subnet(), "fdfe:dcba:9876::1/126"},
		"mtu":            tunMTU,
		"auto_route":     true,
		"strict_route":   true,
		// "mixed" uses the native Windows kernel TCP stack for 2-4x faster TCP throughput
		// while keeping gVisor for UDP/WireGuard compatibility.
		"stack": "mixed",
	})
}

func buildRouteAndDNSRules(cfg config.Config, opts BuildOptions, exits exitConfig) ([]map[string]any, dnsPlan, string) {
	useHybrid := cfg.Mode == config.ModeSmartSplit || cfg.Mode == config.ModeGlobalUnrestricted
	dpi := cfg.Mode == config.ModeDPIBypass
	// splitDirect modes send everything out on the local line and only chosen sites through the tunnel.
	splitDirect := cfg.Mode == config.ModeProxyPAC || dpi
	dns := dnsPlan{rules: []map[string]any{}, final: "dns-doh", server: cfg.DoHServer()}
	if dpi {
		// Nothing is tunneled by default, so resolve on the local line as well: no tunnel round
		// trip, and CDNs answer with their Turkish edge nodes. DoH still hides it from the ISP.
		dns.final = "dns-direct"
	}
	rules := []map[string]any{
		{"action": "sniff"},
		{"protocol": "dns", "action": "hijack-dns"},
	}
	if opts.IsAdmin && len(opts.DirectProcessPaths) > 0 {
		rules = append(rules, map[string]any{"process_path": opts.DirectProcessPaths, "outbound": "direct"})
	}
	if cfg.BlockLAN {
		rules = append(rules, map[string]any{"ip_is_private": true, "action": "reject"})
	} else {
		rules = append(rules, map[string]any{"ip_is_private": true, "outbound": "direct"})
	}
	// Ahead of everything that picks by app or domain: a test must take the route it names.
	_, probeRules := probeInboundsAndRules(opts.ProbeProxies, exits)
	rules = append(rules, probeRules...)
	if opts.IsAdmin && cfg.Mode != config.ModeProxyPAC {
		if bypassApps := config.CleanAppList(cfg.CustomBypassApps); len(bypassApps) > 0 {
			rules = append(rules, map[string]any{"process_name": bypassApps, "outbound": "direct"})
		}
	}
	if cfg.AdBlockSpeed {
		rules = append(rules, map[string]any{
			"domain_suffix": adTrackerDomains,
			"action":        "reject",
		})
		// Answer the lookup locally too, so apps fail fast instead of waiting on a resolved
		// address whose connection is then refused.
		dns.rules = append(dns.rules, map[string]any{
			"domain_suffix": adTrackerDomains,
			"action":        "predefined",
			"rcode":         "NXDOMAIN",
		})
	}

	// Order: banks, then pinned services, then the other direct lists (video CDNs, game
	// downloads, the user's own), then whole-app pins such as browsers.
	banks, otherBypass := splitBypass(cfg)
	// Banks apply in every mode; the other direct lists only where the user chose to split traffic.
	if cfg.Mode != config.ModeSmartSplit && !dpi {
		otherBypass = nil
	}
	directDomains := func(ds []string) {
		if len(ds) > 0 {
			rules = append(rules, map[string]any{"domain_suffix": ds, "outbound": "direct"})
			dns.rules = append(dns.rules, map[string]any{"domain_suffix": ds, "server": "dns-direct"})
		}
	}
	// Banks and e-Devlet go out untouched: never fragmented, never tunneled, whatever is pinned.
	directDomains(banks)
	svc := serviceRouteRules(cfg, opts, exits)
	rules = append(rules, svc.specific...)
	dns.rules = append(dns.rules, svc.dns...)
	// A pinned service beats these lists: YouTube pinned to the tunnel must not stay direct.
	directDomains(otherBypass)
	rules = append(rules, svc.generic...)

	// Route Roblox & Discord desktop traffic (TCP+UDP) through the UDP-capable fast tunnel when available.
	if opts.IsAdmin && exits.defaultSupportsUDP && (useHybrid || splitDirect) {
		rules = append(rules, map[string]any{
			"process_name": udpGamingProcesses,
			"outbound":     exits.defaultOut,
		})
	}

	if dpi {
		rules = append(rules, dpiRouteRules(cfg.ActiveTunnelDomains(), opts.DPITunnelDomains, exits)...)
	}

	// Chosen exit country: web (TCP) leaves through Tor's ExitNodes {cc}; games/chat and other UDP
	// stay on the fast tunnel. Browser QUIC (UDP 443) is refused so pages fall back to TCP and
	// never reveal the real country over the UDP tunnel.
	if cfg.TorExitCountry != "" && opts.TorAvailable && exits.euOut == "tor-eu" && exits.defaultOut != exits.euOut &&
		(useHybrid || cfg.Mode == config.ModeProxyPAC) {
		rules = append(rules,
			map[string]any{"domain_suffix": countryKeepDomains, "outbound": exits.defaultOut},
			map[string]any{"network": "udp", "port": 443, "action": "reject"},
			map[string]any{"network": "tcp", "outbound": exits.euOut},
		)
	}

	if exits.euOut != "" && exits.defaultOut != exits.euOut && (useHybrid || splitDirect) {
		euDomains := append([]string{}, defaultEUDomains...)
		if !exits.defaultSupportsUDP {
			// Fallback when only TCP-only SOCKS5 is available: keep Roblox web TCP reachable via EU Tor.
			euDomains = append(euDomains, robloxFallbackDomains...)
		}
		euDomains = append(euDomains, cfg.CustomTunnel...)
		// Tor is strictly TCP-only; never send UDP packets to tor-eu (prevents SOCKS5 code=7 errors).
		rules = append(rules, map[string]any{
			"network":       "tcp",
			"domain_suffix": euDomains,
			"outbound":      exits.euOut,
		})
		if opts.IsAdmin && !exits.defaultSupportsUDP {
			rules = append(rules, map[string]any{
				"network":      "tcp",
				"process_name": robloxProcesses,
				"outbound":     exits.euOut,
			})
		}
	}

	// Cleanly reject tunneled UDP when no UDP-capable exit is active (prevents SOCKS5 UDP ASSOCIATE spam).
	if opts.IsAdmin && !exits.defaultSupportsUDP && !splitDirect {
		rules = append(rules, map[string]any{"network": "udp", "action": "reject"})
	}

	finalOut := exits.defaultOut
	if cfg.Mode == config.ModeProxyPAC {
		if td := cfg.ActiveTunnelDomains(); len(td) > 0 {
			rules = append(rules, map[string]any{"domain_suffix": td, "outbound": exits.defaultOut})
		}
	}
	if splitDirect {
		finalOut = "direct"
	}
	return rules, dns, finalOut
}

// dpiRouteRules sends the DPI targets out on the local line with the TLS ClientHello split across
// TCP segments and TLS records, so DPI that matches the SNI never sees the name whole. QUIC to them
// is refused so browsers fall back to TCP, where the split applies. Fragmenting is limited to these
// targets: split records break some servers (a TR bank rejected them in testing) and segment
// splitting waits for ACKs. Targets that failed the connect-time probe use the tunnel instead.
func dpiRouteRules(targets, failed []string, exits exitConfig) []map[string]any {
	var rules []map[string]any
	if len(failed) > 0 {
		r := map[string]any{"domain_suffix": failed, "outbound": exits.defaultOut}
		if !exits.defaultSupportsUDP {
			r["network"] = "tcp"
		}
		rules = append(rules, r)
	}
	var direct []string
	for _, d := range targets {
		if !slices.Contains(failed, d) {
			direct = append(direct, d)
		}
	}
	if len(direct) == 0 {
		return rules
	}
	return append(rules,
		map[string]any{"domain_suffix": direct, "network": "udp", "port": 443, "action": "reject"},
		fragmentedDirect(map[string]any{"domain_suffix": direct}),
	)
}

func assembleSingBoxConfig(inbounds []map[string]any, exits exitConfig, rules []map[string]any, dns dnsPlan, finalOut string, opts BuildOptions) map[string]any {
	sbConfig := map[string]any{
		"log": map[string]any{
			"level":     "warn",
			"timestamp": true,
		},
		"dns": map[string]any{
			"servers": []map[string]any{
				{
					"tag":    "dns-doh",
					"type":   "https",
					"server": dns.server,
					"detour": exits.defaultOut,
				},
				{
					"tag":    "dns-direct",
					"type":   "https",
					"server": dns.server,
				},
			},
			"rules":    dns.rules,
			"final":    dns.final,
			"strategy": "prefer_ipv4",
		},
		"inbounds":  inbounds,
		"outbounds": exits.outbounds,
		"route": map[string]any{
			"rules":                   rules,
			"final":                   finalOut,
			"auto_detect_interface":   true,
			"default_domain_resolver": "dns-direct",
		},
	}
	if len(exits.endpoints) > 0 {
		sbConfig["endpoints"] = exits.endpoints
	}
	if opts.TelemetryAddr != "" {
		sbConfig["experimental"] = map[string]any{
			"clash_api": map[string]any{
				"external_controller": opts.TelemetryAddr,
				"secret":              opts.TelemetrySecret,
			},
		}
	}
	return sbConfig
}
