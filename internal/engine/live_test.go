//go:build integration && windows

// Live tests over the real Cloudflare WARP, without administrator rights: no TUN, so only
// traffic sent to the local proxy is carried. The Windows proxy setting changes while
// TestLiveConnection runs. The saved WARP identity is copied, never changed.
//
//	$env:OZEVPN_LIVE = "1"; go test -count=1 -tags integration -run TestLive -v ./internal/engine/
package engine

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/warp"
)

// liveBase is a throwaway app folder with the real binaries and a copy of the WARP identity.
func liveBase(t *testing.T) string {
	t.Helper()
	if os.Getenv("OZEVPN_LIVE") != "1" {
		t.Skip("set OZEVPN_LIVE=1 to connect to the real WARP")
	}
	if IsAdmin() {
		t.Skip("run unelevated: this test must not open the TUN adapter")
	}
	base, local := t.TempDir(), t.TempDir()
	if err := os.CopyFS(filepath.Join(base, "bin"), os.DirFS(filepath.Join("..", "..", "bin"))); err != nil {
		t.Fatal(err)
	}
	identity, err := os.ReadFile(warp.DefaultWGProfilePath(""))
	if err != nil {
		t.Skip("no saved WARP identity on this PC")
	}
	t.Setenv("LOCALAPPDATA", local)
	if err := os.MkdirAll(filepath.Join(local, "OzeVPN"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(local, "OzeVPN", "warp_wg.json"), identity, 0o600); err != nil {
		t.Fatal(err)
	}
	return base
}

func proxied(port int, timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout, Transport: &http.Transport{
		Proxy:             http.ProxyURL(&url.URL{Scheme: "http", Host: net.JoinHostPort("127.0.0.1", strconv.Itoa(port))}),
		DisableKeepAlives: true,
	}}
}

