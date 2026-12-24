package engine

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

const discordPath = `C:\Users\kerem\AppData\Local\Discord\app-1.0.1\Discord.exe (HOST\kerem)`

func monitorConn(id, network, chain string, up, down int64) flowConn {
	c := flowConn{ID: id, Upload: up, Download: down, Chains: []string{chain}}
	c.Metadata.Network = network
	c.Metadata.DestinationPort = "50001"
	return c
}

func voiceConn(up, down int64) flowConn {
	c := monitorConn("v", "udp", "warp-fast", up, down)
	c.Metadata.ProcessPath = discordPath
	return c
}

func eventText(e flowEvent) string {
	s := e.name
	for _, a := range e.attrs {
		s += " " + a.String()
	}
	return s
}

// flowRun feeds a state one snapshot per poll and collects "second: event attrs".
type flowRun struct {
	state *flowState
	at    time.Time
	sec   int
	got   []string
}

func newFlowRun() *flowRun {
	r := &flowRun{state: newFlowState(), at: time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)}
	r.poll() // baseline
	return r
}

func (r *flowRun) poll(conns ...flowConn) {
	// A real ticker is never exact; thresholds must not depend on which side of them it lands.
	jitter := time.Duration(r.sec%6-2) * time.Millisecond
	for _, e := range r.state.observe(r.at.Add(time.Duration(r.sec)*time.Second+jitter), conns) {
		r.got = append(r.got, fmt.Sprintf("%d: %s", r.sec, eventText(e)))
	}
	r.sec += 2
}

func (r *flowRun) want(t *testing.T, want ...string) {
	t.Helper()
	if !slices.Equal(r.got, want) {
		t.Fatalf("events:\n%s\nwant:\n%s", strings.Join(r.got, "\n"), strings.Join(want, "\n"))
	}
}

func TestVoiceCallStallsRecoversAndEnds(t *testing.T) {
	r := newFlowRun()
	up, down := int64(0), int64(0)
	for range 3 { // 2,4,6: healthy call
		up, down = up+100, down+100
		r.poll(voiceConn(up, down))
	}
	for range 6 { // 8..18: nothing comes back
		up += 100
		r.poll(voiceConn(up, down))
	}
	up, down = up+100, down+100
	r.poll(voiceConn(up, down)) // 20
	r.poll()                    // 22: flow gone
	r.want(t,
		"6: voice_start service=discord route=tunnel",
		"16: voice_stall service=discord route=tunnel",
		"18: tunnel_stall state=direct_idle",
		"20: voice_recovered service=discord route=tunnel gap_s=12",
		"20: tunnel_recovered gap_s=12",
		"22: voice_end service=discord route=tunnel uptime_s=18",
	)
}

func TestSilentVoiceFlowEndsAndStartsAgain(t *testing.T) {
	r := newFlowRun()
	for i := range int64(3) {
		r.poll(voiceConn(100*(i+1), 100*(i+1))) // 2,4,6
	}
	for range 12 { // sing-box still lists it, but nothing moves
		r.poll(voiceConn(300, 300))
	}
	for i := range int64(3) {
		r.poll(voiceConn(400+100*i, 400+100*i)) // 32,34,36
	}
	r.want(t,
		"6: voice_start service=discord route=tunnel",
		"26: voice_end service=discord route=tunnel uptime_s=4",
		"36: voice_start service=discord route=tunnel",
	)
}

func TestTunnelStallSaysWhetherDirectStillWorks(t *testing.T) {
	r := newFlowRun()
	for i := range int64(7) {
		r.poll(monitorConn("t", "tcp", "warp-fast", 100*(i+1), 0), monitorConn("d", "tcp", "direct", 100*(i+1), 100*(i+1)))
	}
	r.poll(monitorConn("t", "tcp", "warp-fast", 800, 1))
	r.want(t, "12: tunnel_stall state=direct_ok", "16: tunnel_recovered gap_s=14")
}

// Someone only listening sends a keepalive every 5 s or so: that must still show a dead call.
func TestKeepalivesAloneShowADeadCall(t *testing.T) {
	r := newFlowRun()
	up := int64(0)
	for i := range 8 {
		if i%5 == 0 || i%5 == 2 { // 4 s and 6 s apart
			up += 8
		}
		r.poll(voiceConn(up, 0))
	}
	r.want(t,
		"12: voice_start service=discord route=tunnel",
		"12: voice_stall service=discord route=tunnel",
		"12: tunnel_stall state=direct_idle",
	)
}

func TestNoFalseStall(t *testing.T) {
	tunnel := func(up, down int64) flowConn { return monitorConn("t", "tcp", "warp-fast", up, down) }
	cases := map[string]func(r *flowRun){
		"idle machine": func(r *flowRun) {
			for range 30 {
				r.poll(tunnel(500, 900), voiceConn(0, 0))
			}
		},
		"one request left waiting (long poll)": func(r *flowRun) {
			for range 30 {
				r.poll(tunnel(500, 0))
			}
		},
		"answered keepalives": func(r *flowRun) {
			for i := range int64(30) {
				n := (i + 2) / 3 // every 6 s
				r.poll(tunnel(100*n, 100*((i+1)/3)))
			}
		},
		"new flows only, each answered": func(r *flowRun) {
			for i := range 30 {
				r.poll(monitorConn(fmt.Sprint(i), "tcp", "warp-fast", 900000, 10))
			}
		},
		"one direction on one flow, answers on another": func(r *flowRun) {
			for i := range int64(30) {
				r.poll(tunnel(100*i, 0), monitorConn("o", "tcp", "warp-fast", 1, 100*i))
			}
		},
		"sleep in the middle of unanswered traffic": func(r *flowRun) {
			for i := range int64(4) {
				r.poll(tunnel(100*(i+1), 0))
			}
			r.sec += 3600
			for i := range int64(4) {
				r.poll(tunnel(9000+100*i, 0))
			}
		},
		"direct and tor traffic are not the tunnel": func(r *flowRun) {
			for i := range int64(30) {
				r.poll(monitorConn("d", "udp", "direct", 100*i, 0), monitorConn("e", "tcp", "tor-eu", 100*i, 0))
			}
		},
	}
	for name, run := range cases {
		t.Run(name, func(t *testing.T) {
			r := newFlowRun()
			run(r)
			r.want(t)
		})
	}
}

