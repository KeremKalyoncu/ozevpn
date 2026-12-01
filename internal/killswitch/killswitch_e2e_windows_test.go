//go:build windows && integration

// Opt-in, host-mutating leak test for the fail-closed Kill Switch.
//
// It simulates the "tunnel dropped" state (Kill Switch engaged, no OzeVPN TUN adapter up)
// and proves that direct IPv4/IPv6 TCP and plain DNS from a non-allowlisted process cannot
// leave the machine, while loopback and an allowlisted program still work.
//
// Run ONLY on a disposable/test Windows machine from an elevated shell:
//
//	$env:OZEVPN_E2E = "1"; go test -count=1 -tags integration -run TestE2E -v ./internal/killswitch/
//
// Safety: the test requires the native WFP backend, whose dynamic session is removed by
// Windows (BFE) automatically if this test process dies. If only the netsh fallback is
// available (which changes persistent firewall policy), the test disables it and skips.
package killswitch

import (
	"context"
	"encoding/binary"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ozevpn/internal/procutil"
)

const (
	e2eV4Target  = "1.1.1.1:443"
	e2eV6Target  = "[2606:4700:4700::1111]:443"
	e2eDNSv4     = "1.1.1.1:53"
	e2eDNSv4Alt  = "8.8.8.8:53"
	e2eDNSv6     = "[2606:4700:4700::1111]:53"
	e2eDialLimit = 3 * time.Second
)

func requireE2E(t *testing.T) {
	t.Helper()
	if os.Getenv("OZEVPN_E2E") != "1" {
		t.Skip("set OZEVPN_E2E=1 to run host-mutating Kill Switch leak tests")
	}
	// High (S-1-16-12288) or System (S-1-16-16384) integrity level == elevated token.
	// Unlike `net session`, this does not depend on the LanmanServer service running.
	cmd := exec.Command(procutil.System32("whoami.exe"), "/groups")
	procutil.HideWindow(cmd)
	out, err := cmd.Output()
	if err != nil {
		t.Skipf("cannot determine elevation via whoami /groups: %v", err)
	}
	if !strings.Contains(string(out), "S-1-16-12288") && !strings.Contains(string(out), "S-1-16-16384") {
		t.Skip("Kill Switch leak test requires an elevated (Administrator) shell")
	}
}

func tcpReachable(addr string) bool {
	conn, err := net.DialTimeout("tcp", addr, e2eDialLimit)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// dnsAnswers sends a minimal A query for example.com over plain UDP and reports whether any reply arrived.
func dnsAnswers(network, server string) bool {
	conn, err := net.DialTimeout(network, server, e2eDialLimit)
	if err != nil {
		return false
	}
	defer conn.Close()
	q := make([]byte, 12)
	binary.BigEndian.PutUint16(q[0:], 0x0e5e)
	binary.BigEndian.PutUint16(q[2:], 0x0100) // standard query, recursion desired
	binary.BigEndian.PutUint16(q[4:], 1)      // QDCOUNT
	for _, label := range []string{"example", "com"} {
		q = append(q, byte(len(label)))
		q = append(q, label...)
	}
	q = append(q, 0, 0, 1, 0, 1) // root, QTYPE=A, QCLASS=IN
	_ = conn.SetDeadline(time.Now().Add(e2eDialLimit))
	if _, err := conn.Write(q); err != nil {
		return false
	}
	buf := make([]byte, 512)
	n, err := conn.Read(buf)
	return err == nil && n >= 12
}

// allowlistedCurlReaches runs System32\curl.exe (an allowlisted program) against the IPv4 target.
func allowlistedCurlReaches(curl string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, curl, "-sS", "-o", "NUL", "--max-time", "8", "https://1.1.1.1/cdn-cgi/trace")
	procutil.HideWindow(cmd)
	return cmd.Run() == nil
}

func noStaleNetshRules() bool {
	mu.Lock()
	defer mu.Unlock()
	return !hasStaleRulesLocked()
}

