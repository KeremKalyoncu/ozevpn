package engine

import (
	"log/slog"
	"os/exec"
	"path/filepath"
	"time"

	"ozevpn/internal/procutil"
)

// sleepGapThreshold is how much later than planned a watchdog tick must be to be recorded.
const sleepGapThreshold = 30 * time.Second

// sleepGap reports how much more wall-clock time than the timer period passed. Modern Standby
// may not send power messages, and the monotonic clock can stand still during sleep, so it is
// stripped before comparing.
func sleepGap(armed, fired time.Time, period time.Duration) (time.Duration, bool) {
	gap := fired.Round(0).Sub(armed.Round(0)) - period
	return gap, gap >= sleepGapThreshold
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
	if sig, ok := m.readNet(); ok {
		m.noteNetworkLocked(sig)
	}
	m.recoverProcessesLocked()
}

// restartForNetworkLocked gives WARP a fresh session on the new network. The Kill Switch has its
// own Windows session and stays up meanwhile.
func (m *Manager) restartForNetworkLocked() {
	slog.Info("tunnel_restart", "reason", "net_change")
	killChild(m.sbCmd)
	m.sbCmd = nil
	time.Sleep(250 * time.Millisecond)
	m.recoverProcessesLocked()
	FlushDNSCache()
}

func (m *Manager) recoverProcessesLocked() {
	if !procAlive(m.sbCmd) && m.sbBinPath != "" && m.sbCfgPath != "" {
		if m.sbLogFile != nil {
			_ = m.sbLogFile.Close()
			m.sbLogFile = nil
		}
		sbLogFile, err := newSingBoxLog(filepath.Join(m.baseDir, "bin", "sing-box.log"))
		if err != nil {
			slog.Warn("child_restart_failed", "child", childSingBox, "error", err)
		} else {
			cmd := exec.Command(m.sbBinPath, "run", "-c", m.sbCfgPath)
			cmd.Env = singBoxEnv()
			procutil.HideWindow(cmd)
			cmd.Stdout = sbLogFile
			cmd.Stderr = sbLogFile
			if err := cmd.Start(); err == nil {
				bindChild(cmd)
				m.sbCmd = cmd
				m.sbLogFile = sbLogFile
				m.watchdogRestarts++
				slog.Info("child_restart", "child", childSingBox, "count", m.watchdogRestarts)
				wait := trackChild(childSingBox, cmd)
				go func(f *singBoxLog) {
					_ = wait()
					_ = f.Close()
				}(sbLogFile)
			} else {
				_ = sbLogFile.Close()
				slog.Warn("child_restart_failed", "child", childSingBox, "error", err)
			}
		}
	}
	if m.torNeeded && !procAlive(m.torCmd) && m.torBinPath != "" {
		if m.torLogFile != nil {
			_ = m.torLogFile.Close()
			m.torLogFile = nil
		}
		if err := m.startTorLocked(m.torBinPath, m.torBridge, nil); err != nil {
			slog.Warn("child_restart_failed", "child", childTor, "error", err)
		} else {
			m.torRestarts++
			slog.Info("child_restart", "child", childTor, "count", m.torRestarts)
		}
	}
}

func (m *Manager) watchdogLoop(stopCh chan struct{}, sbBin, sbCfgPath string) {
	backoff := 5 * time.Second
	const maxBackoff = 60 * time.Second
	timer := time.NewTimer(backoff)
	defer timer.Stop()
	period, armed := backoff, time.Now()
	for {
		select {
		case <-stopCh:
			return
		case <-timer.C:
			if gap, ok := sleepGap(armed, time.Now(), period); ok {
				slog.Info("sleep_gap", "gap_s", int64(gap.Seconds()))
			}
			// Outside the lock: enumerating adapters must not stall the panel.
			sig, sigOK := m.readNet()
			m.mu.Lock()
			if !m.running {
				m.mu.Unlock()
				return
			}
			// Detect physical network/Wi-Fi switch and flush stale OS DNS records
			if sigOK && m.noteNetworkLocked(sig) {
				FlushDNSCache()
			}
			restart, again := false, false
			if sigOK {
				restart, again = m.routeWatch.due(sig.route, time.Now())
			}
			sbDead := !procAlive(m.sbCmd)
			torDead := m.torNeeded && !procAlive(m.torCmd)
			if restart && !sbDead && m.warpWG != nil {
				m.restartForNetworkLocked()
				backoff = 5 * time.Second
			} else if sbDead || torDead {
				m.sbBinPath = sbBin
				m.sbCfgPath = sbCfgPath
				m.recoverProcessesLocked()
				if sbDead && sigOK {
					m.routeWatch.startedOn(sig.route)
				}
				backoff *= 2
				if backoff > maxBackoff {
					backoff = maxBackoff
				}
			} else {
				backoff = 5 * time.Second
			}
			m.mu.Unlock()
			period = backoff
			if again {
				period = netSettle
			}
			armed = time.Now()
			timer.Reset(period)
		}
	}
}
