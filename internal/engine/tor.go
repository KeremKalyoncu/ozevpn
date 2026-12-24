package engine

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/logfile"
	"ozevpn/internal/procutil"
	"ozevpn/internal/secfs"
)

// torSoleExitExtra extends Tor's Connect-time bootstrap budget when WARP is unavailable.
const torSoleExitExtra = 35 * time.Second

// lateTorWaits are the pauses before each background Tor attempt after Connect gave up on it.
var lateTorWaits = []time.Duration{10 * time.Second, 2 * time.Minute, 10 * time.Minute}

const lateTorBootstrap = 90 * time.Second

// wantsTor reports whether the profile uses Tor. An explicit exit country always needs Tor,
// whatever the profile (except a custom server).
func wantsTor(cfg config.Config) bool {
	useCustom := strings.TrimSpace(cfg.CustomServer) != "" && cfg.EngineProfile == "custom"
	return !useCustom && (cfg.EngineProfile == "tor_eu" || cfg.EngineProfile == "hybrid_eu" || cfg.TorExitCountry != "" ||
		cfg.UsesRoute(config.RouteEurope))
}

func (m *Manager) startTorLocked(torBin string, useBridge bool, warpReadyCh <-chan bool) error {
	cmd, logPath, exitedCh, err := m.spawnTorLocked(torBin, useBridge)
	if err != nil {
		return err
	}

	killStalledTor := func() {
		if m.torCmd == cmd && cmd.Process != nil {
			killChild(cmd)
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

	// The log of a Tor killed just now may still be open, and Windows cannot rotate an open file.
	if m.torLogFile != nil {
		_ = m.torLogFile.Close()
		m.torLogFile = nil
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
	bindChild(cmd)
	m.torCmd = cmd
	m.torLogFile = logFile
	exitedCh := make(chan error, 1)
	wait := trackChild(childTor, cmd)
	go func(f *logfile.Writer) {
		err := wait()
		_ = f.Close()
		exitedCh <- err
	}(logFile)
	return cmd, logPath, exitedCh, nil
}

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
				killChild(cmd)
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

// activeTorOutboundPort returns the port sing-box should dial for tor-eu (the lazy
// trigger port while in on-demand mode, otherwise the real Tor SOCKS5 port).
func (m *Manager) activeTorOutboundPort() int {
	if m.torLazyActive && m.lazyTor != nil && m.lazyTor.port > 0 {
		return m.lazyTor.port
	}
	return m.torPort
}

func (m *Manager) startLazyTorLocked(torBin string, useBridge bool, addLog func(string)) bool {
	if m.lazyTor != nil {
		m.lazyTor.close()
		m.lazyTor = nil
	}
	p := newLazyTorProxy(
		func() (int, error) {
			m.mu.Lock()
			defer m.mu.Unlock()
			if !m.running {
				return 0, errors.New("tunnel stopped")
			}
			if procAlive(m.torCmd) {
				return m.torPort, nil
			}
			m.torBinPath = torBin
			m.torBridge = useBridge
			if err := m.startTorLocked(torBin, useBridge, nil); err != nil {
				return 0, err
			}
			slog.Info("tor_lazy_woke", "port", m.torPort)
			return m.torPort, nil
		},
		func() {
			m.mu.Lock()
			defer m.mu.Unlock()
			if !m.running || !m.torLazyActive || m.torExitCountry != "" {
				return
			}
			if m.torCmd != nil && m.torCmd.Process != nil {
				killChild(m.torCmd)
				m.torCmd = nil
			}
			if m.torLogFile != nil {
				_ = m.torLogFile.Close()
				m.torLogFile = nil
			}
			slog.Info("tor_lazy_slept")
		},
		defaultLazyTorIdleTimeout,
	)
	port, err := p.start()
	if err != nil {
		addLog("Uyarı: Lazy Tor tetikleyicisi başlatılamadı: " + err.Error())
		return false
	}
	m.lazyTor = p
	// Set here, not by the caller: the sing-box config built next must already point at p.
	m.torLazyActive = true
	addLog(fmt.Sprintf("Avrupa Çıkış Motoru (Tor) RAM tasarrufu için beklemede — ilk AB isteğinde otomatik uyanır (127.0.0.1:%d).", port))
	return true
}

// RotateTorIdentity restarts Tor to obtain a new European exit circuit.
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
		killChild(m.torCmd)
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
			if m.torLazyActive {
				torBin := m.findBin(filepath.Join("tor", "tor", "tor.exe"))
				if torBin == "" {
					return "", errors.New("bin/tor/tor/tor.exe bulunamadı")
				}
				prev := m.torExitCountry
				m.torExitCountry = cfg.TorExitCountry
				if err := m.startTorLocked(torBin, m.torBridge, nil); err != nil {
					m.torExitCountry = prev
					return "", fmt.Errorf("tor seçilen ülkeyle başlatılamadı: %v", err)
				}
				m.torNeeded = true
				m.torLazyActive = false
				return fmt.Sprintf("Çıkış ülkesi: %s. ", strings.ToUpper(cfg.TorExitCountry)), nil
			}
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
	killChild(m.torCmd)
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

// TorGeoFiles returns the cached Tor consensus and Tor's IPv4 GeoIP file ("" when absent).
func (m *Manager) TorGeoFiles() (consensus, geoip string) {
	consensus = filepath.Join(m.baseDir, "bin", "tor_data", "cached-microdesc-consensus")
	if _, err := os.Stat(consensus); err != nil {
		consensus = ""
	}
	return consensus, m.findBin(filepath.Join("tor", "data", "geoip"))
}
