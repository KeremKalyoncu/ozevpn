package engine

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/killswitch"
	"ozevpn/internal/procutil"
	"ozevpn/internal/secfs"
	"ozevpn/internal/warp"
)

// Heavy ad & tracker domains blocked at routing level when AdBlockSpeed is enabled.
var adTrackerDomains = []string{
	"doubleclick.net",
	"googlesyndication.com",
	"googleadservices.com",
	"adservice.google.com",
	"pagead2.googlesyndication.com",
	"ads.pubmatic.com",
	"adnxs.com",
	"rubiconproject.com",
	"criteo.com",
	"criteo.net",
	"taboola.com",
	"outbrain.com",
	"scorecardresearch.com",
	"quantserve.com",
	"hotjar.com",
	"mixpanel.com",
	"ads-twitter.com",
	"analytics.tiktok.com",
	"pixel.facebook.com",
	"amazon-adsystem.com",
	"moatads.com",
	"openx.net",
	"casalemedia.com",
	"popads.net",
	"popcash.net",
	"exoclick.com",
	"juicyads.com",
	"propellerads.com",
}

type EngineState struct {
	Running          bool   `json:"running"`
	State            string `json:"state"`
	ActiveProfile    string `json:"active_profile"`
	CaptureLayer     string `json:"capture_layer"`
	IsAdmin          bool   `json:"is_admin"`
	KillSwitchActive bool   `json:"kill_switch_active"`
	SingBoxReady     bool   `json:"singbox_ready"`
	SingBoxAlive     bool   `json:"singbox_alive"`
	TorReady         bool   `json:"tor_ready"`
	TorAlive         bool   `json:"tor_alive"`
	TorBridgeReady   bool   `json:"tor_bridge_ready"`
	WarpInstalled    bool   `json:"warp_installed"`
	WarpNativeWG     bool   `json:"warp_native_wg"`
	AdBlockActive    bool   `json:"ad_block_active"`
	DNSProtected     bool   `json:"dns_protected"`
	LANShareActive   bool   `json:"lan_share_active"`
	LANShareAddr     string `json:"lan_share_addr,omitempty"`
	ProxyPort        int    `json:"proxy_port"`
	UptimeSec        int64  `json:"uptime_sec"`
	DownBytesPerSec  int64  `json:"down_bps"`
	UpBytesPerSec    int64  `json:"up_bps"`
	TotalDownBytes   int64  `json:"total_down_bytes"`
	TotalUpBytes     int64  `json:"total_up_bytes"`
	WatchdogRestarts int64  `json:"watchdog_restarts"`
	TorRestarts      int64  `json:"tor_restarts"`
	LastError        string `json:"last_error,omitempty"`
	ExitCountry      string `json:"exit_country,omitempty"` // active Tor exit country for web traffic
}

type Manager struct {
	opSeq            atomic.Uint64 // bumped by every Start/Stop call (see OpSeq)
	mu               sync.Mutex
	snapMu           sync.RWMutex
	lastSnap         EngineState
	baseDir          string
	warpClient       *warp.Client
	warpWG           *warp.NativeWGProfile
	warpCLIUsed      bool
	torCmd           *exec.Cmd
	torLogFile       *cappedFileWriter
	sbCmd            *exec.Cmd
	sbLogFile        *cappedFileWriter
	running          bool
	isAdmin          bool
	killSwitchActive bool
	torNeeded        bool
	torBinPath       string
	sbBinPath        string
	sbCfgPath        string
	lastNetSig       string
	watchdogRestarts int64
	torRestarts      int64
	state            string
	activeProf       string
	captureLayer     string
	adBlockActive    bool
	lanShareActive   bool
	lanShareAddr     string
	telemetryAddr    string
	telemetrySecret  string
	traffic          *trafficTracker
	torBridge        bool
	torExitCountry   string // "" = automatic (EU exit pool); else ISO alpha-2, validated by config
	startedAt        time.Time
	lastErr          string
	mixedPort        int
	torPort          int
	warpPort         int
	stopWatch        chan struct{}
	routeCfg         config.Config // config the running sing-box was built from (Start/ReloadRouting)
}

func NewManager(baseDir string, wc *warp.Client) *Manager {
	m := &Manager{
		baseDir:    baseDir,
		warpClient: wc,
		isAdmin:    IsAdmin(),
		state:      "Disconnected",
		mixedPort:  defaultMixedPort,
		torPort:    defaultTorPort,
		warpPort:   defaultWarpPort,
		traffic:    newTrafficTracker(),
	}
	m.CleanupStaleOnBoot()
	return m
}

func (m *Manager) CleanupStaleOnBoot() {
	if runtime.GOOS != "windows" {
		return
	}
	if IsSystemProxyPointingTo(m.mixedPort) {
		_ = DisableSystemProxy()
	}
	if localApp := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); localApp != "" {
		KillOzeVPNRuntimeChildren(filepath.Join(localApp, "OzeVPN", "runtime"))
	}
	// Program Files installs extract next to the exe ({app}\runtime\<hash>); older hashes left
	// running by a crash would otherwise survive an update.
	if exe, err := os.Executable(); err == nil {
		KillOzeVPNRuntimeChildren(filepath.Join(filepath.Dir(exe), "runtime") + string(os.PathSeparator))
	}
	if sb := m.findBin("sing-box.exe"); sb != "" {
		KillProcessByExactPath(sb)
	}
	if tor := m.findBin(filepath.Join("tor", "tor", "tor.exe")); tor != "" {
		KillProcessByExactPath(tor)
	}
	if m.isAdmin {
		// Rules for runtime folders of older versions; wait for embedded's prune to delete them.
		go func() {
			time.Sleep(time.Minute)
			RemoveStaleRuntimeFirewallRules()
		}()
	}
}

// helperBinPaths lists the extracted Tor helpers that must reach the network directly.
func (m *Manager) helperBinPaths() []string {
	var paths []string
	for _, rel := range []string{
		filepath.Join("tor", "tor", "tor.exe"),
		filepath.Join("tor", "tor", "pluggable_transports", "lyrebird.exe"),
	} {
		if p := m.findBin(rel); p != "" {
			if abs, err := filepath.Abs(p); err == nil {
				p = abs
			}
			paths = append(paths, p)
		}
	}
	return paths
}