func liveTrace(port int) (warpOn bool, colo string) {
	resp, err := proxied(port, 10*time.Second).Get("https://www.cloudflare.com/cdn-cgi/trace")
	if err != nil {
		return false, ""
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return warp.ParseCloudflareTrace(string(body))
}

func TestLiveConnection(t *testing.T) {
	base := liveBase(t)
	if IsSystemProxyPointingTo(defaultMixedPort) {
		t.Skip("OzeVPN is in use")
	}
	m := NewManager(base, warp.NewClient())
	cfg := config.DefaultConfig()
	cfg.ServiceRoutes = map[string]config.Route{"discord": config.RouteDPI, "wattpad": config.RouteEurope}
	began := time.Now()
	if _, err := m.Start(cfg); err != nil {
		t.Fatal(err)
	}
	defer m.Stop()
	t.Logf("connected in %.1fs", time.Since(began).Seconds())
	on, colo := liveTrace(m.mixedPort)
	if !on {
		t.Fatal("default traffic does not use WARP")
	}
	t.Logf("default exit: WARP %s", colo)

	for _, c := range []struct{ host, want string }{
		{"www.turkiye.gov.tr", "direct"}, {"www.ziraatbank.com.tr", "direct"},
		{"discord.com", "direct"}, {"www.wattpad.com", "tor-eu"}, {"example.com", "warp-fast"},
	} {
		code := 0
		start := time.Now()
		chain, done := "", make(chan struct{})
		go func() {
			defer close(done)
			if resp, err := proxied(m.mixedPort, 50*time.Second).Get("https://" + c.host + "/"); err == nil {
				// Reading slowly keeps the flow in the list until it has been seen.
				time.Sleep(400 * time.Millisecond)
				_ = resp.Body.Close()
				code = resp.StatusCode
			}
		}()
		for open := true; open; {
			select {
			case <-done:
				open = false
			case <-time.After(50 * time.Millisecond):
			}
			if got := liveChain(m.telemetryAddr, m.telemetrySecret, c.host); got != "" {
				chain = got
			}
		}
		t.Logf("%-24s via %-10s HTTP %d in %.1fs", c.host, chain, code, time.Since(start).Seconds())
		if !strings.HasPrefix(chain, c.want) || code == 0 {
			t.Errorf("%s went via %q (HTTP %d), want %s", c.host, chain, code, c.want)
		}
	}

	if err := m.sbCmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	killed := time.Now()
	for on = false; !on && time.Since(killed) < 40*time.Second; time.Sleep(200 * time.Millisecond) {
		on, _ = liveTrace(m.mixedPort)
	}
	if !on {
		t.Fatal("no recovery after sing-box ended")
	}
	t.Logf("sing-box ended: traffic back after %.1fs", time.Since(killed).Seconds())
}

func liveChain(addr, secret, host string) string {
	req, _ := http.NewRequest(http.MethodGet, "http://"+addr+"/connections", nil)
	req.Header.Set("Authorization", "Bearer "+secret)
	resp, err := (&http.Client{Timeout: time.Second}).Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var list struct {
		Connections []struct {
			Chains   []string
			Metadata struct{ Host string }
		}
	}
	_ = json.NewDecoder(resp.Body).Decode(&list)
	for _, c := range list.Connections {
		if c.Metadata.Host == host && len(c.Chains) > 0 {
			return c.Chains[0]
		}
	}
	return ""
}

// udpRelay sits between sing-box and the real WARP endpoint, so the line can be cut and the
// source port changed as a new network would, without touching the PC's adapters.
type udpRelay struct {
	mu     sync.Mutex
	front  *net.UDPConn
	back   *net.UDPConn
	client *net.UDPAddr
	target string
	cut    bool
}

func newRelay(t *testing.T, target string) *udpRelay {
	t.Helper()
	front, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	r := &udpRelay{front: front, target: target}
	r.moveTo(t, target)
	t.Cleanup(func() { _ = r.front.Close(); _ = r.back.Close() })
	go func() {
		buf := make([]byte, 2000)
		for {
			n, from, err := front.ReadFromUDP(buf)
			if err != nil {
				return
			}
			r.mu.Lock()
			r.client = from
			if !r.cut {
				_, _ = r.back.Write(buf[:n])
			}
			r.mu.Unlock()
		}
	}()
	return r
}

// moveTo opens a new source port towards target.
func (r *udpRelay) moveTo(t *testing.T, target string) {
	t.Helper()
	conn, err := net.Dial("udp4", target)
	if err != nil {
		t.Fatal(err)
	}
	r.mu.Lock()
	old := r.back
	r.back = conn.(*net.UDPConn)
	r.mu.Unlock()
	if old != nil {
		_ = old.Close()
	}
	go func() {
		buf := make([]byte, 2000)
		for {
			n, err := conn.Read(buf)
			if err != nil {
				return
			}
			r.mu.Lock()
			if !r.cut && r.client != nil {
				_, _ = r.front.WriteToUDP(buf[:n], r.client)
			}
			r.mu.Unlock()
		}
	}()
}

func (r *udpRelay) setCut(cut bool) { r.mu.Lock(); r.cut = cut; r.mu.Unlock() }

// stunStream asks a public STUN server five times a second through the tunnel. It shows gaps and
// round trips of the tunnel, not the ping Discord shows.
type stunStream struct {
	mu   sync.Mutex
	sent int
	at   []time.Time
	rtt  []time.Duration
}

func startStun(t *testing.T, proxyPort int) *stunStream {
	t.Helper()
	server, err := net.ResolveUDPAddr("udp4", "stun.cloudflare.com:3478")
	if err != nil {
		t.Fatal(err)
	}
	control, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(proxyPort)), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	reply := make([]byte, 10)
	_, _ = control.Write([]byte{5, 1, 0})
	_, _ = io.ReadFull(control, reply[:2])
	_, _ = control.Write([]byte{5, 3, 0, 1, 0, 0, 0, 0, 0, 0})
	if _, err := io.ReadFull(control, reply); err != nil || reply[1] != 0 {
		t.Fatalf("UDP associate failed: %v", err)
	}
	udp, err := net.Dial("udp", net.JoinHostPort("127.0.0.1", strconv.Itoa(int(binary.BigEndian.Uint16(reply[8:])))))
	if err != nil {
		t.Fatal(err)
	}
	stop := make(chan struct{})
	t.Cleanup(func() { close(stop); _ = udp.Close(); _ = control.Close() })
	s := &stunStream{}
	pending := map[string]time.Time{}
	head := binary.BigEndian.AppendUint16(append([]byte{0, 0, 0, 1}, server.IP.To4()...), uint16(server.Port))
	go func() {
		tick := time.NewTicker(200 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
			}
			id := make([]byte, 12)
			_, _ = rand.Read(id)
			s.mu.Lock()
			pending[string(id)] = time.Now()
			s.sent++
			s.mu.Unlock()
			_, _ = udp.Write(slices.Concat(head, []byte{0, 1, 0, 0, 0x21, 0x12, 0xA4, 0x42}, id))
		}
	}()
	go func() {
		buf := make([]byte, 2000)
		for {
			n, err := udp.Read(buf)
			if err != nil {
				return
			}
			if n < 30 {
				continue
			}
			s.mu.Lock()
			if at, ok := pending[string(buf[18:30])]; ok {
				s.at, s.rtt = append(s.at, time.Now()), append(s.rtt, time.Since(at))
			}
			s.mu.Unlock()
		}
	}()
	return s
}