func TestWhatCountsAsDiscordVoice(t *testing.T) {
	s := newFlowState()
	cases := []struct {
		network, port, path string
		want                bool
	}{
		{"udp", "50001", discordPath, true},
		{"udp", "19294", `C:\x\DISCORDCANARY.EXE`, true},
		{"udp", "50001", `C:\Program Files (x86)\D\DiscordPTB.exe`, true},
		{"udp", "443", discordPath, false},
		{"udp", "53", discordPath, false},
		{"tcp", "50001", discordPath, false},
		{"udp", "50001", `C:\x\NotDiscord.exe`, false},
		{"udp", "50001", "", false},
	}
	for _, c := range cases {
		conn := monitorConn("x", c.network, "warp-fast", 1, 1)
		conn.Metadata.DestinationPort, conn.Metadata.ProcessPath = c.port, c.path
		if got := s.isVoiceFlow(conn); got != c.want {
			t.Errorf("%s %s %q = %v, want %v", c.network, c.port, c.path, got, c.want)
		}
	}
	r := newFlowRun()
	r.poll(voiceConn(100, 100)) // one packet is not a call
	for range 5 {
		r.poll(voiceConn(100, 100))
	}
	r.poll()
	r.want(t)
}

func TestFlowRouteFollowsBuilderTags(t *testing.T) {
	for tag, want := range map[string]string{
		"warp-fast": "tunnel", "custom-out": "tunnel", "tor-eu": "tor", "direct": "direct", "new-tag": "other",
	} {
		if got := flowRoute([]string{tag}); got != want {
			t.Errorf("%s = %s, want %s", tag, got, want)
		}
	}
	if got := flowRoute(nil); got != "other" {
		t.Errorf("no chain = %s", got)
	}
}

func TestFlowEventsCarryNoAddresses(t *testing.T) {
	secrets := []string{"discord.media", "203.0.113.7", "2001:db8::1", "kerem", "AppData", "50001", "flow-id-7", "Discord.exe"}
	r := newFlowRun()
	snapshot := func(up, down int64) []flowConn {
		var conns []flowConn
		raw := fmt.Sprintf(`[{"id":"flow-id-7","upload":%d,"download":%d,"start":"2026-01-01T12:00:00+03:00",
			"chains":["warp-fast","discord.media"],"rule":"domain_suffix=discord.media",
			"metadata":{"network":"udp","host":"discord.media","destinationIP":"203.0.113.7","sourceIP":"2001:db8::1",
			"destinationPort":"50001","processPath":%q}}]`, up, down, discordPath)
		if err := json.Unmarshal([]byte(raw), &conns); err != nil {
			t.Fatal(err)
		}
		return conns
	}
	for i := range int64(3) {
		r.poll(snapshot(100*(i+1), 100*(i+1))...)
	}
	for i := range int64(7) {
		r.poll(snapshot(400+100*i, 300)...)
	}
	r.poll(snapshot(2000, 2000)...)
	r.poll()
	if len(r.got) != 6 {
		t.Fatalf("want every event kind once, got %v", r.got)
	}
	out := strings.Join(r.got, "\n")
	for _, s := range secrets {
		if strings.Contains(out, s) {
			t.Errorf("%q leaked into:\n%s", s, out)
		}
	}
}

func TestFlowMonitorPollsDropsStateOnErrorsAndStops(t *testing.T) {
	polls := make(chan int, 100)
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/connections" || r.Header.Get("Authorization") != "Bearer s3cr3t" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		n++
		polls <- n
		if n >= 2 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = fmt.Fprint(w, `{"connections":[{"id":"a","upload":1,"download":1,"chains":["warp-fast"],"metadata":{}}]}`)
	}))
	defer srv.Close()

	states := make(chan *flowState, 1)
	m := newFlowMonitor()
	m.newState = func() *flowState { s := newFlowState(); states <- s; return s }
	m.emit = func(e flowEvent) { slog.Warn("unexpected", "event", e.name); t.Error("unexpected event " + e.name) }
	m.Start(strings.TrimPrefix(srv.URL, "http://"), "s3cr3t")
	defer m.Stop()
	state := <-states
	for range 3 { // the third poll proves the failed second one was handled
		select {
		case <-polls:
		case <-time.After(3 * flowPollEvery):
			t.Fatal("monitor did not poll")
		}
	}
	m.Stop() // returns only after the goroutine ended, so the state is safe to read
	if state.flows != nil || !state.last.IsZero() {
		t.Fatal("state must be dropped when the API cannot be read")
	}
	m.Stop()
}