func (m *Manager) findBin(rel string) string {
	candidates := []string{
		filepath.Join(m.baseDir, "bin", rel),
		filepath.Join(".", "bin", rel),
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			abs, _ := filepath.Abs(c)
			return abs
		}
	}
	return ""
}

func procAlive(cmd *exec.Cmd) bool {
	if cmd == nil || cmd.Process == nil {
		return false
	}
	return cmd.ProcessState == nil
}

func (m *Manager) Status() EngineState {
	if !m.mu.TryLock() {
		// Start() or RotateTorIdentity() is currently in progress; return non-blocking snapshot immediately
		// so /api/status never stalls or times out during a 10-15s connection handshake.
		m.snapMu.RLock()
		snap := m.lastSnap
		m.snapMu.RUnlock()
		if snap.State == "" {
			snap.State = "Connecting"
		}
		snap.IsAdmin = m.isAdmin
		snap.ProxyPort = m.mixedPort
		return snap
	}
	defer m.mu.Unlock()

	var up int64
	if m.running && !m.startedAt.IsZero() {
		up = int64(time.Since(m.startedAt).Seconds())
	}
	var downBps, upBps, totalDown, totalUp int64
	if m.running && m.traffic != nil {
		downBps, upBps, totalDown, totalUp = m.traffic.Snapshot()
	}
	st := EngineState{
		Running:          m.running,
		State:            m.state,
		ActiveProfile:    m.activeProf,
		CaptureLayer:     m.captureLayer,
		IsAdmin:          m.isAdmin,
		KillSwitchActive: m.killSwitchActive || killswitch.IsActive(),
		SingBoxReady:     m.findBin("sing-box.exe") != "",
		SingBoxAlive:     procAlive(m.sbCmd),
		TorReady:         m.findBin(filepath.Join("tor", "tor", "tor.exe")) != "",
		TorAlive:         procAlive(m.torCmd),
		TorBridgeReady:   m.findBin(filepath.Join("tor", "tor", "pluggable_transports", "lyrebird.exe")) != "",
		WarpInstalled:    m.warpClient.BinaryDir() != "" || m.warpWG != nil,
		WarpNativeWG:     m.warpWG != nil,
		AdBlockActive:    m.running && m.adBlockActive,
		DNSProtected:     m.running,
		LANShareActive:   m.running && m.lanShareActive,
		LANShareAddr:     m.lanShareAddr,
		ProxyPort:        m.mixedPort,
		UptimeSec:        up,
		DownBytesPerSec:  downBps,
		UpBytesPerSec:    upBps,
		TotalDownBytes:   totalDown,
		TotalUpBytes:     totalUp,
		WatchdogRestarts: m.watchdogRestarts,
		TorRestarts:      m.torRestarts,
		LastError:        m.lastErr,
	}
	if m.running && m.torExitCountry != "" && procAlive(m.torCmd) {
		st.ExitCountry = m.torExitCountry
	}
	m.snapMu.Lock()
	m.lastSnap = st
	m.snapMu.Unlock()
	return st
}

type exitPrepResult struct {
	nativeWG       *warp.NativeWGProfile
	warpAvailable  bool
	warpCLIStarted bool
	torAvailable   bool
}

