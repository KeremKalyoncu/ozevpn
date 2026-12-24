package engine

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// The flow monitor watches sing-box's loopback connection list for traffic that goes out and
// gets nothing back. A dead WARP endpoint leaves sing-box running and silent, so this is the only
// trace it leaves. It only records events: nothing is probed, rerouted or restarted.
const (
	flowPollEvery   = 2 * time.Second
	flowPollTimeout = 1500 * time.Millisecond
	flowBodyLimit   = 4 << 20
	flowPollLate    = 10 * time.Second // a poll this far apart means the machine slept

	voiceStallAfter  = 8 * time.Second
	tunnelStallAfter = 10 * time.Second
	// Upload must be seen in this many polls, so one unanswered request (a long poll) is not a stall.
	flowMinPolls = 3
	// Upload that pauses longer than this is not continuing; above the few seconds between keepalives.
	uploadPause = 6 * time.Second
	// sing-box keeps a silent UDP flow for minutes after the call is over.
	voiceIdleEnd = 20 * time.Second
)

const (
	flowTunnel = "tunnel"
	flowTor    = "tor"
	flowDirect = "direct"
	flowOther  = "other"
)

var discordProcesses = []string{"discord.exe", "discordptb.exe", "discordcanary.exe"}

type flowConn struct {
	ID       string    `json:"id"`
	Upload   int64     `json:"upload"`
	Download int64     `json:"download"`
	Start    time.Time `json:"start"`
	Chains   []string  `json:"chains"`
	Metadata struct {
		Network         string `json:"network"`
		ProcessPath     string `json:"processPath"`
		DestinationPort string `json:"destinationPort"`
	} `json:"metadata"`
}

type flowEvent struct {
	name  string
	level slog.Level
	attrs []slog.Attr
}

// stallWindow follows one stream of traffic, a single flow or the whole tunnel.
type stallWindow struct {
	since   time.Time // first upload that nothing answered; zero when none
	lastUp  time.Time
	polls   int
	stalled bool
}

// elapsed ignores ticker jitter: polls 7.999 s apart are 8 s apart.
func elapsed(now, then time.Time) time.Duration { return now.Sub(then).Round(time.Second) }

func (w *stallWindow) observe(now time.Time, up, down bool, after time.Duration) (stalled, recovered bool, gap time.Duration) {
	if down {
		if w.stalled {
			recovered, gap = true, elapsed(now, w.since)
		}
		*w = stallWindow{}
		return
	}
	if !w.stalled && !w.since.IsZero() && elapsed(now, w.lastUp) > uploadPause {
		*w = stallWindow{}
	}
	if up {
		if w.since.IsZero() {
			w.since = now
		}
		w.lastUp = now
		w.polls++
	}
	if !w.stalled && w.polls >= flowMinPolls && elapsed(now, w.since) >= after {
		w.stalled, stalled = true, true
	}
	return
}

type flowTrack struct {
	up, down int64
	route    string
	voice    bool

	started            bool // voice_start was written
	since              time.Time
	lastUp, lastActive time.Time
	upPolls            int
	stall              stallWindow
}

// flowState turns connection snapshots into events. It has no clock or network of its own.
type flowState struct {
	isVoiceProc func(base string) bool
	last        time.Time
	flows       map[string]*flowTrack
	tunnel      stallWindow
	directDown  time.Time
}

func newFlowState() *flowState {
	return &flowState{isVoiceProc: func(base string) bool {
		return slices.Contains(discordProcesses, strings.ToLower(base))
	}}
}

// reset forgets everything; the next snapshot only sets the baseline.
func (s *flowState) reset() {
	s.last, s.flows, s.tunnel, s.directDown = time.Time{}, nil, stallWindow{}, time.Time{}
}

func (s *flowState) observe(now time.Time, conns []flowConn) []flowEvent {
	now = now.Round(0) // the monotonic clock can stand still during sleep
	// Counters seen for the first time, or after a sleep, are history and not fresh traffic.
	baseline := s.last.IsZero()
	if !baseline && now.Sub(s.last) > flowPollLate {
		baseline = true
		s.tunnel, s.directDown = stallWindow{}, time.Time{}
		for _, f := range s.flows {
			f.stall, f.lastActive = stallWindow{}, now
		}
	}
	s.last = now

	var events []flowEvent
	seen := make(map[string]*flowTrack, len(conns))
	var tunnelUp, tunnelDown bool
	for _, c := range conns {
		f := s.flows[c.ID]
		var up, down bool
		if f == nil {
			f = &flowTrack{route: flowRoute(c.Chains), voice: s.isVoiceFlow(c), since: c.Start.Round(0), lastActive: now}
			if f.since.IsZero() || f.since.After(now) {
				f.since = now
			}
			up, down = !baseline && c.Upload > 0, !baseline && c.Download > 0
		} else if !baseline {
			up, down = c.Upload > f.up, c.Download > f.down
		}
		f.up, f.down = c.Upload, c.Download
		seen[c.ID] = f

		switch f.route {
		case flowTunnel:
			tunnelUp, tunnelDown = tunnelUp || up, tunnelDown || down
		case flowDirect:
			if down {
				s.directDown = now
			}
		}
		if f.voice {
			events = append(events, f.observeVoice(now, up, down)...)
		}
	}
	for id, f := range s.flows {
		if seen[id] == nil && f.started {
			events = append(events, f.endEvent())
		}
	}
	s.flows = seen

	stalled, recovered, gap := s.tunnel.observe(now, tunnelUp, tunnelDown, tunnelStallAfter)
	if stalled {
		state := "direct_idle"
		if !s.directDown.IsZero() && !s.directDown.Before(s.tunnel.since) {
			state = "direct_ok"
		}
		events = append(events, flowEvent{"tunnel_stall", slog.LevelWarn, []slog.Attr{slog.String("state", state)}})
	}
	if recovered {
		events = append(events, flowEvent{"tunnel_recovered", slog.LevelInfo, []slog.Attr{gapAttr(gap)}})
	}
	return events
}

