// Package applog keeps OzeVPN's own event log (ozevpn.log). The file must never say which
// sites or addresses were used, so records pass an allowlist: event names, a fixed set of
// attribute keys and short tokens. Everything else is dropped or written as "redacted".
package applog

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	"ozevpn/internal/logfile"
)

const (
	FileName = "ozevpn.log"
	maxBytes = 2 * 1024 * 1024 // ozevpn.log and ozevpn.log.1 together
)

var (
	eventPattern   = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)
	tokenPattern   = regexp.MustCompile(`^[A-Za-z0-9_-]{0,40}$`)
	versionPattern = regexp.MustCompile(`^v?[0-9]+(\.[0-9]+){0,2}(-[a-z0-9]{1,12})?$`)
)

var allowedKeys = map[string]bool{
	"action": true, "attempt": true, "attempts": true, "cause": true, "child": true,
	"colo": true, "count": true, "duration_ms": true, "exit_code": true, "gap_s": true,
	"kill_switch": true, "kind": true, "mode": true, "profile": true, "reachable": true,
	"reason": true, "restarts": true, "route": true, "rtt_ms": true, "service": true,
	"state": true, "tested": true, "tor": true, "uptime_s": true, "version": true,
}

type handler struct {
	out   io.Writer
	next  slog.Handler
	attrs string // already filtered
}

// Open returns a handler that writes to dir/ozevpn.log and passes every record on to next.
func Open(dir string, next slog.Handler) (slog.Handler, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	w, err := logfile.Append(filepath.Join(dir, FileName), maxBytes)
	if err != nil {
		return nil, err
	}
	return &handler{out: w, next: next}, nil
}

// Paths lists the log files under dir.
func Paths(dir string) []string {
	p := filepath.Join(dir, FileName)
	return []string{p, p + ".1"}
}

func (h *handler) Enabled(ctx context.Context, level slog.Level) bool {
	return level >= slog.LevelInfo || h.next.Enabled(ctx, level)
}

func (h *handler) Handle(ctx context.Context, r slog.Record) error {
	if r.Level >= slog.LevelInfo {
		var sb strings.Builder
		sb.WriteString(r.Time.Local().Format("2006-01-02 15:04:05.000 -07:00"))
		sb.WriteByte(' ')
		sb.WriteString(r.Level.String())
		sb.WriteByte(' ')
		if eventPattern.MatchString(r.Message) {
			sb.WriteString(r.Message)
			sb.WriteString(h.attrs)
			r.Attrs(func(a slog.Attr) bool {
				appendAttr(&sb, a)
				return true
			})
		} else {
			sb.WriteString("unstructured_log")
		}
		sb.WriteByte('\n')
		// A failing log file must not take the stderr copy with it.
		_, _ = io.WriteString(h.out, sb.String())
	}
	if !h.next.Enabled(ctx, r.Level) {
		return nil
	}
	return h.next.Handle(ctx, r)
}

func (h *handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	var sb strings.Builder
	sb.WriteString(h.attrs)
	for _, a := range attrs {
		appendAttr(&sb, a)
	}
	return &handler{out: h.out, next: h.next.WithAttrs(attrs), attrs: sb.String()}
}

// WithGroup leaves group names out of the file: they are not allowlisted.
func (h *handler) WithGroup(name string) slog.Handler {
	return &handler{out: h.out, next: h.next.WithGroup(name), attrs: h.attrs}
}

func appendAttr(sb *strings.Builder, a slog.Attr) {
	v := a.Value.Resolve()
	if v.Kind() == slog.KindGroup {
		for _, inner := range v.Group() {
			appendAttr(sb, inner)
		}
		return
	}
	key, val := a.Key, ""
	switch {
	case key == "error" || key == "err":
		var err error
		if e, ok := v.Any().(error); ok {
			err = e
		} else if s := v.String(); s != "" && s != "<nil>" {
			err = errors.New(s)
		}
		if err == nil {
			return
		}
		key, val = "kind", Kind(err)
	case allowedKeys[key]:
		val = safeValue(key, v)
	default:
		return
	}
	sb.WriteByte(' ')
	sb.WriteString(key)
	sb.WriteByte('=')
	sb.WriteString(val)
}