func (m *Manager) Start(cfg config.Config) ([]string, error) {
	m.opSeq.Add(1)
	m.mu.Lock()
	defer m.mu.Unlock()

	m.stopLocked()
	m.state = "Connecting"
	m.lastErr = ""
	m.torBridge = cfg.TorBridge
	m.torExitCountry = cfg.TorExitCountry
	m.snapMu.Lock()
	m.lastSnap.State = "Connecting"
	m.lastSnap.Running = false
	m.snapMu.Unlock()

	var logMu sync.Mutex
	var logs []string
	addLog := func(s string) {
		logMu.Lock()
		logs = append(logs, fmt.Sprintf("[%s] %s", time.Now().Format("15:04:05"), s))
		logMu.Unlock()
	}
	appendLogs := func(extra []string) {
		logMu.Lock()
		logs = append(logs, extra...)
		logMu.Unlock()
	}

	sbBin := m.findBin("sing-box.exe")
	if sbBin == "" {
		m.state = "Disconnected"
		m.lastErr = "bin/sing-box.exe bulunamadı"
		return logs, errors.New(m.lastErr)
	}

	torBin := m.findBin(filepath.Join("tor", "tor", "tor.exe"))
	if cfg.EngineProfile == "" {
		cfg.EngineProfile = "hybrid_eu"
	}

	admin := IsAdmin()
	if admin {
		// Before anything runs sing-box: the WARP endpoint probe below starts it too.
		ensureSingBoxAllowRule(sbBin)
	}
	if err := m.enableKillSwitchIfNeeded(cfg, admin, sbBin, torBin, addLog); err != nil {
		return logs, m.failStartLocked(err.Error())
	}
	prep := m.prepareExitsLocked(cfg, sbBin, torBin, addLog, appendLogs)

	telemetryAddr := pickLoopbackTelemetryAddr()
	telemetrySecret := generateTelemetrySecret()
	cfgBytes, err := BuildSingBoxConfig(cfg, BuildOptions{
		WarpAvailable:      prep.warpAvailable,
		WarpWG:             prep.nativeWG,
		TorAvailable:       prep.torAvailable,
		IsAdmin:            admin,
		MixedPort:          m.mixedPort,
		WarpPort:           m.warpPort,
		TorPort:            m.torPort,
		TelemetryAddr:      telemetryAddr,
		TelemetrySecret:    telemetrySecret,
		DirectProcessPaths: m.helperBinPaths(),
	})
	if err != nil {
		return logs, m.failStartLocked(err.Error())
	}

	m.captureLayer = describeCaptureLayer(admin, prep.nativeWG != nil, m.mixedPort)
	if admin {
		addLog("Yönetici izni aktif → Çift yığınlı (IPv4+IPv6) TUN sanal ağ kartı açılıyor.")
	}
	if cfg.AdBlockSpeed {
		addLog(fmt.Sprintf("Reklam & Takipçi Hız Kalkanı aktif (%d ağır reklam ağı engellendi).", len(adTrackerDomains)))
	}

	sbCfgPath, err := m.launchSingBoxLocked(sbBin, cfgBytes)
	if err != nil {
		return logs, m.failStartLocked(err.Error())
	}

	if !admin {
		if err := EnableSystemProxy(m.mixedPort); err != nil {
			msg := "Windows Sistem Proxy ayarlanamadı (korumasız bağlantı engellendi): " + err.Error()
			addLog(msg)
			return logs, m.failStartLocked(msg)
		}
		addLog(fmt.Sprintf("Windows Sistem Proxy etkinleştirildi (127.0.0.1:%d).", m.mixedPort))
	}
	FlushDNSCache()

	m.running = true
	m.state = "Connected"
	m.activeProf = cfg.EngineProfile
	m.adBlockActive = cfg.AdBlockSpeed
	m.lanShareActive = cfg.ShareLANProxy && !cfg.BlockLAN
	if m.lanShareActive {
		if lanIP := detectPrimaryLANIPv4(); lanIP != "" {
			m.lanShareAddr = fmt.Sprintf("%s:%d", lanIP, m.mixedPort)
			addLog(fmt.Sprintf("Ev ağı paylaşımı (LAN Proxy) aktif → %s (Telefon/TV Wi-Fi Proxy)", m.lanShareAddr))
		} else {
			m.lanShareAddr = fmt.Sprintf("0.0.0.0:%d", m.mixedPort)
		}
	} else {
		m.lanShareAddr = ""
	}
	m.telemetryAddr = telemetryAddr
	m.telemetrySecret = telemetrySecret
	if m.traffic != nil && telemetryAddr != "" {
		m.traffic.Reset()
		m.traffic.Start(telemetryAddr, telemetrySecret)
	}
	m.warpWG = prep.nativeWG
	m.warpCLIUsed = prep.warpCLIStarted
	m.torNeeded = prep.torAvailable
	m.torBinPath = torBin
	m.sbBinPath = sbBin
	m.sbCfgPath = sbCfgPath
	m.lastNetSig = currentNetSignature()
	m.startedAt = time.Now()
	m.stopWatch = make(chan struct{})
	m.routeCfg = cfg
	go m.watchdogLoop(m.stopWatch, sbBin, sbCfgPath)
	if wantsTor(cfg) && !prep.torAvailable && torBin != "" {
		addLog("Avrupa Çıkış Motoru (Tor) bağlantıdan sonra arka planda yeniden denenecek.")
		go m.lateTorLoop(m.stopWatch)
	}

	addLog("OzeVPN v6 (sing-box + DoH + 4K Hız Bypass + Hız Kalkanı) aktif!")
	return logs, nil
}

// wantsTor reports whether the profile uses Tor. An explicit exit country always needs Tor,
// whatever the profile (except a custom server).
func wantsTor(cfg config.Config) bool {
	useCustom := strings.TrimSpace(cfg.CustomServer) != "" && cfg.EngineProfile == "custom"
	return !useCustom && (cfg.EngineProfile == "tor_eu" || cfg.EngineProfile == "hybrid_eu" || cfg.TorExitCountry != "")
}

func (m *Manager) failStartLocked(msg string) error {
	m.stopLocked()
	m.state = "Disconnected"
	m.lastErr = msg
	return errors.New(msg)
}

func describeCaptureLayer(admin, hasNativeWG bool, mixedPort int) string {
	if !admin {
		return fmt.Sprintf("Tarayıcı/Proxy Korumalı (127.0.0.1:%d — oyunlar ve UDP için tüm sistem modu gerekir)", mixedPort)
	}
	if hasNativeWG {
		return fmt.Sprintf("Tam Sistem TUN (IPv4+IPv6+UDP WireGuard) + Proxy (127.0.0.1:%d)", mixedPort)
	}
	return fmt.Sprintf("Tam Sistem TUN (IPv4+IPv6+UDP) + Proxy (127.0.0.1:%d)", mixedPort)
}

func (m *Manager) enableKillSwitchIfNeeded(cfg config.Config, admin bool, sbBin, torBin string, addLog func(string)) error {
	if !cfg.KillSwitch {
		return nil
	}
	if !admin {
		addLog("Bilgi: Kill Switch yalnız tüm sistem (yönetici) modunda çalışır.")
		return nil
	}
	allowedBins := []string{sbBin}
	if torBin != "" {
		allowedBins = append(allowedBins, torBin)
	}
	if lb := m.findBin(filepath.Join("tor", "tor", "pluggable_transports", "lyrebird.exe")); lb != "" {
		allowedBins = append(allowedBins, lb)
	}
	if ws := killswitch.DefaultWarpServiceExe(); ws != "" {
		allowedBins = append(allowedBins, ws)
	}
	if exePath, err := os.Executable(); err == nil && exePath != "" {
		allowedBins = append(allowedBins, exePath)
	}
	if ksErr := killswitch.Enable(killswitch.Options{
		AllowedPrograms: allowedBins,
		BlockLAN:        cfg.BlockLAN,
	}); ksErr != nil {
		// Fail-closed: never connect unprotected when the user explicitly requested Kill Switch.
		msg := "Kill Switch etkinleştirilemedi (güvenlik gereği bağlantı durduruldu): " + ksErr.Error()
		addLog(msg)
		return errors.New(msg)
	}
	m.killSwitchActive = true
	if killswitch.EngineMode() == "wfp-native" {
		addLog("Dinamik WFP Kill Switch aktif (mevcut Allow kuralları dahil tüm çıkış yalıtıldı; ana süreç çökmesinde Windows BFE kilitlenmeyi önlemek için oturumu kapatır).")
	} else {
		addLog(fmt.Sprintf("Fail-Closed Kill Switch aktif (%s).", killswitch.EngineMode()))
	}
	return nil
}

