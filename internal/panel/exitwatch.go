package panel

import "time"

const (
	exitSettle = 1500 * time.Millisecond // a tunnel that just opened answers slowly
	exitRetry  = 30 * time.Second
)

// exitWatch decides when to look up where websites see this PC: after each connection, and again
// when Tor comes or goes, because it changes where web traffic leaves.
type exitWatch struct {
	period int // of one connection; an answer that arrives in a later one is stale
	since  time.Time
	asked  time.Time
	uptime int64
	tor    bool
}

// next takes each status answer and says whether to look the exit up now. known means the window
// shows the exit of the current period already.
func (w *exitWatch) next(s status, known, allowed bool, now time.Time) (ask bool) {
	if !s.connected() {
		if !w.since.IsZero() {
			w.period++
			w.since = time.Time{}
		}
		return false
	}
	if w.since.IsZero() || s.Uptime < w.uptime || s.TorAlive != w.tor {
		if !w.since.IsZero() {
			w.period++
			known = false
		}
		w.since, w.asked = now, time.Time{}
	}
	w.uptime, w.tor = s.Uptime, s.TorAlive
	if known || !allowed || now.Sub(w.since) < exitSettle || !w.asked.IsZero() && now.Sub(w.asked) < exitRetry {
		return false
	}
	w.asked = now
	return true
}
