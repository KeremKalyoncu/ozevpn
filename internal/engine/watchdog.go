package engine

import (
	"fmt"
	"net"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"ozevpn/internal/procutil"
)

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
			cmd.Env = singBoxEnv()
			procutil.HideWindow(cmd)
			cmd.Stdout = sbLogFile
			cmd.Stderr = sbLogFile
			if err := cmd.Start(); err == nil {
				bindChild(cmd)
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
