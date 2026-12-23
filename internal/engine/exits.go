package engine

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/killswitch"
	"ozevpn/internal/logfile"
	"ozevpn/internal/procutil"
	"ozevpn/internal/secfs"
	"ozevpn/internal/warp"
)

type exitPrepResult struct {
	nativeWG       *warp.NativeWGProfile
	warpAvailable  bool
	warpCLIStarted bool
	torAvailable   bool
	torLazy        bool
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
	ks := m.killSwitch()
	if ws := ks.DefaultWarpServiceExe(); ws != "" {
		allowedBins = append(allowedBins, ws)
	}
	if exePath, err := os.Executable(); err == nil && exePath != "" {
		allowedBins = append(allowedBins, exePath)
	}
	if ksErr := ks.Enable(killswitch.Options{
		AllowedPrograms: allowedBins,
		BlockLAN:        cfg.BlockLAN,
	}); ksErr != nil {
		// Fail-closed: never connect unprotected when the user explicitly requested Kill Switch.
		msg := "Kill Switch etkinleştirilemedi (güvenlik gereği bağlantı durduruldu): " + ksErr.Error()
		addLog(msg)
		return errors.New(msg)
	}
	m.killSwitchActive = true
	if ks.EngineMode() == "wfp-native" {
		addLog("Dinamik WFP Kill Switch aktif (mevcut Allow kuralları dahil tüm çıkış yalıtıldı; ana süreç çökmesinde Windows BFE kilitlenmeyi önlemek için oturumu kapatır).")
	} else {
		addLog(fmt.Sprintf("Fail-Closed Kill Switch aktif (%s).", ks.EngineMode()))
	}
	return nil
}

func wantsLazyTor(cfg config.Config) bool {
	// warp_fast only wants Tor for a service pinned to Europe: let it sleep until that is used.
	return (cfg.EngineProfile == "hybrid_eu" || cfg.EngineProfile == "warp_fast") && cfg.TorExitCountry == ""
}

func (m *Manager) prepareExitsLocked(cfg config.Config, sbBin, torBin string, addLog func(string), appendLogs func([]string)) exitPrepResult {
	var res exitPrepResult
	useCustom := strings.TrimSpace(cfg.CustomServer) != "" && cfg.EngineProfile == "custom"
	useTorOnly := cfg.EngineProfile == "tor_eu"
	useWarpOnly := cfg.EngineProfile == "warp_fast"
	needWarp := (cfg.EngineProfile == "hybrid_eu" || useWarpOnly) && !useCustom && !useTorOnly
	needTor := wantsTor(cfg)
	preferLazyTor := needTor && wantsLazyTor(cfg) && torBin != ""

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

	if needTor && torBin != "" && !preferLazyTor {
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
			if err := m.startTorLocked(torBin, cfg.TorBridge, nil); err != nil {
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

	// In standard hybrid_eu mode, keep Tor sleeping (zero RAM) until an EU-locked domain is actually requested.
	if preferLazyTor && res.warpAvailable {
		if m.startLazyTorLocked(torBin, cfg.TorBridge, addLog) {
			res.torAvailable = true
			res.torLazy = true
		}
	}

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
	slog.Info("warp_endpoint_selected", "rtt_ms", res.RTTMs, "colo", res.Colo,
		"tested", res.TestedCount, "reachable", res.ReachableCount)
	coloLabel := res.Colo
	if coloLabel == "" {
		coloLabel = "WARP"
	}
	addLog(fmt.Sprintf("En hızlı WARP WireGuard ucu seçildi: %s:%d (%d ms · %s · %d/%d uç yanıt verdi).",
		res.Endpoint, res.Port, res.RTTMs, coloLabel, res.ReachableCount, res.TestedCount))
	return prof
}

func (m *Manager) tryExternalWarpCLI(cfg config.Config, addLog func(string), appendLogs func([]string)) bool {
	if m.warpClient == nil || !m.warpClient.Status().Installed {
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

// singBoxEnv returns the child environment with soft Go GC memory caps unless overridden.
func singBoxEnv() []string {
	env := os.Environ()
	hasMemLimit, hasGOGC := false, false
	for _, kv := range env {
		if strings.HasPrefix(kv, "GOMEMLIMIT=") {
			hasMemLimit = true
		} else if strings.HasPrefix(kv, "GOGC=") {
			hasGOGC = true
		}
	}
	if !hasMemLimit {
		env = append(env, "GOMEMLIMIT=48MiB")
	}
	if !hasGOGC {
		env = append(env, "GOGC=50")
	}
	return env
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
	cmd.Env = singBoxEnv()
	procutil.HideWindow(cmd)
	cmd.Stdout = sbLogFile
	cmd.Stderr = sbLogFile
	if err := cmd.Start(); err != nil {
		_ = sbLogFile.Close()
		return "", fmt.Errorf("sing-box başlatılamadı: %w", err)
	}
	bindChild(cmd)
	m.sbCmd = cmd
	m.sbLogFile = sbLogFile
	if m.isAdmin {
		unblockSingBoxInbound(sbBin)
	}

	doneCh := make(chan error, 1)
	wait := trackChild(childSingBox, cmd)
	go func(f *logfile.Writer) {
		err := wait()
		_ = f.Close()
		doneCh <- err
	}(sbLogFile)

	select {
	case err := <-doneCh:
		logOut, _ := os.ReadFile(sbLogPath)
		m.sbCmd = nil
		return "", fmt.Errorf("sing-box başlangıçta kapandı (%v): %s", err, RedactSecrets(strings.TrimSpace(string(logOut))))
	case <-time.After(1100 * time.Millisecond):
		return sbCfgPath, nil
	}
}
