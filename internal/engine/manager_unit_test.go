package engine

import (
	"errors"
	"os"
	"strings"
	"testing"

	"ozevpn/internal/config"
	"ozevpn/internal/killswitch"
	"ozevpn/internal/warp"
)

type fakeWarp struct {
	statusInfo      warp.StatusInfo
	binDir          string
	applyLogs       []string
	applyErr        error
	disconnectErr   error
	disconnectCalls int
}

func (f *fakeWarp) Status() warp.StatusInfo { return f.statusInfo }
func (f *fakeWarp) BinaryDir() string       { return f.binDir }
func (f *fakeWarp) ApplyAndConnect(cfg config.Config) ([]string, error) {
	return f.applyLogs, f.applyErr
}
func (f *fakeWarp) Disconnect() error {
	f.disconnectCalls++
	return f.disconnectErr
}

type fakeKillSwitch struct {
	active       bool
	mode         string
	enableErr    error
	disableErr   error
	enableCalls  int
	disableCalls int
	lastOpts     killswitch.Options
	warpSvcExe   string
}

func (f *fakeKillSwitch) Enable(opts killswitch.Options) error {
	f.enableCalls++
	f.lastOpts = opts
	if f.enableErr != nil {
		return f.enableErr
	}
	f.active = true
	return nil
}

func (f *fakeKillSwitch) Disable() error {
	f.disableCalls++
	f.active = false
	return f.disableErr
}

func (f *fakeKillSwitch) IsActive() bool                { return f.active }
func (f *fakeKillSwitch) EngineMode() string            { return f.mode }
func (f *fakeKillSwitch) DefaultWarpServiceExe() string { return f.warpSvcExe }

func newTestManager(dir string, wc WarpController, ks KillSwitchController) *Manager {
	m := NewManager(dir, wc)
	m.ks = ks
	return m
}

func TestManagerKillSwitchFailClosedOnEnableError(t *testing.T) {
	dir := t.TempDir()
	ks := &fakeKillSwitch{
		mode:      "wfp-native",
		enableErr: errors.New("bfe denied"),
	}
	m := newTestManager(dir, &fakeWarp{}, ks)

	cfg := config.DefaultConfig()
	cfg.KillSwitch = true
	cfg.BlockLAN = true

	var logs []string
	err := m.enableKillSwitchIfNeeded(cfg, true, `C:\bin\sing-box.exe`, `C:\bin\tor.exe`, func(s string) {
		logs = append(logs, s)
	})
	if err == nil || !strings.Contains(err.Error(), "bfe denied") {
		t.Fatalf("expected fail-closed killswitch error, got %v", err)
	}
	if m.killSwitchActive || ks.active {
		t.Fatal("kill switch must stay inactive when Enable fails")
	}
	if ks.enableCalls != 1 || !ks.lastOpts.BlockLAN {
		t.Fatalf("unexpected enable calls/opts: calls=%d opts=%+v", ks.enableCalls, ks.lastOpts)
	}
	if len(logs) == 0 {
		t.Fatal("expected diagnostic log entry when Enable fails")
	}
}

func TestManagerStopForHandoffKeepsWFPReleasesNetsh(t *testing.T) {
	dir := t.TempDir()
	// 1. Native WFP active session must stay held across handoff
	ksWFP := &fakeKillSwitch{active: true, mode: "wfp-native"}
	mWFP := newTestManager(dir, &fakeWarp{}, ksWFP)
	mWFP.killSwitchActive = true
	if held := mWFP.StopForHandoff(); !held {
		t.Fatal("expected StopForHandoff()=true for active wfp-native kill switch")
	}
	if ksWFP.disableCalls != 0 || !ksWFP.active {
		t.Fatalf("expected wfp-native kill switch to remain active without Disable(), calls=%d active=%v", ksWFP.disableCalls, ksWFP.active)
	}

	// 2. Netsh fallback cannot be shared and must be released on handoff
	ksNetsh := &fakeKillSwitch{active: true, mode: "netsh"}
	mNetsh := newTestManager(dir, &fakeWarp{}, ksNetsh)
	mNetsh.killSwitchActive = true
	if held := mNetsh.StopForHandoff(); held {
		t.Fatal("expected StopForHandoff()=false for netsh kill switch")
	}
	if ksNetsh.disableCalls != 1 || ksNetsh.active {
		t.Fatalf("expected netsh kill switch to be disabled on handoff, calls=%d active=%v", ksNetsh.disableCalls, ksNetsh.active)
	}
}