func (m *Manager) prepareExitsLocked(cfg config.Config, sbBin, torBin string, addLog func(string), appendLogs func([]string)) exitPrepResult {
	var res exitPrepResult
	useCustom := strings.TrimSpace(cfg.CustomServer) != "" && cfg.EngineProfile == "custom"
	useTorOnly := cfg.EngineProfile == "tor_eu"
	useWarpOnly := cfg.EngineProfile == "warp_fast"
	needWarp := (cfg.EngineProfile == "hybrid_eu" || useWarpOnly) && !useCustom && !useTorOnly
	needTor := wantsTor(cfg)

	var wg sync.WaitGroup
	warpDoneCh := make(chan bool, 1)
	torAttempted := false

	if needWarp {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res.nativeWG, res.warpAvailable, res.warpCLIStarted = m.prepareWarpExit(cfg, sbBin, addLog, appendLogs)
			warpDoneCh <- res.warpAvailable
		}()
	}

	if needTor && torBin != "" {
		torAttempted = true
		wg.Add(1)
		go func() {
			defer wg.Done()
			switch {
			case cfg.TorExitCountry != "":
				addLog(fmt.Sprintf("Ülke çıkışı (Tor, %s) başlatılıyor; ilk bağlantı 30 sn'yi bulabilir...", strings.ToUpper(cfg.TorExitCountry)))
			case cfg.TorBridge:
				addLog("Avrupa Çıkış Motoru (Tor Snowflake Köprü Modu) paralel başlatılıyor...")
			default:
				addLog("Avrupa Çıkış Motoru (Tor DE/NL/BG/RO/AT) paralel başlatılıyor...")
			}
			var fastCutoff <-chan bool
			// With an explicit country Tor is the web exit, so it gets its full bootstrap time
			// instead of being cut short once WARP is up.
			if needWarp && cfg.TorExitCountry == "" {
				fastCutoff = warpDoneCh
			}
			if err := m.startTorLocked(torBin, cfg.TorBridge, fastCutoff); err != nil {
				addLog("Tor uyarısı: " + err.Error())
				if cfg.TorExitCountry != "" {
					addLog("Uyarı: seçilen ülke çıkışı kurulamadı; web trafiği şimdilik normal tünelden gidiyor (ülken değişmedi).")
				}
				return
			}
			res.torAvailable = true
			addLog(fmt.Sprintf("Avrupa Çıkış Motoru %%100 hazır (127.0.0.1:%d).", m.torPort))
		}()
	}

	wg.Wait()

	if !useCustom && !res.warpAvailable && !res.torAvailable && !torAttempted && torBin != "" {
		addLog("Yedek Avrupa Çıkış Motoru (Tor) devreye alınıyor...")
		if err := m.startTorLocked(torBin, cfg.TorBridge, nil); err == nil {
			res.torAvailable = true
			addLog(fmt.Sprintf("Yedek Avrupa Çıkış Motoru hazır (127.0.0.1:%d).", m.torPort))
		}
	}
	return res
}

func (m *Manager) prepareWarpExit(cfg config.Config, sbBin string, addLog func(string), appendLogs func([]string)) (*warp.NativeWGProfile, bool, bool) {
	// 1. Prefer native Cloudflare WARP WireGuard inside sing-box (full Layer-3 TCP+UDP; zero external warp-cli needed).
	if cfg.Protocol != "MASQUE" {
		if prof := m.tryNativeWarpWG(sbBin, addLog); prof != nil {
			return prof, true, false
		}
	}
	// 2. Fallback to external warp-cli SOCKS5 proxy (MASQUE/TCP-only) if installed.
	if m.tryExternalWarpCLI(cfg, addLog, appendLogs) {
		return nil, true, true
	}
	return nil, false, false
}

func (m *Manager) tryNativeWarpWG(sbBin string, addLog func(string)) *warp.NativeWGProfile {
	addLog("Yerleşik Cloudflare WARP WireGuard (TCP + UDP, oyunlar dahil) hazırlanıyor...")
	profPath := warp.DefaultWGProfilePath(m.baseDir)
	_, hadCached := os.Stat(profPath)
	prof, wgErr := warp.EnsureNativeWGProfile(profPath)
	if wgErr != nil {
		addLog("Yerleşik WARP WireGuard kaydı alınamadı, yedek katmana geçiliyor: " + wgErr.Error())
		return nil
	}
	res, pErr := warp.ProbeBestNativeWG(sbBin, prof, false)
	// Self-healing: if a cached profile failed all ports (e.g. revoked device key), register fresh once.
	if pErr != nil && hadCached == nil {
		if fresh, rErr := warp.RegisterNativeWG(); rErr == nil {
			if fres, fpErr := warp.ProbeBestNativeWG(sbBin, fresh, true); fpErr == nil {
				prof, res, pErr = fresh, fres, nil
				_ = warp.SaveNativeWGProfile(profPath, prof)
			}
		}
	}
	if pErr != nil {
		addLog("Yerleşik WARP WireGuard UDP bu ağda yanıt vermedi, yedek katmana geçiliyor: " + pErr.Error())
		return nil
	}
	prof.Endpoint = res.Endpoint
	prof.Port = res.Port
	prof.LastRTTMs = res.RTTMs
	prof.LastColo = res.Colo
	prof.LastProbedUnix = time.Now().Unix()
	_ = warp.SaveNativeWGProfile(profPath, prof)
	coloLabel := res.Colo
	if coloLabel == "" {
		coloLabel = "WARP"
	}
	addLog(fmt.Sprintf("En hızlı WARP WireGuard ucu seçildi: %s:%d (%d ms · %s · %d/%d uç yanıt verdi).",
		res.Endpoint, res.Port, res.RTTMs, coloLabel, res.ReachableCount, res.TestedCount))
	return prof
}

