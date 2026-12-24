package engine

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"regexp"
	"slices"
	"sync"
	"time"

	"ozevpn/internal/applog"
)

const (
	singBoxSummaryEvery = time.Minute
	singBoxLineLimit    = 4096
	singBoxLevelWithin  = 48 // the level follows the timestamp; further in it is message text
)

var (
	ansiColor    = regexp.MustCompile("\x1b\\[[0-9;]*m")
	singBoxLevel = regexp.MustCompile(`(?:^|\s)(?:ERROR|WARN|FATAL)(?:\[|\s|$)`)
	errorKinds   = []string{"dns", "timeout", "refused", "reset", "unreachable", "other"}
)

// singBoxLog passes sing-box's output to its log file and counts the problem lines by category.
// The counts go to the event log; the line text, which names hosts, never does.
type singBoxLog struct {
	out io.WriteCloser

	mu      sync.Mutex
	line    []byte // the unfinished last line
	counts  map[string]int
	emitted time.Time
	pending *time.Timer // writes the counts if sing-box goes quiet after a burst
	closed  bool
}

func newSingBoxLog(path string) (*singBoxLog, error) {
	w, err := newCappedFileWriter(path, defaultMaxLogBytes)
	if err != nil {
		return nil, err
	}
	return &singBoxLog{out: w, counts: map[string]int{}}, nil
}

func (l *singBoxLog) Write(p []byte) (int, error) {
	n, err := l.out.Write(p)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return n, err
	}
	for rest := p; len(rest) > 0; {
		chunk, after, complete := bytes.Cut(rest, []byte{'\n'})
		rest = after
		l.line = append(l.line, chunk[:min(len(chunk), singBoxLineLimit-len(l.line))]...)
		if complete {
			l.countLocked()
		}
	}
	l.summarizeLocked()
	return n, err
}

func (l *singBoxLog) countLocked() {
	line := ansiColor.ReplaceAll(l.line, nil)
	l.line = l.line[:0]
	at := singBoxLevel.FindIndex(line[:min(len(line), singBoxLevelWithin)])
	if at == nil {
		return
	}
	kind := applog.Kind(errors.New(string(line[at[1]:])))
	if !slices.Contains(errorKinds, kind) {
		kind = "other"
	}
	l.counts[kind]++
}

// summarizeLocked writes the counts at once after a quiet minute, so the time of the first error
// is right, and holds later ones back until a minute has passed.
func (l *singBoxLog) summarizeLocked() {
	if len(l.counts) == 0 {
		return
	}
	wait := singBoxSummaryEvery - time.Since(l.emitted)
	if wait <= 0 {
		l.emitLocked()
	} else if l.pending == nil {
		l.pending = time.AfterFunc(wait, func() {
			l.mu.Lock()
			defer l.mu.Unlock()
			l.pending = nil
			if !l.closed {
				l.summarizeLocked()
			}
		})
	}
}

func (l *singBoxLog) emitLocked() {
	for _, kind := range errorKinds {
		if n := l.counts[kind]; n > 0 {
			slog.Info("singbox_errors", "kind", kind, "count", n)
		}
	}
	clear(l.counts)
	l.emitted = time.Now()
}

func (l *singBoxLog) Close() error {
	l.mu.Lock()
	if !l.closed {
		l.closed = true
		l.countLocked()
		if l.pending != nil {
			l.pending.Stop()
		}
		if len(l.counts) > 0 {
			l.emitLocked()
		}
	}
	l.mu.Unlock()
	return l.out.Close()
}
