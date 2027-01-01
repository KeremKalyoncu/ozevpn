package engine

import (
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/logfile"
	"ozevpn/internal/procutil"
	"ozevpn/internal/secfs"
	"ozevpn/internal/warp"
	"ozevpn/internal/winapi"
)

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
	TorLazy          bool   `json:"tor_lazy,omitempty"`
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
	// DPIState is set in DPI mode only: "probing", "direct" (every target opens on the local line),
	// "partial" (DPITunneled groups use the tunnel) or "offline" (the probe could not reach anything).
	DPIState    string   `json:"dpi_state,omitempty"`
	DPITunneled []string `json:"dpi_tunneled,omitempty"`
}

type Manager struct {
	opSeq            atomic.Uint64 // bumped by every Start/Stop call (see OpSeq)
	mu               sync.Mutex
	snapMu           sync.RWMutex
	lastSnap         EngineState
	baseDir          string
	warpClient       WarpController
	ks               KillSwitchController
	warpWG           *warp.NativeWGProfile
	warpCLIUsed      bool
	torCmd           *exec.Cmd
	torLogFile       *logfile.Writer
	sbCmd            *exec.Cmd
	sbLogFile        *singBoxLog
	running          bool
	isAdmin          bool
	killSwitchActive bool
	torNeeded        bool
	torLazyActive    bool
	probeProxies     map[config.Route]*url.URL
	lazyTor          *lazyTorProxy
	torBinPath       string
	sbBinPath        string
	sbCfgPath        string
	lastNetSig       netSignature
	readNet          func() (netSignature, bool)
	routeWatch       routeWatch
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
	flows            *flowMonitor
	torBridge        bool
	torExitCountry   string // "" = automatic (EU exit pool); else ISO alpha-2, validated by config
	startedAt        time.Time
	lastErr          string
	mixedPort        int
	torPort          int
	warpPort         int
	stopWatch        chan struct{}
	routeCfg         config.Config // config the running sing-box was built from (Start/ReloadRouting)
	dpiState         string        // DPI mode only: "probing", "direct", "partial" or "offline"
	dpiTunnel        []string      // DPI targets moved to the tunnel by the probe
	dpiTunneled      []string      // names of those groups, for the panel
}

func NewManager(baseDir string, wc WarpController) *Manager {
	return &Manager{
		baseDir:    baseDir,
		warpClient: wc,
		ks:         systemKillSwitch{},
		isAdmin:    IsAdmin(),
		state:      "Disconnected",
		mixedPort:  defaultMixedPort,
		torPort:    defaultTorPort,
		warpPort:   defaultWarpPort,
		traffic:    newTrafficTracker(),
		flows:      newFlowMonitor(),
		readNet:    currentNetSignature,
	}
}