func safeValue(key string, v slog.Value) string {
	var s string
	switch v.Kind() {
	case slog.KindBool:
		return strconv.FormatBool(v.Bool())
	case slog.KindInt64:
		return strconv.FormatInt(v.Int64(), 10)
	case slog.KindUint64:
		return strconv.FormatUint(v.Uint64(), 10)
	case slog.KindFloat64:
		return strconv.FormatFloat(v.Float64(), 'f', -1, 64)
	case slog.KindDuration:
		return strconv.FormatInt(v.Duration().Milliseconds(), 10) + "ms"
	case slog.KindString:
		s = v.String()
	case slog.KindAny:
		// Named string types such as config.Route.
		rv := reflect.ValueOf(v.Any())
		if rv.Kind() != reflect.String {
			return "redacted"
		}
		s = rv.String()
	default:
		return "redacted"
	}
	if tokenPattern.MatchString(s) || (key == "version" && versionPattern.MatchString(s)) {
		return s
	}
	return "redacted"
}

// Windows socket error numbers: the syscall.E* constants do not match them.
const (
	wsaEACCES       = syscall.Errno(10013)
	wsaENETDOWN     = syscall.Errno(10050)
	wsaENETUNREACH  = syscall.Errno(10051)
	wsaECONNRESET   = syscall.Errno(10054)
	wsaETIMEDOUT    = syscall.Errno(10060)
	wsaECONNREFUSED = syscall.Errno(10061)
	wsaEHOSTUNREACH = syscall.Errno(10065)
)

// Kind reduces an error to a category that is safe to keep: timeout, refused, reset, dns,
// unreachable, access_denied, not_found, exit or other.
func Kind(err error) string {
	var dnsErr *net.DNSError
	var netErr net.Error
	var exitErr *exec.ExitError
	switch {
	case errors.As(err, &dnsErr):
		return "dns"
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, os.ErrDeadlineExceeded),
		errors.Is(err, wsaETIMEDOUT), errors.As(err, &netErr) && netErr.Timeout():
		return "timeout"
	case errors.Is(err, syscall.ECONNREFUSED), errors.Is(err, wsaECONNREFUSED):
		return "refused"
	case errors.Is(err, syscall.ECONNRESET), errors.Is(err, wsaECONNRESET):
		return "reset"
	case errors.Is(err, syscall.ENETUNREACH), errors.Is(err, syscall.EHOSTUNREACH),
		errors.Is(err, wsaENETDOWN), errors.Is(err, wsaENETUNREACH), errors.Is(err, wsaEHOSTUNREACH):
		return "unreachable"
	case errors.Is(err, fs.ErrPermission), errors.Is(err, wsaEACCES):
		return "access_denied"
	case errors.Is(err, fs.ErrNotExist), errors.Is(err, exec.ErrNotFound):
		return "not_found"
	case errors.As(err, &exitErr):
		return "exit"
	}
	// Many errors are flattened to text on the way up; only the category leaves this function.
	text := strings.ToLower(err.Error())
	for _, c := range textKinds {
		for _, needle := range c.needles {
			if strings.Contains(text, needle) {
				return c.kind
			}
		}
	}
	return "other"
}

var textKinds = []struct {
	kind    string
	needles []string
}{
	{"access_denied", []string{"access is denied", "access denied", "permission denied", "erişim engellendi"}},
	{"dns", []string{"no such host", "dns"}},
	{"timeout", []string{"timeout", "timed out", "deadline exceeded", "did not properly respond", "zaman aşımı"}},
	{"refused", []string{"refused"}},
	{"reset", []string{"connection reset", "forcibly closed"}},
	{"unreachable", []string{"unreachable"}},
	{"exit", []string{"exit status", "kapandı"}},
	{"not_found", []string{"not found", "cannot find", "bulunamadı"}},
}