func (f *flowTrack) observeVoice(now time.Time, up, down bool) (events []flowEvent) {
	if up || down {
		f.lastActive = now
	} else if elapsed(now, f.lastActive) >= voiceIdleEnd {
		if f.started {
			events = append(events, f.endEvent())
		}
		f.started, f.since, f.upPolls, f.stall = false, time.Time{}, 0, stallWindow{}
		return events
	}
	if up {
		if !f.started && elapsed(now, f.lastUp) > uploadPause {
			f.upPolls = 0
		}
		if f.since.IsZero() {
			f.since = now
		}
		f.lastUp = now
		f.upPolls++
		if !f.started && f.upPolls >= flowMinPolls {
			f.started = true
			events = append(events, f.event("voice_start", slog.LevelInfo))
		}
	}
	stalled, recovered, gap := f.stall.observe(now, up, down, voiceStallAfter)
	if stalled && f.started {
		events = append(events, f.event("voice_stall", slog.LevelWarn))
	}
	if recovered && f.started {
		events = append(events, f.event("voice_recovered", slog.LevelInfo, gapAttr(gap)))
	}
	return events
}

func (f *flowTrack) event(name string, level slog.Level, extra ...slog.Attr) flowEvent {
	attrs := []slog.Attr{slog.String("service", "discord"), slog.String("route", f.route)}
	return flowEvent{name, level, append(attrs, extra...)}
}

// endEvent counts the call up to its last traffic, not up to when sing-box dropped the flow.
func (f *flowTrack) endEvent() flowEvent {
	return f.event("voice_end", slog.LevelInfo,
		slog.Int64("uptime_s", int64(max(0, elapsed(f.lastActive, f.since)).Seconds())))
}

func gapAttr(gap time.Duration) slog.Attr { return slog.Int64("gap_s", int64(gap.Seconds())) }

// flowRoute maps the outbound and endpoint tags of singbox_builder.go to a loggable token.
func flowRoute(chains []string) string {
	if len(chains) == 0 {
		return flowOther
	}
	switch chains[0] {
	case "warp-fast", "custom-out":
		return flowTunnel
	case "tor-eu":
		return flowTor
	case "direct":
		return flowDirect
	}
	return flowOther
}

// isVoiceFlow reports whether c looks like Discord voice: UDP from Discord that is not QUIC or DNS.
func (s *flowState) isVoiceFlow(c flowConn) bool {
	m := c.Metadata
	if m.Network != "udp" || m.DestinationPort == "443" || m.DestinationPort == "53" {
		return false
	}
	path := m.ProcessPath
	// sing-box appends the owner: "C:\...\Discord.exe (HOST\user)".
	if i := strings.LastIndex(path, " ("); i >= 0 && strings.HasSuffix(path, ")") {
		path = path[:i]
	}
	return s.isVoiceProc(path[strings.LastIndexAny(path, `\/`)+1:])
}

// flowMonitor polls the Clash API while connected. Its goroutine never takes Manager.mu, so
// Stop may wait for it while the caller holds that lock.
type flowMonitor struct {
	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}

	newState func() *flowState
	emit     func(flowEvent)
}

func newFlowMonitor() *flowMonitor {
	return &flowMonitor{newState: newFlowState, emit: func(e flowEvent) {
		slog.LogAttrs(context.Background(), e.level, e.name, e.attrs...)
	}}
}

func (f *flowMonitor) Start(addr, secret string) {
	f.Stop()
	if addr == "" {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	f.mu.Lock()
	f.cancel, f.done = cancel, done
	f.mu.Unlock()
	go func() {
		defer close(done)
		f.run(ctx, addr, secret)
	}()
}

// Stop returns once no further event can be written.
func (f *flowMonitor) Stop() {
	f.mu.Lock()
	cancel, done := f.cancel, f.done
	f.cancel, f.done = nil, nil
	f.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
}

func (f *flowMonitor) run(ctx context.Context, addr, secret string) {
	transport := &http.Transport{DialContext: (&net.Dialer{Timeout: flowPollTimeout}).DialContext}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: flowPollTimeout}
	endpoint := "http://" + addr + "/connections" // NOSONAR: loopback-only sing-box Clash API

	state := f.newState()
	ticker := time.NewTicker(flowPollEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		conns, err := fetchConnections(ctx, client, endpoint, secret)
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			state.reset() // not knowing is not a stall
			continue
		}
		for _, e := range state.observe(time.Now(), conns) {
			f.emit(e)
		}
	}
}

func fetchConnections(ctx context.Context, client *http.Client, endpoint, secret string) ([]flowConn, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+secret)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("clash api: unexpected status")
	}
	var snapshot struct {
		Connections []flowConn `json:"connections"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, flowBodyLimit)).Decode(&snapshot); err != nil {
		return nil, err
	}
	return snapshot.Connections, nil
}