func TestE2EKillSwitchBlocksLeaksWhenTunnelDown(t *testing.T) {
	requireE2E(t)

	// Baseline: without the Kill Switch the network must work, otherwise the test proves nothing.
	if IsActive() {
		t.Fatal("Kill Switch already active in this process before the test started")
	}
	if !tcpReachable(e2eV4Target) {
		t.Skip("no direct IPv4 connectivity before the test; cannot measure leaks")
	}
	baseDNS := dnsAnswers("udp", e2eDNSv4)
	baseV6 := tcpReachable(e2eV6Target)
	curl := procutil.System32("curl.exe")
	baseCurl := false
	if _, err := os.Stat(curl); err == nil {
		baseCurl = allowlistedCurlReaches(curl)
	}

	// Loopback listener must keep working while the Kill Switch is engaged (UI <-> API path).
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, aErr := ln.Accept()
			if aErr != nil {
				return
			}
			_ = c.Close()
		}
	}()

	// Engage with the real TUN subnets but no adapter up => "tunnel dropped" state.
	// The test binary itself is deliberately NOT allowlisted.
	allowed := []string{curl}
	if _, err := os.Stat(curl); err != nil {
		allowed = []string{filepath.Join(t.TempDir(), "absent-tunnel.exe")}
	}
	if err := Enable(Options{
		AllowedPrograms: allowed,
		BlockLAN:        true,
		TUNSubnets:      []string{"172.19.0.0/30", "fdfe:dcba:9876::/126"},
	}); err != nil {
		t.Fatalf("Enable failed: %v", err)
	}
	cleaned := false
	cleanup := func() {
		if !cleaned {
			cleaned = true
			if dErr := Disable(); dErr != nil {
				t.Errorf("Disable failed (run SECURITY.md recovery runbook!): %v", dErr)
			}
		}
	}
	t.Cleanup(cleanup)

	if mode := EngineMode(); mode != "wfp-native" {
		cleanup()
		t.Skipf("Kill Switch engaged via %q; only the self-healing wfp-native backend is tested", mode)
	}

	t.Run("loopback_allowed", func(t *testing.T) {
		if !tcpReachable(ln.Addr().String()) {
			t.Fatal("loopback API path was blocked by the Kill Switch")
		}
	})
	t.Run("ipv4_tcp_blocked", func(t *testing.T) {
		if tcpReachable(e2eV4Target) {
			t.Fatalf("LEAK: direct IPv4 TCP to %s succeeded while tunnel was down", e2eV4Target)
		}
	})
	t.Run("plain_dns_blocked", func(t *testing.T) {
		if !baseDNS {
			t.Skip("plain DNS did not work before the test")
		}
		for _, srv := range []string{e2eDNSv4, e2eDNSv4Alt} {
			if dnsAnswers("udp", srv) {
				t.Errorf("LEAK: plain UDP DNS answered by %s while tunnel was down", srv)
			}
		}
	})
	t.Run("ipv6_blocked", func(t *testing.T) {
		if !baseV6 {
			t.Skip("host has no native IPv6 connectivity")
		}
		if tcpReachable(e2eV6Target) {
			t.Errorf("LEAK: direct IPv6 TCP to %s succeeded while tunnel was down", e2eV6Target)
		}
		if dnsAnswers("udp", e2eDNSv6) {
			t.Errorf("LEAK: plain IPv6 DNS answered by %s while tunnel was down", e2eDNSv6)
		}
	})
	t.Run("allowlisted_program_passes", func(t *testing.T) {
		if !baseCurl {
			t.Skip("System32 curl.exe unavailable or offline before the test")
		}
		if !allowlistedCurlReaches(curl) {
			t.Error("allowlisted program was blocked; allowlist (AppID) filter is broken")
		}
	})

	// Recovery: after Disable the host must be fully back online with no residue.
	cleanup()
	if IsActive() || EngineMode() != "inactive" {
		t.Errorf("Kill Switch still reports active after Disable (mode=%s)", EngineMode())
	}
	if !tcpReachable(e2eV4Target) {
		t.Error("IPv4 connectivity not restored after Disable")
	}
	if !noStaleNetshRules() {
		t.Error("orphaned OzeVPN-KS-* firewall rules left after Disable")
	}
}