func (m *Manager) tryExternalWarpCLI(cfg config.Config, addLog func(string), appendLogs func([]string)) bool {
	if !m.warpClient.Status().Installed {
		addLog("Cloudflare WARP istemcisi kurulu değil — bağımsız Avrupa Tor motoruna geçiliyor.")
		return false
	}
	addLog("Yedek hızlı katman (Cloudflare WARP Proxy) başlatılıyor...")
	proxyCfg := cfg
	proxyCfg.Mode = config.ModeProxyPAC
	proxyCfg.ProxyPort = m.warpPort
	proxyCfg.DNSFamilies = "off"
	if proxyCfg.Protocol == "" {
		proxyCfg.Protocol = "Auto"
	}
	wLogs, wErr := m.warpClient.ApplyAndConnect(proxyCfg)
	appendLogs(wLogs)
	if wErr != nil {
		addLog("WARP başlatılamadı, Avrupa Tor katmanına geçiliyor: " + wErr.Error())
		return false
	}
	conn, dErr := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", m.warpPort), 800*time.Millisecond)
	if dErr != nil {
		addLog(fmt.Sprintf("WARP portu (127.0.0.1:%d) dinlemiyor, Avrupa Tor katmanına geçiliyor.", m.warpPort))
		return false
	}
	_ = conn.Close()
	addLog(fmt.Sprintf("WARP Proxy hazır (127.0.0.1:%d — TCP yedek modu).", m.warpPort))
	return true
}

func (m *Manager) launchSingBoxLocked(sbBin string, cfgBytes []byte) (string, error) {
	sbCfgPath := filepath.Join(m.baseDir, "bin", "sing-box-active.json")
	if err := secfs.WritePrivateFile(sbCfgPath, cfgBytes); err != nil {
		return "", err
	}
	if chkOut, chkErr := runHidden(sbBin, "check", "-c", sbCfgPath).CombinedOutput(); chkErr != nil {
		_ = os.Remove(sbCfgPath)
		return "", fmt.Errorf("sing-box yapılandırma doğrulaması başarısız: %s", RedactSecrets(strings.TrimSpace(string(chkOut))))
	}

	sbLogPath := filepath.Join(m.baseDir, "bin", "sing-box.log")
	sbLogFile, err := newCappedFileWriter(sbLogPath, defaultMaxLogBytes)
	if err != nil {
		return "", fmt.Errorf("sing-box log dosyası açılamadı: %w", err)
	}
	if m.isAdmin {
		ensureSingBoxAllowRule(sbBin)
	}
	cmd := exec.Command(sbBin, "run", "-c", sbCfgPath)
	procutil.HideWindow(cmd)
	cmd.Stdout = sbLogFile
	cmd.Stderr = sbLogFile
	if err := cmd.Start(); err != nil {
		_ = sbLogFile.Close()
		return "", fmt.Errorf("sing-box başlatılamadı: %w", err)
	}
	m.sbCmd = cmd
	m.sbLogFile = sbLogFile
	if m.isAdmin {
		unblockSingBoxInbound(sbBin)
	}

	doneCh := make(chan error, 1)
	go func(c *exec.Cmd, f *cappedFileWriter) {
		err := c.Wait()
		_ = f.Close()
		doneCh <- err
	}(cmd, sbLogFile)

	select {
	case err := <-doneCh:
		logOut, _ := os.ReadFile(sbLogPath)
		m.sbCmd = nil
		return "", fmt.Errorf("sing-box başlangıçta kapandı (%v): %s", err, RedactSecrets(strings.TrimSpace(string(logOut))))
	case <-time.After(1100 * time.Millisecond):
		return sbCfgPath, nil
	}
}

// OnPowerResume is triggered on Windows WM_POWERBROADCAST wake events to flush stale DNS
// and immediately verify/recover sing-box and Tor processes.
func (m *Manager) OnPowerResume() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.running {
		return
	}
	FlushDNSCache()
	m.lastNetSig = currentNetSignature()
	m.recoverProcessesLocked()
}

func (m *Manager) recoverProcessesLocked() {
	if !procAlive(m.sbCmd) && m.sbBinPath != "" && m.sbCfgPath != "" {
		if m.sbLogFile != nil {
			_ = m.sbLogFile.Close()
			m.sbLogFile = nil
		}
		sbLogFile, err := newCappedFileWriter(filepath.Join(m.baseDir, "bin", "sing-box.log"), defaultMaxLogBytes)
		if err == nil {
			cmd := exec.Command(m.sbBinPath, "run", "-c", m.sbCfgPath)
			procutil.HideWindow(cmd)
			cmd.Stdout = sbLogFile
			cmd.Stderr = sbLogFile
			if err := cmd.Start(); err == nil {
				m.sbCmd = cmd
				m.sbLogFile = sbLogFile
				m.watchdogRestarts++
				go func(c *exec.Cmd, f *cappedFileWriter) {
					_ = c.Wait()
					_ = f.Close()
				}(cmd, sbLogFile)
			} else {
				_ = sbLogFile.Close()
			}
		}
	}
	if m.torNeeded && !procAlive(m.torCmd) && m.torBinPath != "" {
		if m.torLogFile != nil {
			_ = m.torLogFile.Close()
			m.torLogFile = nil
		}
		if err := m.startTorLocked(m.torBinPath, m.torBridge, nil); err == nil {
			m.torRestarts++
		}
	}
}

func currentNetSignature() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	var parts []string
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		if strings.Contains(strings.ToLower(ifc.Name), "ozevpn") {
			continue
		}
		addrs, err := ifc.Addrs()
		if err != nil || len(addrs) == 0 {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s=%s", ifc.Name, addrs[0].String()))
	}
	return strings.Join(parts, ";")
}

func (m *Manager) watchdogLoop(stopCh chan struct{}, sbBin, sbCfgPath string) {
	backoff := 5 * time.Second
	const maxBackoff = 60 * time.Second
	timer := time.NewTimer(backoff)
	defer timer.Stop()
	for {
		select {
		case <-stopCh:
			return
		case <-timer.C:
			m.mu.Lock()
			if !m.running {
				m.mu.Unlock()
				return
			}
			// Detect physical network/Wi-Fi switch and flush stale OS DNS records
			if sig := currentNetSignature(); sig != "" && m.lastNetSig != "" && sig != m.lastNetSig {
				m.lastNetSig = sig
				FlushDNSCache()
			}
			sbDead := !procAlive(m.sbCmd)
			torDead := m.torNeeded && !procAlive(m.torCmd)
			if sbDead || torDead {
				m.sbBinPath = sbBin
				m.sbCfgPath = sbCfgPath
				m.recoverProcessesLocked()
				backoff *= 2
				if backoff > maxBackoff {
					backoff = maxBackoff
				}
			} else {
				backoff = 5 * time.Second
			}
			m.mu.Unlock()
			timer.Reset(backoff)
		}
	}
}