// firstAfter waits for the first answer after since.
func (s *stunStream) firstAfter(since time.Time, limit time.Duration) (time.Duration, bool) {
	for time.Since(since) < limit {
		s.mu.Lock()
		for _, at := range s.at {
			if at.After(since) {
				s.mu.Unlock()
				return at.Sub(since), true
			}
		}
		s.mu.Unlock()
		time.Sleep(50 * time.Millisecond)
	}
	return limit, false
}

func (s *stunStream) summary(from int, sentBefore int) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := slices.Clone(s.rtt[from:])
	if len(r) == 0 {
		return "no answers"
	}
	slices.Sort(r)
	return fmt.Sprintf("%d/%d answered, p50 %d ms, p95 %d ms", len(r), s.sent-sentBefore, r[len(r)/2].Milliseconds(), r[len(r)*95/100].Milliseconds())
}

// liveRelayConfig writes the app's own sing-box config with the best WARP endpoint behind a relay.
func liveRelayConfig(t *testing.T, base string) (relay *udpRelay, cfgPath, api, secret string, mixed int) {
	t.Helper()
	sbBin := filepath.Join(base, "bin", "sing-box.exe")
	prof, err := warp.LoadNativeWGProfile(warp.DefaultWGProfilePath(""))
	if err != nil {
		t.Fatal(err)
	}
	best, err := warp.ProbeBestNativeWG(sbBin, prof, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("full endpoint race: best %d ms at %s, %d of %d answered", best.RTTMs, best.Colo, best.ReachableCount, best.TestedCount)
	target := net.JoinHostPort(best.Endpoint, strconv.Itoa(best.Port))
	relay = newRelay(t, target)
	front := relay.front.LocalAddr().(*net.UDPAddr)
	prof.Endpoint, prof.Port = "127.0.0.1", front.Port

	api = net.JoinHostPort("127.0.0.1", strconv.Itoa(labPort(t, "tcp")))
	secret, mixed = generateTelemetrySecret(), labPort(t, "tcp")
	raw, err := BuildSingBoxConfig(config.DefaultConfig(), BuildOptions{WarpAvailable: true, WarpWG: prof, MixedPort: mixed, TelemetryAddr: api, TelemetrySecret: secret})
	if err != nil {
		t.Fatal(err)
	}
	// Bound to the physical adapter, sing-box could not reach the relay on loopback.
	var tree map[string]any
	if err := json.Unmarshal(raw, &tree); err != nil {
		t.Fatal(err)
	}
	delete(tree["route"].(map[string]any), "auto_detect_interface")
	if raw, err = json.Marshal(tree); err != nil {
		t.Fatal(err)
	}
	cfgPath = filepath.Join(base, "live.json")
	if err := os.WriteFile(cfgPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return relay, cfgPath, api, secret, mixed
}

// TestLiveTunnelSurvivesNetworkChanges answers whether a cut line or a new source port leaves the
// real tunnel dead while sing-box runs, which is when a health check would be needed.
func TestLiveTunnelSurvivesNetworkChanges(t *testing.T) {
	base := liveBase(t)
	sbBin := filepath.Join(base, "bin", "sing-box.exe")
	relay, cfgPath, api, secret, mixed := liveRelayConfig(t, base)
	target := relay.target
	client := startLab(t, sbBin, cfgPath, io.Discard)
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(200 * time.Millisecond) {
		if on, _ := liveTrace(mixed); on {
			break
		}
		if time.Now().After(end) {
			t.Fatal("tunnel never came up")
		}
	}
	began := time.Now()
	monitor := newFlowMonitor()
	monitor.emit = func(e flowEvent) { t.Logf("  %5.1fs event %s", time.Since(began).Seconds(), eventText(e)) }
	monitor.Start(api, secret)
	defer monitor.Stop()
	stun := startStun(t, mixed)
	time.Sleep(20 * time.Second)
	t.Logf("steady tunnel: %s", stun.summary(0, 0))

	step := func(name string, down time.Duration, change func()) {
		t.Helper()
		relay.setCut(down > 0)
		time.Sleep(down)
		change()
		relay.setCut(false)
		back := time.Now()
		if took, ok := stun.firstAfter(back, 60*time.Second); ok {
			t.Logf("%5.1fs %s: answers again after %.1fs", time.Since(began).Seconds(), name, took.Seconds())
		} else {
			t.Errorf("%s: tunnel still dead after a minute", name)
		}
		time.Sleep(4 * time.Second)
	}
	// WARP ignores the running session on a new source port until the 15 s WireGuard timer
	// forces a new handshake: a short drop that heals by itself.
	for range 3 {
		step("new source port", 0, func() { relay.moveTo(t, target) })
		time.Sleep(6 * time.Second)
	}
	step("line cut 20s", 20*time.Second, func() {})
	step("line cut 200s, new source port", 200*time.Second, func() { relay.moveTo(t, target) })
	if on, colo := liveTrace(mixed); !on {
		t.Error("web traffic does not work at the end")
	} else {
		t.Logf("web still leaves through WARP %s", colo)
	}

	relay.moveTo(t, target)
	moved := time.Now()
	client.kill()
	startLab(t, sbBin, cfgPath, io.Discard)
	for on := false; !on; on, _ = liveTrace(mixed) {
		if time.Since(moved) > 30*time.Second {
			t.Fatal("no tunnel after restarting sing-box")
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Logf("new source port and sing-box restarted at once: web back after %.1fs", time.Since(moved).Seconds())
}

// TestLiveWatchdogShortensNetworkChange measures the same source port change with the app's own
// watchdog in charge: only the reading of the network is replaced, the tunnel is the real one.
func TestLiveWatchdogShortensNetworkChange(t *testing.T) {
	base := liveBase(t)
	sbBin := filepath.Join(base, "bin", "sing-box.exe")
	relay, cfgPath, _, _, mixed := liveRelayConfig(t, base)
	home := netSignature{gateway: "192.168.1.1", route: "home"}
	var network atomic.Value
	network.Store(home)
	m := watchedManager(t, sbBin, cfgPath, &network)
	for end := time.Now().Add(20 * time.Second); ; time.Sleep(200 * time.Millisecond) {
		if on, _ := liveTrace(mixed); on {
			break
		}
		if time.Now().After(end) {
			t.Fatal("tunnel never came up")
		}
	}
	for i := range 3 {
		time.Sleep(netRestartMinGap + time.Duration(i)*1300*time.Millisecond) // different watchdog phases
		before := m.runningChild()
		relay.moveTo(t, relay.target)
		network.Store(netSignature{gateway: "10.0.0.1", route: fmt.Sprint("network ", i)})
		moved := time.Now()
		for on := false; !on; {
			if time.Since(moved) > 30*time.Second {
				t.Fatal("no tunnel after the network change")
			}
			if resp, err := proxied(mixed, time.Second).Get("https://www.cloudflare.com/cdn-cgi/trace"); err == nil {
				body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
				_ = resp.Body.Close()
				on, _ = warp.ParseCloudflareTrace(string(body))
			}
			time.Sleep(50 * time.Millisecond)
		}
		took := time.Since(moved)
		t.Logf("network change %d: web back through WARP after %.1fs", i+1, took.Seconds())
		if m.runningChild() == before {
			t.Error("sing-box was not restarted")
		}
		if took > 12*time.Second {
			t.Errorf("no faster than WireGuard's own 15 s timer: %s", took)
		}
	}
}
