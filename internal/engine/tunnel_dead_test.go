package engine

import (
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"ozevpn/internal/procutil"
)

func labPort(t *testing.T, network string) int {
	t.Helper()
	if network == "udp" {
		c, err := net.ListenPacket("udp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		return c.LocalAddr().(*net.UDPAddr).Port
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func labKeys(t *testing.T, sbBin string) (private, public string) {
	t.Helper()
	out, err := runHidden(sbBin, "generate", "wg-keypair").Output()
	if err != nil {
		t.Fatal(err)
	}
	f := strings.Fields(string(out)) // PrivateKey: x PublicKey: y
	if len(f) != 4 {
		t.Fatalf("unexpected wg-keypair output")
	}
	return f[1], f[3]
}

func labConfig(t *testing.T, name string, cfg map[string]any) string {
	t.Helper()
	b, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

type labProcess struct {
	cmd  *exec.Cmd
	done chan struct{}
}

// startLab runs a sing-box that this test alone owns and kills by handle.
func startLab(t *testing.T, sbBin, cfgPath string, out io.Writer) *labProcess {
	t.Helper()
	cmd := exec.Command(sbBin, "run", "-c", cfgPath)
	procutil.HideWindow(cmd)
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	bindChild(cmd)
	p := &labProcess{cmd: cmd, done: make(chan struct{})}
	go func() {
		_ = cmd.Wait()
		close(p.done)
	}()
	t.Cleanup(p.kill)
	return p
}

func (p *labProcess) kill() {
	_ = p.cmd.Process.Kill()
	<-p.done
}

func (p *labProcess) alive() bool {
	select {
	case <-p.done:
		return false
	default:
		return true
	}
}

// labVoice sends a steady UDP stream through the client's SOCKS5 inbound, like a voice call.
func labVoice(t *testing.T, proxyAddr string, dstPort int) {
	t.Helper()
	control, err := net.DialTimeout("tcp", proxyAddr, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = control.Close() })
	_ = control.SetDeadline(time.Now().Add(3 * time.Second))
	reply := make([]byte, 10)
	_, _ = control.Write([]byte{5, 1, 0})
	if _, err := io.ReadFull(control, reply[:2]); err != nil {
		t.Fatal(err)
	}
	_, _ = control.Write([]byte{5, 3, 0, 1, 0, 0, 0, 0, 0, 0})
	if _, err := io.ReadFull(control, reply); err != nil || reply[1] != 0 {
		t.Fatalf("UDP associate failed: %v %d", err, reply[1])
	}
	_ = control.SetDeadline(time.Time{})

	udp, err := net.Dial("udp", net.JoinHostPort("127.0.0.1", strconv.Itoa(int(binary.BigEndian.Uint16(reply[8:])))))
	if err != nil {
		t.Fatal(err)
	}
	packet := binary.BigEndian.AppendUint16([]byte{0, 0, 0, 1, 10, 9, 0, 1}, uint16(dstPort))
	packet = append(packet, make([]byte, 160)...)
	stop := make(chan struct{})
	t.Cleanup(func() {
		close(stop)
		_ = udp.Close()
	})
	go func() {
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				_, _ = udp.Write(packet)
			}
		}
	}()
}

// TestLabDeadTunnelIsSeen reproduces a WARP endpoint that stops answering, with two sing-box
// processes on loopback: no TUN, no administrator rights, throwaway keys.
func TestLabDeadTunnelIsSeen(t *testing.T) {
	if testing.Short() {
		t.Skip("lab test takes about half a minute")
	}
	sbBin := filepath.Join("..", "..", "bin", "sing-box.exe")
	if _, err := os.Stat(sbBin); err != nil {
		t.Skip("bin/sing-box.exe not present")
	}
	serverKey, serverPub := labKeys(t, sbBin)
	clientKey, clientPub := labKeys(t, sbBin)
	wgPort, mixedPort, apiPort := labPort(t, "udp"), labPort(t, "tcp"), labPort(t, "tcp")
	proxyAddr := net.JoinHostPort("127.0.0.1", strconv.Itoa(mixedPort))
	apiAddr := net.JoinHostPort("127.0.0.1", strconv.Itoa(apiPort))
	secret := generateTelemetrySecret()

	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "ok")
	}))
	defer web.Close()
	webPort := web.Listener.Addr().(*net.TCPAddr).Port
	echo, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer echo.Close()
	go func() {
		buf := make([]byte, 2000)
		for {
			n, from, err := echo.ReadFrom(buf)
			if err != nil {
				return
			}
			_, _ = echo.WriteTo(buf[:n], from)
		}
	}()

	serverCfg := labConfig(t, "server.json", map[string]any{
		"log": map[string]any{"level": "warn"},
		"endpoints": []map[string]any{{
			"type": "wireguard", "tag": "wg", "address": []string{"10.9.0.1/24"},
			"private_key": serverKey, "listen_port": wgPort,
			"peers": []map[string]any{{"public_key": clientPub, "allowed_ips": []string{"10.9.0.2/32"}}},
		}},
		"outbounds": []map[string]any{{"type": "direct", "tag": "direct"}},
		"route": map[string]any{
			"rules": []map[string]any{{"inbound": []string{"wg"}, "action": "route-options", "override_address": "127.0.0.1"}},
			"final": "direct",
		},
	})
	clientCfg := labConfig(t, "client.json", map[string]any{
		"log":      map[string]any{"level": "warn", "timestamp": true},
		"inbounds": []map[string]any{{"type": "mixed", "tag": "in", "listen": "127.0.0.1", "listen_port": mixedPort}},
		"endpoints": []map[string]any{{
			"type": "wireguard", "tag": "warp-fast", "mtu": mtuWireGuard, "address": []string{"10.9.0.2/32"},
			"private_key": clientKey,
			"peers": []map[string]any{{
				"address": "127.0.0.1", "port": wgPort, "public_key": serverPub,
				"allowed_ips": []string{"0.0.0.0/0"}, "persistent_keepalive_interval": wgKeepaliveSec,
			}},
		}},
		"outbounds": []map[string]any{{"type": "direct", "tag": "direct"}},
		// As in the app, a process rule (not find_process) is what makes sing-box name the caller.
		"route": map[string]any{
			"rules": []map[string]any{{"process_name": udpGamingProcesses, "outbound": "warp-fast"}},
			"final": "warp-fast",
		},
		"experimental": map[string]any{"clash_api": map[string]any{"external_controller": apiAddr, "secret": secret}},
	})

	server := startLab(t, sbBin, serverCfg, io.Discard)
	clientLog, err := newSingBoxLog(filepath.Join(t.TempDir(), "sing-box.log"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = clientLog.Close() })
	client := startLab(t, sbBin, clientCfg, clientLog)

	// 10.9.0.1 exists only inside the tunnel.
	probeClient := &http.Client{
		Timeout: 2 * time.Second,
		Transport: &http.Transport{
			Proxy:             http.ProxyURL(&url.URL{Scheme: "http", Host: proxyAddr}),
			DisableKeepAlives: true,
		},
	}
	probe := func() bool {
		resp, err := probeClient.Get("http://10.9.0.1:" + strconv.Itoa(webPort) + "/")
		if err != nil {
			return false
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 8))
		return string(body) == "ok"
	}
	up := time.Now().Add(10 * time.Second)
	for !probe() {
		if time.Now().After(up) {
			t.Fatal("tunnel never came up")
		}
		time.Sleep(200 * time.Millisecond)
	}
	labVoice(t, proxyAddr, echo.LocalAddr().(*net.UDPAddr).Port)

	// The caller of the tunnel here is this test binary, standing in for Discord.
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	events := make(chan string, 100)
	monitor := newFlowMonitor()
	monitor.newState = func() *flowState {
		s := newFlowState()
		s.isVoiceProc = func(base string) bool { return strings.EqualFold(base, filepath.Base(self)) }
		return s
	}
	monitor.emit = func(e flowEvent) { events <- eventText(e) }
	monitor.Start(apiAddr, secret)
	t.Cleanup(monitor.Stop)

	began := time.Now()
	await := func(limit time.Duration, want ...string) {
		t.Helper()
		missing := map[string]bool{}
		for _, w := range want {
			missing[w] = true
		}
		deadline := time.After(limit)
		for len(missing) > 0 {
			select {
			case got := <-events:
				t.Logf("%5.1fs %s", time.Since(began).Seconds(), got)
				for w := range missing {
					if strings.HasPrefix(got, w) {
						delete(missing, w)
					}
				}
			case <-deadline:
				t.Fatalf("no event %v within %s", missing, limit)
			}
		}
	}

	await(12*time.Second, "voice_start service=discord route=tunnel")

	server.kill()
	t.Logf("%5.1fs server killed", time.Since(began).Seconds())
	await(20*time.Second, "voice_stall service=discord route=tunnel", "tunnel_stall state=direct_idle")
	if !client.alive() {
		t.Fatal("client sing-box must survive a dead endpoint")
	}
	if probe() {
		t.Fatal("probe passed with the server gone")
	}

	startLab(t, sbBin, serverCfg, io.Discard)
	t.Logf("%5.1fs server back", time.Since(began).Seconds())
	await(30*time.Second, "voice_recovered service=discord route=tunnel gap_s=", "tunnel_recovered gap_s=")
	if !probe() {
		t.Fatal("tunnel did not carry traffic again")
	}
}
