package applog

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"log/slog"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
)

type route string

func newLogger(t *testing.T, dir string) *slog.Logger {
	t.Helper()
	h, err := Open(dir, slog.NewTextHandler(io.Discard, nil))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.(*handler).out.(io.Closer).Close() })
	return slog.New(h)
}

func contents(t *testing.T, dir string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var secrets = []string{
	"discord.com", "203.0.113.7", "2001:db8::1", "fe80::1", `C:\Users`, "kerem",
	"https://", "wJalrXUtnFEMI", "secretgroup", "example.org",
}

func TestPrivateDataNeverReachesTheFile(t *testing.T) {
	dir := t.TempDir()
	l := newLogger(t, dir)
	urlErr := &url.Error{Op: "Get", URL: "https://example.org/kerem", Err: errors.New("boom")}
	values := []any{
		"discord.com", "203.0.113.7", "2001:db8::1", "fe80::1", `C:\Users\kerem\x`,
		"/home/kerem", "kerem smith", "wJalrXUtnFEMI/K7MDENG+bPxRfiCY=", route("discord.com"),
		urlErr, []string{"discord.com"}, struct{ Host string }{"discord.com"},
		slog.StringValue("https://example.org"), net.ParseIP("203.0.113.7"),
	}
	for _, v := range values {
		for key := range allowedKeys {
			l.Info("probe", key, v)
		}
		l.Info("probe", "host", v, "path", v, "error", fmt.Sprint(v), "err", v)
	}
	l.Info("visiting discord.com from 203.0.113.7")
	l.Error("kerem@example.org", "reason", "x")
	l.Info("probe", "version", "203.0.113.7")
	l.WithGroup("secretgroup.discord.com").With("host", "discord.com", "reason", "203.0.113.7").
		Info("probe", slog.Group("discord.com", slog.String("path", `C:\Users\kerem`),
			slog.String("service", "example.org"), slog.Any("error", urlErr)))

	old := slog.Default()
	oldOut, oldFlags := log.Writer(), log.Flags()
	t.Cleanup(func() { slog.SetDefault(old); log.SetOutput(oldOut); log.SetFlags(oldFlags) })
	slog.SetDefault(l)
	log.Printf("open %s for %s", "https://discord.com", `C:\Users\kerem`)

	got := contents(t, dir)
	for _, s := range secrets {
		if strings.Contains(got, s) {
			i := strings.Index(got, s)
			t.Fatalf("%q reached the file: ...%s...", s, got[max(0, i-80):min(len(got), i+40)])
		}
	}
	if !strings.Contains(got, "INFO unstructured_log\n") || !strings.Contains(got, "ERROR unstructured_log\n") {
		t.Fatal("free-text messages must be recorded as unstructured_log")
	}
}

func TestAllowedFieldsAreWritten(t *testing.T) {
	dir := t.TempDir()
	l := newLogger(t, dir).With("child", "singbox")
	l.Debug("probe_debug")
	l.Warn("connect_failed", "mode", route("dpi"), "profile", "hybrid_eu", "duration_ms", int64(42),
		"kill_switch", true, "version", "6.5.0", "error", errors.New("dial tcp 203.0.113.7: i/o timeout"),
		"port", 1234)
	got := contents(t, dir)
	want := " WARN connect_failed child=singbox mode=dpi profile=hybrid_eu duration_ms=42 kill_switch=true version=6.5.0 kind=timeout\n"
	if !strings.HasSuffix(got, want) || strings.Count(got, "\n") != 1 {
		t.Fatalf("line = %q, want suffix %q", got, want)
	}
}

func TestKind(t *testing.T) {
	cases := map[string]error{
		"timeout":       context.DeadlineExceeded,
		"refused":       &net.OpError{Op: "dial", Err: os.NewSyscallError("connectex", syscall.Errno(10061))},
		"reset":         syscall.Errno(10054),
		"dns":           &net.DNSError{Err: "no such host", Name: "example.org"},
		"unreachable":   syscall.Errno(10051),
		"access_denied": &fs.PathError{Op: "open", Path: "x", Err: fs.ErrPermission},
		"not_found":     errors.New("bin/sing-box.exe bulunamadı"),
		"exit":          errors.New("sing-box başlangıçta kapandı (exit status 1)"),
		"other":         errors.New("boom"),
	}
	for want, err := range cases {
		if got := Kind(err); got != want {
			t.Errorf("Kind(%v) = %s, want %s", err, got, want)
		}
	}
}

func TestSizeBoundAndAppendAcrossReopen(t *testing.T) {
	dir := t.TempDir()
	newLogger(t, dir).Info("first_run")
	newLogger(t, dir).Info("second_run")
	got := contents(t, dir)
	if !strings.Contains(got, "first_run") || !strings.Contains(got, "second_run") {
		t.Fatalf("log not appended: %q", got)
	}
	l := newLogger(t, dir)
	for range 40000 {
		l.Info("filler_event_to_reach_the_cap", "reason", "abcdefghijklmnopqrstuvwxyz")
	}
	for _, p := range Paths(dir) {
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Size() > maxBytes/2 {
			t.Fatalf("%s is %d bytes", filepath.Base(p), fi.Size())
		}
	}
}

func TestConcurrentWrites(t *testing.T) {
	dir := t.TempDir()
	l := newLogger(t, dir)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 200 {
				l.Info("tick", "count", i)
			}
		}()
	}
	wg.Wait()
	lines := strings.Split(strings.TrimSuffix(contents(t, dir), "\n"), "\n")
	if len(lines) != 1600 {
		t.Fatalf("%d lines, want 1600", len(lines))
	}
	for _, line := range lines {
		if !strings.Contains(line, " INFO tick count=") {
			t.Fatalf("broken line %q", line)
		}
	}
}