func (m *Manager) startTorLocked(torBin string, useBridge bool, warpReadyCh <-chan bool) error {
	cmd, logPath, exitedCh, err := m.spawnTorLocked(torBin, useBridge)
	if err != nil {
		return err
	}

	killStalledTor := func() {
		if m.torCmd == cmd && cmd.Process != nil {
			_ = cmd.Process.Kill()
			m.torCmd = nil
		}
	}

	deadline := time.Now().Add(25 * time.Second)
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case exitErr := <-exitedCh:
			m.torCmd = nil
			return fmt.Errorf("tor erken kapandı (%v)", exitErr)
		case warpOK := <-warpReadyCh:
			warpReadyCh = nil
			// When fast WARP WireGuard is already ready in hybrid_eu mode, cap remaining Tor wait to 4s
			// so Connect finishes in ~2-5s instead of hanging 25s when direct Tor is ISP-throttled.
			// lateTorLoop keeps trying in the background afterwards.
			if warpOK {
				shortDeadline := time.Now().Add(4 * time.Second)
				if shortDeadline.Before(deadline) {
					deadline = shortDeadline
				}
			} else {
				// WARP failed, so Tor is the only exit: a cold start on a slow network (fresh
				// boot, empty descriptor cache) gets longer than the usual 25s before giving up.
				deadline = deadline.Add(torSoleExitExtra)
			}
		case <-ticker.C:
			if torBootstrapped(logPath) {
				return nil
			}
			if time.Now().After(deadline) {
				killStalledTor()
				return errors.New("tor zaman aşımına uğradı (hızlı WARP WireGuard ile devam ediliyor; Tor arka planda yeniden denenecek)")
			}
		}
	}
}

// torSoleExitExtra extends Tor's Connect-time bootstrap budget when WARP is unavailable.
const torSoleExitExtra = 35 * time.Second

func torBootstrapped(logPath string) bool {
	data, err := os.ReadFile(logPath)
	return err == nil && strings.Contains(string(data), "Bootstrapped 100%")
}

// spawnTorLocked writes torrc and starts Tor without waiting for it. exitedCh receives the
// exit status once the process ends. The log is truncated, so bootstrap state is per process.
func (m *Manager) spawnTorLocked(torBin string, useBridge bool) (*exec.Cmd, string, <-chan error, error) {
	torDir := filepath.Dir(torBin)
	torRoot := filepath.Dir(torDir)
	dataDir := filepath.Join(m.baseDir, "bin", "tor_data")
	_ = os.MkdirAll(dataDir, 0755)

	geoip := filepath.Join(torRoot, "data", "geoip")
	geoip6 := filepath.Join(torRoot, "data", "geoip6")
	torrcPath := filepath.Join(m.baseDir, "bin", "torrc.active")
	logPath := filepath.Join(m.baseDir, "bin", "tor.log")

	var sb strings.Builder
	fmt.Fprintf(&sb, "SocksPort 127.0.0.1:%d\n", m.torPort)
	fmt.Fprintf(&sb, "DataDirectory %s\n", dataDir)
	fmt.Fprintf(&sb, "GeoIPFile %s\n", geoip)
	fmt.Fprintf(&sb, "GeoIPv6File %s\n", geoip6)
	if cc := m.torExitCountry; cc != "" {
		// cc is validated as ^[a-z]{2}$ (config.ValidateConfig), so it cannot break out of the line.
		fmt.Fprintf(&sb, "ExitNodes {%s}\n", cc)
	} else {
		sb.WriteString("ExitNodes {de},{nl},{bg},{ro},{at}\n")
	}
	sb.WriteString("StrictNodes 0\n")

	if useBridge {
		lyrebird := filepath.Join(torDir, "pluggable_transports", "lyrebird.exe")
		if _, err := os.Stat(lyrebird); err == nil {
			sb.WriteString("UseBridges 1\n")
			fmt.Fprintf(&sb, "ClientTransportPlugin snowflake exec %s\n", lyrebird)
			sb.WriteString("Bridge snowflake 192.0.2.3:80 2B280B23E1107BB62ABFC40DDCC8824814F80A72 fingerprint=2B280B23E1107BB62ABFC40DDCC8824814F80A72 url=https://1098762253.rsc.cdn77.org/ fronts=www.cdn77.com,www.phpmyadmin.net ice=stun:stun.l.google.com:19302,stun:stun.antisip.com:3478 utls-imitate=hellorandomizedalpn\n")
		}
	}

	if err := secfs.WritePrivateFile(torrcPath, []byte(sb.String())); err != nil {
		return nil, "", nil, err
	}

	logFile, err := newCappedFileWriter(logPath, defaultMaxLogBytes)
	if err != nil {
		return nil, "", nil, err
	}
	cmd := exec.Command(torBin, "-f", torrcPath)
	procutil.HideWindow(cmd)
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	if err := cmd.Start(); err != nil {
		_ = logFile.Close()
		return nil, "", nil, err
	}
	m.torCmd = cmd
	m.torLogFile = logFile
	exitedCh := make(chan error, 1)
	go func(c *exec.Cmd, f *cappedFileWriter) {
		err := c.Wait()
		_ = f.Close()
		exitedCh <- err
	}(cmd, logFile)
	return cmd, logPath, exitedCh, nil
}

// lateTorWaits are the pauses before each background Tor attempt after Connect gave up on it.
var lateTorWaits = []time.Duration{10 * time.Second, 2 * time.Minute, 10 * time.Minute}

const lateTorBootstrap = 90 * time.Second

