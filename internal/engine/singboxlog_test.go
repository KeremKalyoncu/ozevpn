package engine

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type recordingHandler struct{ lines *[]string }

func (h recordingHandler) Enabled(context.Context, slog.Level) bool { return true }
func (h recordingHandler) WithAttrs([]slog.Attr) slog.Handler       { return h }
func (h recordingHandler) WithGroup(string) slog.Handler            { return h }
func (h recordingHandler) Handle(_ context.Context, r slog.Record) error {
	line := r.Message
	r.Attrs(func(a slog.Attr) bool {
		line += " " + a.String()
		return true
	})
	*h.lines = append(*h.lines, line)
	return nil
}

func TestSingBoxLogCountsErrorsAndKeepsTheFileUnchanged(t *testing.T) {
	var got []string
	old := slog.Default()
	slog.SetDefault(slog.New(recordingHandler{&got}))
	defer slog.SetDefault(old)

	path := filepath.Join(t.TempDir(), "sing-box.log")
	w, err := newSingBoxLog(path)
	if err != nil {
		t.Fatal(err)
	}
	chunks := []string{
		// colours, a timestamp, and a line split across writes
		"+0300 2026-01-01 12:00:00 \x1b[31mERR",
		"OR\x1b[0m [\x1b[38;5;1m123\x1b[0m 5.0s] dns: exchange failed for discord.media. IN A: context deadline exceeded\n",
	}
	later := []string{
		"+0300 2026-01-01 12:00:01 WARN [1] connection: dial tcp 203.0.113.7:443: i/o timeout\n" +
			"ERROR[0001] dial tcp [2001:db8::1]:443: connectex: No connection could be made because the target machine actively refused it.\n",
		"+0300 2026-01-01 12:00:02 ERROR read udp 203.0.113.7:2408: An existing connection was forcibly closed by the remote host.\n",
		"+0300 2026-01-01 12:00:03 ERROR write C:\\Users\\someone\\x: A socket operation was attempted to an unreachable network.\n",
		"+0300 2026-01-01 12:00:04 ERROR open C:\\Users\\someone\\x: Access is denied.\n",
		"+0300 2026-01-01 12:00:05 INFO outbound connection to example.org says ERROR in its name\n",
		"+0300 2026-01-01 12:00:06 FATAL start service: boom", // no newline: the process died
	}
	for _, c := range append(slices.Clone(chunks), later...) {
		if n, err := w.Write([]byte(c)); err != nil || n != len(c) {
			t.Fatalf("Write = %d, %v", n, err)
		}
	}
	// The first error is reported at once; the rest wait for the minute or for Close.
	if want := []string{"singbox_errors kind=dns count=1"}; !slices.Equal(got, want) {
		t.Fatalf("before Close: %v, want %v", got, want)
	}
	got = nil
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	_ = w.Close()
	want := []string{
		"singbox_errors kind=timeout count=1",
		"singbox_errors kind=refused count=1",
		"singbox_errors kind=reset count=1",
		"singbox_errors kind=unreachable count=1",
		"singbox_errors kind=other count=2",
	}
	if !slices.Equal(got, want) { // exact lines: no host, IP or path can be in them
		t.Fatalf("on Close: %v, want %v", got, want)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != strings.Join(chunks, "")+strings.Join(later, "") {
		t.Fatalf("sing-box.log was changed:\n%q", b)
	}
}

func TestSingBoxLogBoundsAnEndlessLine(t *testing.T) {
	w, err := newSingBoxLog(filepath.Join(t.TempDir(), "sing-box.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	for range 10 {
		_, _ = w.Write([]byte(strings.Repeat("x", singBoxLineLimit)))
	}
	if len(w.line) != singBoxLineLimit {
		t.Fatalf("buffered %d bytes", len(w.line))
	}
}
