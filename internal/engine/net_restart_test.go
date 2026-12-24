package engine

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"ozevpn/internal/warp"
)

func TestRouteWatch(t *testing.T) {
	type reading struct {
		at      int // seconds
		route   string
		restart bool
		again   bool
	}
	cases := []struct {
		name  string
		start string
		reads []reading
	}{
		{"same network", "home", []reading{{5, "home", false, false}, {10, "home", false, false}}},
		{"new network restarts once", "home", []reading{
			{5, "phone", false, true}, {6, "phone", true, false}, {11, "phone", false, false}}},
		{"address still settling", "home", []reading{
			{5, "phone-169", false, true}, {6, "phone-10", false, true}, {7, "phone-10", true, false}}},
		{"blip back to the same route", "home", []reading{
			{5, "phone", false, true}, {6, "home", false, false}, {11, "home", false, false}}},
		{"offline alone never restarts", "home", []reading{{5, "", false, false}, {10, "", false, false}}},
		{"same network after offline", "home", []reading{
			{5, "", false, false}, {10, "home", false, true}, {11, "home", true, false}, {16, "home", false, false}}},
		{"started offline", "", []reading{{5, "home", false, true}, {6, "home", true, false}}},
		{"flapping is limited", "a", []reading{
			{5, "b", false, true}, {6, "b", true, false},
			{11, "a", false, true}, {12, "a", false, false},
			{25, "b", false, true}, {26, "b", true, false}}},
	}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var w routeWatch
			w.startedOn(c.start)
			for _, r := range c.reads {
				restart, again := w.due(r.route, base.Add(time.Duration(r.at)*time.Second))
				if restart != r.restart || again != r.again {
					t.Fatalf("at %ds on %q: restart=%v again=%v, want %v %v", r.at, r.route, restart, again, r.restart, r.again)
				}
			}
		})
	}
}

// watchedManager runs sing-box under the real watchdog, with the network reading replaced.
func watchedManager(t *testing.T, sbBin, cfgPath string, network *atomic.Value) *Manager {
	t.Helper()
	base := t.TempDir()
	if err := os.MkdirAll(filepath.Join(base, "bin"), 0o700); err != nil {
		t.Fatal(err)
	}
	m := NewManager(base, nil)
	m.readNet = func() (netSignature, bool) { return network.Load().(netSignature), true }
	m.lastNetSig, _ = m.readNet()
	m.routeWatch.startedOn(m.lastNetSig.route)
	m.sbBinPath, m.sbCfgPath, m.warpWG = sbBin, cfgPath, &warp.NativeWGProfile{}
	m.running = true
	m.mu.Lock()
	m.recoverProcessesLocked()
	m.mu.Unlock()
	stop := make(chan struct{})
	go m.watchdogLoop(stop, sbBin, cfgPath)
	// Not Stop: that would also switch off the developer's own Windows proxy setting.
	t.Cleanup(func() {
		close(stop)
		m.mu.Lock()
		defer m.mu.Unlock()
		m.running = false
		if m.sbCmd != nil {
			killChild(m.sbCmd)
		}
		if m.sbLogFile != nil {
			_ = m.sbLogFile.Close()
		}
		time.Sleep(300 * time.Millisecond) // Windows releases the log file with the process
	})
	return m
}

func (m *Manager) runningChild() *exec.Cmd {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sbCmd
}

func TestNetworkChangeRestartsSingBox(t *testing.T) {
	if testing.Short() {
		t.Skip("waits for the watchdog")
	}
	sbBin, err := filepath.Abs(filepath.Join("..", "..", "bin", "sing-box.exe"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(sbBin); err != nil {
		t.Skip("bin/sing-box.exe not present")
	}
	port := labPort(t, "tcp")
	cfg := labConfig(t, "watched.json", map[string]any{
		"log":       map[string]any{"level": "warn"},
		"inbounds":  []map[string]any{{"type": "mixed", "tag": "in", "listen": "127.0.0.1", "listen_port": port}},
		"outbounds": []map[string]any{{"type": "direct", "tag": "direct"}},
	})
	home := netSignature{addrs: "Wi-Fi=192.168.1.20/24", gateway: "192.168.1.1", route: "Wi-Fi|192.168.1.1|192.168.1.20"}
	var network atomic.Value
	network.Store(home)
	m := watchedManager(t, sbBin, cfg, &network)
	first := m.runningChild()
	if first == nil {
		t.Fatal("sing-box did not start")
	}

	// A virtual adapter (WSL, Docker) is a change in the log but no reason to cut a call.
	virtual := home
	virtual.addrs += ";vEthernet=172.20.0.1/20"
	network.Store(virtual)
	time.Sleep(8 * time.Second)
	if m.runningChild() != first {
		t.Fatal("a virtual adapter restarted sing-box")
	}

	network.Store(netSignature{addrs: "Wi-Fi=10.0.0.5/24", gateway: "10.0.0.1", route: "Wi-Fi|10.0.0.1|10.0.0.5"})
	changed := time.Now()
	for m.runningChild() == first {
		if time.Since(changed) > 10*time.Second {
			t.Fatal("sing-box kept running on the old network's session")
		}
		time.Sleep(50 * time.Millisecond)
	}
	second := m.runningChild()
	for {
		conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), time.Second)
		if err == nil {
			_ = conn.Close()
			break
		}
		if time.Since(changed) > 15*time.Second {
			t.Fatal("the restarted sing-box does not listen")
		}
	}
	t.Logf("new sing-box listens %.1fs after the change", time.Since(changed).Seconds())
	time.Sleep(7 * time.Second)
	if m.runningChild() != second {
		t.Fatal("one change must restart sing-box once")
	}
}