// lateTorLoop retries Tor in the background when Connect continued without it (hybrid_eu cuts
// Tor's bootstrap to 4 s once WARP is up, which a throttled connection rarely makes). The
// bootstrap wait runs without m.mu, so the panel, Disconnect and the watchdog stay responsive.
// On success the routing is rebuilt once, moving the EU sites (and a chosen exit country) to Tor.
func (m *Manager) lateTorLoop(stopCh chan struct{}) {
	for _, wait := range lateTorWaits {
		select {
		case <-stopCh:
			return
		case <-time.After(wait):
		}
		m.mu.Lock()
		if !m.running || m.stopWatch != stopCh || procAlive(m.torCmd) || m.torBinPath == "" {
			m.mu.Unlock()
			return
		}
		cmd, logPath, exitedCh, err := m.spawnTorLocked(m.torBinPath, m.torBridge)
		m.mu.Unlock()
		if err != nil {
			slog.Warn("tor_late_start_failed", "err", err)
			continue
		}

		ok := waitTorBootstrap(logPath, exitedCh, stopCh, lateTorBootstrap)

		m.mu.Lock()
		if !m.running || m.stopWatch != stopCh || m.torCmd != cmd {
			// Disconnected, reconnected or Tor replaced (new identity) meanwhile: not ours anymore.
			m.mu.Unlock()
			return
		}
		if !ok {
			if cmd.Process != nil {
				_ = cmd.Process.Kill()
			}
			m.torCmd = nil
			m.mu.Unlock()
			slog.Info("tor_late_start_timeout")
			continue
		}
		m.torNeeded = true
		m.torRestarts++
		_, rErr := m.reloadRoutingLocked(m.routeCfg)
		m.mu.Unlock()
		if rErr != nil {
			slog.Warn("tor_late_reload_failed", "err", rErr)
		} else {
			slog.Info("tor_late_start_ok")
		}
		return
	}
}

// waitTorBootstrap waits for "Bootstrapped 100%" without holding any lock.
func waitTorBootstrap(logPath string, exitedCh <-chan error, stopCh <-chan struct{}, limit time.Duration) bool {
	deadline := time.NewTimer(limit)
	defer deadline.Stop()
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-stopCh:
			return false
		case <-exitedCh:
			return false
		case <-deadline.C:
			return false
		case <-ticker.C:
			if torBootstrapped(logPath) {
				return true
			}
		}
	}
}

func (m *Manager) TorPort() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	if procAlive(m.torCmd) {
		return m.torPort
	}
	return 0
}

func (m *Manager) RotateTorIdentity() (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.running {
		return "", errors.New("yeni Avrupa IP almak için önce güç düğmesine basıp bağlanmalısın")
	}
	torBin := m.findBin(filepath.Join("tor", "tor", "tor.exe"))
	if torBin == "" {
		return "", errors.New("bin/tor/tor/tor.exe bulunamadı")
	}
	if m.torCmd != nil && m.torCmd.Process != nil {
		_ = m.torCmd.Process.Kill()
		m.torCmd = nil
		time.Sleep(400 * time.Millisecond)
	}
	if err := m.startTorLocked(torBin, m.torBridge, nil); err != nil {
		return "", err
	}
	return "Yeni Avrupa çıkış IP'si alındı (Tor EU yenilendi).", nil
}

// applyExitCountryLocked restarts Tor with new ExitNodes when the exit country changed while
// connected. Starting Tor for the first time (profile without Tor) needs a full reconnect.
func (m *Manager) applyExitCountryLocked(cfg config.Config) (string, error) {
	if cfg.TorExitCountry == m.torExitCountry {
		return "", nil
	}
	if !procAlive(m.torCmd) {
		if cfg.TorExitCountry != "" {
			return "", errors.New("ülke çıkışı için Tor çalışmıyor; ayar kaydedildi, uygulamak için yeniden bağlan")
		}
		m.torExitCountry = ""
		return "", nil
	}
	torBin := m.findBin(filepath.Join("tor", "tor", "tor.exe"))
	if torBin == "" {
		return "", errors.New("bin/tor/tor/tor.exe bulunamadı")
	}
	prev := m.torExitCountry
	m.torExitCountry = cfg.TorExitCountry
	_ = m.torCmd.Process.Kill()
	m.torCmd = nil
	time.Sleep(400 * time.Millisecond)
	if err := m.startTorLocked(torBin, m.torBridge, nil); err != nil {
		m.torExitCountry = prev
		if rErr := m.startTorLocked(torBin, m.torBridge, nil); rErr != nil {
			return "", fmt.Errorf("tor yeni ülkeyle başlamadı (%v) ve önceki ayarla da açılamadı (%v)", err, rErr)
		}
		return "", fmt.Errorf("tor yeni ülkeyle başlamadı, önceki çıkış korunuyor: %v", err)
	}
	if cfg.TorExitCountry == "" {
		return "Çıkış ülkesi: Otomatik. ", nil
	}
	return fmt.Sprintf("Çıkış ülkesi: %s. ", strings.ToUpper(cfg.TorExitCountry)), nil
}

func (m *Manager) ReloadRouting(cfg config.Config) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.reloadRoutingLocked(cfg)
}

