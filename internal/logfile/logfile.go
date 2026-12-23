// Package logfile writes size-capped log files that keep one previous generation (<name>.1).
package logfile

import (
	"io"
	"os"
	"sync"

	"ozevpn/internal/secfs"
)

// Writer appends to a log file and rotates it to <name>.1 when it is full, so the two files
// together stay within the total given at open.
type Writer struct {
	mu      sync.Mutex
	path    string
	limit   int64 // per file
	file    *os.File
	written int64
	closed  bool
}

// Create starts a fresh log; what the file held before (the previous run) moves to <name>.1.
func Create(path string, maxTotal int64) (*Writer, error) {
	w := &Writer{path: path, limit: maxTotal / 2}
	w.rotate()
	return w, w.open()
}

// Append continues an existing log.
func Append(path string, maxTotal int64) (*Writer, error) {
	w := &Writer{path: path, limit: maxTotal / 2}
	if fi, err := os.Stat(path); err == nil && fi.Size() > w.limit {
		w.rotate()
	}
	return w, w.open()
}

func (w *Writer) open() error {
	// Append mode, so that emptying the file never leaves a stale write offset behind.
	f, err := os.OpenFile(w.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	_ = secfs.RestrictFileOwnerOnly(w.path)
	fi, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return err
	}
	w.file, w.written = f, fi.Size()
	return nil
}

// rotate moves the current content to <name>.1 and leaves the log empty or absent. The file
// must not be open here: Windows cannot rename an open file.
func (w *Writer) rotate() {
	fi, err := os.Stat(w.path)
	if err != nil || fi.Size() == 0 {
		return
	}
	old := w.path + ".1"
	if fi.Size() <= w.limit && os.Rename(w.path, old) == nil {
		_ = secfs.RestrictFileOwnerOnly(old)
		return
	}
	// Someone else holds the file, or it is over the limit: keep its tail by copying.
	if tail, err := readTail(w.path, w.limit); err == nil && os.WriteFile(old, tail, 0o600) == nil {
		_ = secfs.RestrictFileOwnerOnly(old)
	}
	_ = os.Truncate(w.path, 0)
}

func readTail(path string, n int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if fi.Size() > n {
		if _, err := f.Seek(-n, io.SeekEnd); err != nil {
			return nil, err
		}
	}
	return io.ReadAll(io.LimitReader(f, n))
}

// Write reports len(p) even when it drops data: a short write would stop the goroutine that
// drains a child process's output.
func (w *Writer) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	n := len(p)
	if w.closed {
		return n, nil
	}
	if int64(len(p)) > w.limit {
		p = p[int64(len(p))-w.limit:]
	}
	if w.file == nil || w.written+int64(len(p)) > w.limit {
		if w.file != nil {
			_ = w.file.Close()
			w.file = nil
			w.rotate()
		}
		if err := w.open(); err != nil {
			return n, err
		}
		if w.written+int64(len(p)) > w.limit {
			return n, nil // the file could be neither moved nor emptied: stay bounded
		}
	}
	written, err := w.file.Write(p)
	w.written += int64(written)
	if err != nil {
		return written, err
	}
	return n, nil
}

func (w *Writer) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.closed = true
	if w.file == nil {
		return nil
	}
	err := w.file.Close()
	w.file = nil
	return err
}