func TestManagerEmergencyResetDisablesKillSwitch(t *testing.T) {
	ks := &fakeKillSwitch{active: true, mode: "wfp-native"}
	wc := &fakeWarp{}
	m := newTestManager(t.TempDir(), wc, ks)
	m.killSwitchActive = true
	m.warpCLIUsed = true

	m.EmergencyReset()

	if ks.disableCalls < 1 || ks.active {
		t.Fatalf("expected EmergencyReset to disable kill switch, calls=%d active=%v", ks.disableCalls, ks.active)
	}
	if wc.disconnectCalls != 1 {
		t.Fatalf("expected EmergencyReset to disconnect warp CLI when used, calls=%d", wc.disconnectCalls)
	}
}

func TestManagerStatusReflectsWarpAndKillSwitch(t *testing.T) {
	ks := &fakeKillSwitch{active: true, mode: "wfp-native"}
	wc := &fakeWarp{binDir: `C:\Program Files\Cloudflare\Cloudflare WARP`}
	m := newTestManager(t.TempDir(), wc, ks)

	st := m.Status()
	if !st.KillSwitchActive {
		t.Fatal("expected Status().KillSwitchActive=true from KillSwitchController")
	}
	if !st.WarpInstalled {
		t.Fatal("expected Status().WarpInstalled=true from WarpController")
	}
}

func TestSingBoxEnvDefaultsAndOverrides(t *testing.T) {
	t.Setenv("GOMEMLIMIT", "dummy")
	t.Setenv("GOGC", "dummy")
	_ = os.Unsetenv("GOMEMLIMIT")
	_ = os.Unsetenv("GOGC")

	has := func(env []string, want string) bool {
		for _, kv := range env {
			if kv == want {
				return true
			}
		}
		return false
	}

	defEnv := singBoxEnv()
	if !has(defEnv, "GOMEMLIMIT=48MiB") || !has(defEnv, "GOGC=50") {
		t.Fatalf("expected default GOMEMLIMIT=48MiB and GOGC=50 in singBoxEnv, got: %v", defEnv)
	}

	t.Setenv("GOMEMLIMIT", "128MiB")
	t.Setenv("GOGC", "100")
	ovEnv := singBoxEnv()
	if !has(ovEnv, "GOMEMLIMIT=128MiB") || !has(ovEnv, "GOGC=100") {
		t.Fatalf("expected overridden values preserved, got: %v", ovEnv)
	}
	if has(ovEnv, "GOMEMLIMIT=48MiB") || has(ovEnv, "GOGC=50") {
		t.Fatalf("must not append defaults when already set: %v", ovEnv)
	}
}

func TestManagerStopClearsLastError(t *testing.T) {
	m := newTestManager(t.TempDir(), &fakeWarp{}, &fakeKillSwitch{})

	m.mu.Lock()
	err := m.failStartLocked("WARP çıkışı yanıt vermedi")
	m.mu.Unlock()
	if err == nil {
		t.Fatal("expected failStartLocked to return an error")
	}
	if got := m.Status().LastError; got != "WARP çıkışı yanıt vermedi" {
		t.Fatalf("expected LastError to be preserved after failed start, got %q", got)
	}

	m.Stop()

	if got := m.Status().LastError; got != "" {
		t.Fatalf("expected Stop to clear Status().LastError, got %q", got)
	}
	m.snapMu.RLock()
	snapErr := m.lastSnap.LastError
	m.snapMu.RUnlock()
	if snapErr != "" {
		t.Fatalf("expected Stop to clear snapshot LastError, got %q", snapErr)
	}
}