func (m *Manager) reloadRoutingLocked(cfg config.Config) (string, error) {
	if !m.running {
		return "Ayarlar kaydedildi (bağlandığında uygulanacak).", nil
	}
	sbBin := m.findBin("sing-box.exe")
	if sbBin == "" {
		return "", errors.New("bin/sing-box.exe bulunamadı")
	}
	countryMsg, err := m.applyExitCountryLocked(cfg)
	if err != nil {
		return "", err
	}

	telemetryAddr := m.telemetryAddr
	telemetrySecret := m.telemetrySecret
	if telemetryAddr == "" {
		telemetryAddr = pickLoopbackTelemetryAddr()
		telemetrySecret = generateTelemetrySecret()
	}
	cfgBytes, err := BuildSingBoxConfig(cfg, BuildOptions{
		WarpAvailable:      m.warpWG != nil || m.warpClient.Status().State == "Connected",
		WarpWG:             m.warpWG,
		TorAvailable:       procAlive(m.torCmd),
		IsAdmin:            IsAdmin(),
		MixedPort:          m.mixedPort,
		WarpPort:           m.warpPort,
		TorPort:            m.torPort,
		TelemetryAddr:      telemetryAddr,
		TelemetrySecret:    telemetrySecret,
		DirectProcessPaths: m.helperBinPaths(),
	})
	if err != nil {
		return "", err
	}

	sbCfgPath := filepath.Join(m.baseDir, "bin", "sing-box-active.json")
	if err := secfs.WritePrivateFile(sbCfgPath, cfgBytes); err != nil {
		return "", err
	}
	if chkOut, chkErr := runHidden(sbBin, "check", "-c", sbCfgPath).CombinedOutput(); chkErr != nil {
		return "", fmt.Errorf("sing-box yapılandırma doğrulaması başarısız: %s", strings.TrimSpace(string(chkOut)))
	}
	if m.sbCmd != nil && m.sbCmd.Process != nil {
		_ = m.sbCmd.Process.Kill()
		m.sbCmd = nil
		if m.sbLogFile != nil {
			_ = m.sbLogFile.Close()
			m.sbLogFile = nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	sbLogFile, err := newCappedFileWriter(filepath.Join(m.baseDir, "bin", "sing-box.log"), defaultMaxLogBytes)
	if err != nil {
		return "", err
	}
	if m.isAdmin {
		ensureSingBoxAllowRule(sbBin)
	}
	cmd := exec.Command(sbBin, "run", "-c", sbCfgPath)
	procutil.HideWindow(cmd)
	cmd.Stdout = sbLogFile
	cmd.Stderr = sbLogFile
	if err := cmd.Start(); err != nil {
		_ = sbLogFile.Close()
		return "", err
	}
	m.sbCmd = cmd
	m.sbLogFile = sbLogFile
	m.adBlockActive = cfg.AdBlockSpeed
	m.lanShareActive = cfg.ShareLANProxy && !cfg.BlockLAN
	if m.lanShareActive {
		if lanIP := detectPrimaryLANIPv4(); lanIP != "" {
			m.lanShareAddr = fmt.Sprintf("%s:%d", lanIP, m.mixedPort)
		}
	} else {
		m.lanShareAddr = ""
	}
	m.telemetryAddr = telemetryAddr
	m.telemetrySecret = telemetrySecret
	if m.traffic != nil && telemetryAddr != "" {
		m.traffic.Start(telemetryAddr, telemetrySecret)
	}
	FlushDNSCache()
	go func(c *exec.Cmd, f *cappedFileWriter) {
		_ = c.Wait()
		_ = f.Close()
	}(cmd, sbLogFile)
	m.routeCfg = cfg
	return countryMsg + "Kurallar kesintisiz yenilendi (Hot-Reload <1 sn)!", nil
}

// OpSeq changes whenever Start or Stop is called, so a background retry can tell whether the
// user (or anything else) acted on the engine since its own attempt.
func (m *Manager) OpSeq() uint64 { return m.opSeq.Load() }

func (m *Manager) Stop() {
	m.opSeq.Add(1)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopLocked()
}

func (m *Manager) EmergencyReset() {
	m.Stop()
	_ = DisableSystemProxy()
	_ = killswitch.Disable()
	FlushDNSCache()
}

// StopForHandoff stops the tunnel like Stop, but when the native WFP kill switch is engaged it
// keeps that dynamic session open and returns true: during an in-place update the outgoing
// instance stays fail-closed until the incoming one reports its own kill switch, then the caller
// releases it with killswitch.Disable. The netsh fallback changes global firewall policy and
// cannot be shared between two processes, so it is released here as usual.
func (m *Manager) StopForHandoff() (killSwitchHeld bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	keep := killswitch.IsActive() && killswitch.EngineMode() == "wfp-native"
	m.stopWithKillSwitchLocked(keep)
	return keep
}

func (m *Manager) stopLocked() {
	m.stopWithKillSwitchLocked(false)
}

func (m *Manager) stopWithKillSwitchLocked(keepKillSwitch bool) {
	if m.traffic != nil {
		m.traffic.Reset()
	}
	if m.stopWatch != nil {
		close(m.stopWatch)
		m.stopWatch = nil
	}
	_ = DisableSystemProxy()
	if !keepKillSwitch && (m.killSwitchActive || killswitch.IsActive()) {
		_ = killswitch.Disable()
	}
	m.killSwitchActive = false
	if m.sbCmd != nil && m.sbCmd.Process != nil {
		_ = m.sbCmd.Process.Kill()
		m.sbCmd = nil
	}
	if m.sbLogFile != nil {
		_ = m.sbLogFile.Close()
		m.sbLogFile = nil
	}
	if m.torCmd != nil && m.torCmd.Process != nil {
		_ = m.torCmd.Process.Kill()
		m.torCmd = nil
	}
	if m.torLogFile != nil {
		_ = m.torLogFile.Close()
		m.torLogFile = nil
	}
	if m.warpCLIUsed {
		_ = m.warpClient.Disconnect()
		m.warpCLIUsed = false
	}
	_ = os.Remove(filepath.Join(m.baseDir, "bin", "sing-box-active.json"))
	FlushDNSCache()
	m.running = false
	m.state = "Disconnected"
	m.warpWG = nil
	m.captureLayer = ""
	m.adBlockActive = false
	m.lanShareActive = false
	m.lanShareAddr = ""
	m.telemetryAddr = ""
	m.telemetrySecret = ""
	m.startedAt = time.Time{}
}

// TorGeoFiles returns the cached Tor consensus and Tor's IPv4 GeoIP file ("" when absent).
func (m *Manager) TorGeoFiles() (consensus, geoip string) {
	consensus = filepath.Join(m.baseDir, "bin", "tor_data", "cached-microdesc-consensus")
	if _, err := os.Stat(consensus); err != nil {
		consensus = ""
	}
	return consensus, m.findBin(filepath.Join("tor", "data", "geoip"))
}