// CleanupStaleOnBoot ends sing-box/Tor left by an earlier run. It matches every OzeVPN runtime
// folder, a running installed copy included, so only the app's own startup may call it: as part
// of NewManager it made "go test" cut the developer's live connection.
func (m *Manager) CleanupStaleOnBoot() {
	if runtime.GOOS != "windows" {
		return
	}
	if IsSystemProxyPointingTo(m.mixedPort) {
		_ = DisableSystemProxy()
	}
	// sing-box/Tor run in a kill-on-close job object (bindChild), so they end with OzeVPN. This
	// sweep only catches leftovers of versions before that, from any runtime\<hash> folder
	// (%LOCALAPPDATA% or next to the exe), plus a dev build's bin\ copies.
	KillRuntimeOrphans()
	if sb := m.findBin("sing-box.exe"); sb != "" {
		KillProcessByExactPath(sb)
	}
	if tor := m.findBin(filepath.Join("tor", "tor", "tor.exe")); tor != "" {
		KillProcessByExactPath(tor)
	}
	if m.isAdmin {
		// Rules for runtime folders of older versions; wait for embedded's prune to delete them.
		// Stale rules only appear when a new version replaces the runtime folder, so the scan
		// (a slow walk over every firewall rule) runs once per runtime folder, not every start.
		marker := filepath.Join(m.baseDir, ".fwclean")
		if _, err := os.Stat(marker); err != nil {
			go func() {
				time.Sleep(time.Minute)
				if RemoveStaleRuntimeFirewallRules() == nil {
					_ = os.WriteFile(marker, nil, 0o600)
				}
			}()
		}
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

// findBin looks for a runtime binary only under the engine's base directory (the verified
// runtime folder, or the source tree in a dev build). It never falls back to the working
// directory: OzeVPN runs as administrator, and a .\bin\sing-box.exe in whatever folder it was
// started from must not be executed.
func (m *Manager) findBin(rel string) string {
	c := filepath.Join(m.baseDir, "bin", rel)
	if _, err := os.Stat(c); err != nil {
		return ""
	}
	abs, err := filepath.Abs(c)
	if err != nil {
		return ""
	}
	return abs
}

// bindChild ties a started sing-box/Tor process to OzeVPN's lifetime (kill-on-close job).
func bindChild(cmd *exec.Cmd) {
	if err := winapi.BindToParent(cmd); err != nil {
		slog.Warn("job_bind_failed", "error", err.Error())
	}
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
		KillSwitchActive: m.killSwitchActive || m.killSwitch().IsActive(),
		SingBoxReady:     m.findBin("sing-box.exe") != "",
		SingBoxAlive:     procAlive(m.sbCmd),
		TorReady:         m.findBin(filepath.Join("tor", "tor", "tor.exe")) != "",
		TorAlive:         procAlive(m.torCmd),
		TorLazy:          m.torLazyActive,
		TorBridgeReady:   m.findBin(filepath.Join("tor", "tor", "pluggable_transports", "lyrebird.exe")) != "",
		WarpInstalled:    (m.warpClient != nil && m.warpClient.BinaryDir() != "") || m.warpWG != nil,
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
	if m.running {
		st.DPIState = m.dpiState
		st.DPITunneled = m.dpiTunneled
	}
	m.snapMu.Lock()
	m.lastSnap = st
	m.snapMu.Unlock()
	return st
}

func (m *Manager) Start(cfg config.Config) (_ []string, startErr error) {
	m.opSeq.Add(1)
	m.mu.Lock()
	defer m.mu.Unlock()

	began := time.Now()
	defer func() {
		if startErr != nil {
			slog.Warn("connect_failed", "error", startErr, "duration_ms", time.Since(began).Milliseconds())
		}
	}()
	m.logDisconnectLocked("reconnect")
	m.stopLocked()
	m.state = "Connecting"
	m.lastErr = ""
	m.torBridge = cfg.TorBridge
	m.torExitCountry = cfg.TorExitCountry
	m.snapMu.Lock()
	m.lastSnap.State = "Connecting"
	m.lastSnap.Running = false
	m.lastSnap.LastError = ""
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
		m.snapMu.Lock()
		m.lastSnap.State = "Disconnected"
		m.lastSnap.Running = false
		m.lastSnap.LastError = m.lastErr
		m.snapMu.Unlock()
		return logs, errors.New(m.lastErr)
	}

	torBin := m.findBin(filepath.Join("tor", "tor", "tor.exe"))
	if cfg.EngineProfile == "" {
		cfg.EngineProfile = "hybrid_eu"
	}
	slog.Info("connect_start", "mode", cfg.Mode, "profile", cfg.EngineProfile)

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
	probeProxies := newProbeProxies()
	cfgBytes, err := BuildSingBoxConfig(cfg, BuildOptions{
		ProbeProxies:       probeProxies,
		WarpAvailable:      prep.warpAvailable,
		WarpWG:             prep.nativeWG,
		TorAvailable:       prep.torAvailable,
		IsAdmin:            admin,
		MixedPort:          m.mixedPort,
		WarpPort:           m.warpPort,
		TorPort:            m.activeTorOutboundPort(),
		TelemetryAddr:      telemetryAddr,
		TelemetrySecret:    telemetrySecret,
		DirectProcessPaths: m.helperBinPaths(),
	})
	if err != nil {
		return logs, m.failStartLocked(err.Error())
	}
	dpi := cfg.Mode == config.ModeDPIBypass
	if dpi {
		addLog("Türk IP · Tam Hız modu: trafik tünele girmez; engelli siteler DPI kırıcıyla doğrudan açılır, açılmayanlar otomatik tünele alınır.")
		if goodbyeDPIRunning() {
			addLog("GoodbyeDPI da açık: bu mod aynı işi yapıyor, ikisine birden gerek yok; GoodbyeDPI'ı kapatabilirsin.")
		}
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
	if m.flows != nil {
		m.flows.Start(telemetryAddr, telemetrySecret)
	}
	m.warpWG = prep.nativeWG
	m.warpCLIUsed = prep.warpCLIStarted
	m.torNeeded = prep.torAvailable && !prep.torLazy
	m.probeProxies = probeProxiesIn(cfgBytes, probeProxies)
	m.torBinPath = torBin
	m.sbBinPath = sbBin
	m.sbCfgPath = sbCfgPath
	m.lastNetSig, _ = m.readNet()
	m.routeWatch = routeWatch{}
	m.routeWatch.startedOn(m.lastNetSig.route)
	m.startedAt = time.Now()
	m.stopWatch = make(chan struct{})
	m.routeCfg = cfg
	go m.watchdogLoop(m.stopWatch, sbBin, sbCfgPath)
	if dpi {
		m.dpiState = "probing"
		go m.dpiProbeLoop(m.stopWatch, cfg, m.mixedPort)
	}
	if wantsTor(cfg) && !prep.torAvailable && torBin != "" {
		addLog("Avrupa Çıkış Motoru (Tor) bağlantıdan sonra arka planda yeniden denenecek.")
		go m.lateTorLoop(m.stopWatch)
	}

	slog.Info("connect_ok", "duration_ms", time.Since(began).Milliseconds(), "reason", exitKind(cfg, prep))
	addLog("OzeVPN v6 (sing-box + DoH + 4K Hız Bypass + Hız Kalkanı) aktif!")
	return logs, nil
}

// exitKind names what carries tunneled traffic for this connection.
func exitKind(cfg config.Config, prep exitPrepResult) string {
	switch {
	case cfg.EngineProfile == "custom" && strings.TrimSpace(cfg.CustomServer) != "":
		return "custom"
	case prep.nativeWG != nil:
		return "warp_wg"
	case prep.warpCLIStarted:
		return "warp_cli"
	case prep.torAvailable:
		return "tor"
	}
	return "none"
}

func (m *Manager) logDisconnectLocked(reason string) {
	if m.running {
		slog.Info("disconnect", "reason", reason)
	}
}

func (m *Manager) failStartLocked(msg string) error {
	m.stopLocked()
	m.state = "Disconnected"
	m.lastErr = msg
	m.snapMu.Lock()
	m.lastSnap.State = "Disconnected"
	m.lastSnap.Running = false
	m.lastSnap.LastError = msg
	m.snapMu.Unlock()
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

func (m *Manager) ReloadRouting(cfg config.Config) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.reloadRoutingLocked(cfg)
}

func (m *Manager) reloadRoutingLocked(cfg config.Config) (_ string, reloadErr error) {
	if !m.running {
		return "Ayarlar kaydedildi (bağlandığında uygulanacak).", nil
	}
	// A reload restarts sing-box and cuts live calls, so it is part of the evidence.
	began := time.Now()
	defer func() {
		if reloadErr != nil {
			slog.Warn("routing_reload_failed", "error", reloadErr)
		} else {
			slog.Info("routing_reload", "duration_ms", time.Since(began).Milliseconds())
		}
	}()
	sbBin := m.findBin("sing-box.exe")
	if sbBin == "" {
		return "", errors.New("bin/sing-box.exe bulunamadı")
	}
	countryMsg, err := m.applyExitCountryLocked(cfg)
	if err != nil {
		return "", err
	}
	dpi := cfg.Mode == config.ModeDPIBypass
	// Entering DPI mode or editing its targets starts a fresh probe, and it must test the
	// fragmented direct route: earlier failures would otherwise be probed through the tunnel.
	reprobe := dpi && (m.routeCfg.Mode != config.ModeDPIBypass ||
		!slices.Equal(dpiTargets(m.routeCfg), dpiTargets(cfg)))
	if reprobe || !dpi {
		m.dpiTunnel, m.dpiTunneled, m.dpiState = nil, nil, ""
	}

	telemetryAddr := m.telemetryAddr
	telemetrySecret := m.telemetrySecret
	if telemetryAddr == "" {
		telemetryAddr = pickLoopbackTelemetryAddr()
		telemetrySecret = generateTelemetrySecret()
	}
	probeProxies := newProbeProxies()
	cfgBytes, err := BuildSingBoxConfig(cfg, BuildOptions{
		ProbeProxies:       probeProxies,
		WarpAvailable:      m.warpWG != nil || (m.warpClient != nil && m.warpClient.Status().State == "Connected"),
		WarpWG:             m.warpWG,
		TorAvailable:       procAlive(m.torCmd) || m.torLazyActive,
		IsAdmin:            IsAdmin(),
		MixedPort:          m.mixedPort,
		WarpPort:           m.warpPort,
		TorPort:            m.activeTorOutboundPort(),
		TelemetryAddr:      telemetryAddr,
		TelemetrySecret:    telemetrySecret,
		DirectProcessPaths: m.helperBinPaths(),
		DPITunnelDomains:   m.dpiTunnel,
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
		killChild(m.sbCmd)
		m.sbCmd = nil
		if m.sbLogFile != nil {
			_ = m.sbLogFile.Close()
			m.sbLogFile = nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	sbLogFile, err := newSingBoxLog(filepath.Join(m.baseDir, "bin", "sing-box.log"))
	if err != nil {
		return "", err
	}
	if m.isAdmin {
		ensureSingBoxAllowRule(sbBin)
	}
	cmd := exec.Command(sbBin, "run", "-c", sbCfgPath)
	cmd.Env = singBoxEnv()
	procutil.HideWindow(cmd)
	cmd.Stdout = sbLogFile
	cmd.Stderr = sbLogFile
	if err := cmd.Start(); err != nil {
		_ = sbLogFile.Close()
		return "", err
	}
	bindChild(cmd)
	m.sbCmd = cmd
	m.sbLogFile = sbLogFile
	m.probeProxies = probeProxiesIn(cfgBytes, probeProxies)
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
	if m.flows != nil {
		m.flows.Start(telemetryAddr, telemetrySecret)
	}
	FlushDNSCache()
	wait := trackChild(childSingBox, cmd)
	go func(f *singBoxLog) {
		_ = wait()
		_ = f.Close()
	}(sbLogFile)
	m.routeCfg = cfg
	if reprobe && m.stopWatch != nil {
		m.dpiState = "probing"
		go m.dpiProbeLoop(m.stopWatch, cfg, m.mixedPort)
	}
	return countryMsg + "Kurallar kesintisiz yenilendi (Hot-Reload <1 sn)!", nil
}

// OpSeq changes whenever Start or Stop is called, so a background retry can tell whether the
// user (or anything else) acted on the engine since its own attempt.
func (m *Manager) OpSeq() uint64 { return m.opSeq.Load() }

func (m *Manager) Stop() {
	m.opSeq.Add(1)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.logDisconnectLocked("user")
	m.stopLocked()
}

func (m *Manager) EmergencyReset() {
	m.Stop()
	_ = DisableSystemProxy()
	_ = m.killSwitch().Disable()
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
	ks := m.killSwitch()
	keep := ks.IsActive() && ks.EngineMode() == "wfp-native"
	m.logDisconnectLocked("handoff")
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
	if m.flows != nil {
		m.flows.Stop()
	}
	if m.stopWatch != nil {
		close(m.stopWatch)
		m.stopWatch = nil
	}
	_ = DisableSystemProxy()
	ks := m.killSwitch()
	if !keepKillSwitch && (m.killSwitchActive || ks.IsActive()) {
		_ = ks.Disable()
	}
	m.killSwitchActive = false
	if m.sbCmd != nil && m.sbCmd.Process != nil {
		killChild(m.sbCmd)
		m.sbCmd = nil
	}
	if m.sbLogFile != nil {
		_ = m.sbLogFile.Close()
		m.sbLogFile = nil
	}
	if m.torCmd != nil && m.torCmd.Process != nil {
		killChild(m.torCmd)
		m.torCmd = nil
	}
	if m.torLogFile != nil {
		_ = m.torLogFile.Close()
		m.torLogFile = nil
	}
	if m.lazyTor != nil {
		m.lazyTor.close()
		m.lazyTor = nil
	}
	m.torLazyActive = false
	m.torNeeded = false
	if m.warpCLIUsed && m.warpClient != nil {
		_ = m.warpClient.Disconnect()
		m.warpCLIUsed = false
	}
	_ = os.Remove(filepath.Join(m.baseDir, "bin", "sing-box-active.json"))
	FlushDNSCache()
	m.running = false
	m.state = "Disconnected"
	m.lastErr = ""
	m.snapMu.Lock()
	m.lastSnap.State = "Disconnected"
	m.lastSnap.Running = false
	m.lastSnap.LastError = ""
	m.snapMu.Unlock()
	m.warpWG = nil
	m.captureLayer = ""
	m.adBlockActive = false
	m.lanShareActive = false
	m.lanShareAddr = ""
	m.telemetryAddr = ""
	m.telemetrySecret = ""
	m.startedAt = time.Time{}
	m.dpiState, m.dpiTunnel, m.dpiTunneled = "", nil, nil
}
