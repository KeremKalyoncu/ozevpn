package logfile

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func write(t *testing.T, w *Writer, s string) {
	t.Helper()
	if n, err := w.Write([]byte(s)); err != nil || n != len(s) {
		t.Fatalf("Write = %d, %v; want %d, nil", n, err, len(s))
	}
}

func TestCreateKeepsPreviousRun(t *testing.T) {
	p := filepath.Join(t.TempDir(), "child.log")
	for _, run := range []string{"first crash", "second run"} {
		w, err := Create(p, 1024)
		if err != nil {
			t.Fatal(err)
		}
		write(t, w, run)
		_ = w.Close()
	}
	if got := read(t, p); got != "second run" {
		t.Fatalf("current log = %q", got)
	}
	if got := read(t, p+".1"); got != "first crash" {
		t.Fatalf("previous log = %q", got)
	}
	// A run that wrote nothing must not push the last real log out.
	for range 2 {
		w, err := Create(p, 1024)
		if err != nil {
			t.Fatal(err)
		}
		_ = w.Close()
	}
	if got := read(t, p+".1"); got != "second run" {
		t.Fatalf("previous log after empty run = %q", got)
	}
}

func TestAppendContinuesAcrossReopen(t *testing.T) {
	p := filepath.Join(t.TempDir(), "app.log")
	for _, line := range []string{"one\n", "two\n"} {
		w, err := Append(p, 1024)
		if err != nil {
			t.Fatal(err)
		}
		write(t, w, line)
		_ = w.Close()
	}
	if got := read(t, p); got != "one\ntwo\n" {
		t.Fatalf("log = %q", got)
	}
}

func checkBound(t *testing.T, path string, total int64) {
	t.Helper()
	var sum int64
	for _, p := range []string{path, path + ".1"} {
		if fi, err := os.Stat(p); err == nil {
			if fi.Size() > total/2 {
				t.Fatalf("%s is %d bytes, over %d", filepath.Base(p), fi.Size(), total/2)
			}
			sum += fi.Size()
		}
	}
	if sum > total {
		t.Fatalf("log and .1 are %d bytes, over %d", sum, total)
	}
}

func TestSizeBoundOverManyWrites(t *testing.T) {
	p := filepath.Join(t.TempDir(), "child.log")
	w, err := Create(p, 1024)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	for range 100 {
		write(t, w, string(bytes.Repeat([]byte("x"), 90)))
		checkBound(t, p, 1024)
	}
	if _, err := os.Stat(p + ".1"); err != nil {
		t.Fatal("no .1 after reaching the cap:", err)
	}
}

func TestOversizedWriteKeepsTail(t *testing.T) {
	p := filepath.Join(t.TempDir(), "child.log")
	w, err := Create(p, 16)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	write(t, w, "0123456789abcdefghij")
	checkBound(t, p, 16)
	if got := read(t, p); got != "cdefghij" {
		t.Fatalf("log = %q", got)
	}
}

func TestOversizedExistingFileIsCutDown(t *testing.T) {
	p := filepath.Join(t.TempDir(), "child.log")
	if err := os.WriteFile(p, []byte("0123456789abcdefghij"), 0o600); err != nil {
		t.Fatal(err)
	}
	w, err := Create(p, 16)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	checkBound(t, p, 16)
	if got := read(t, p+".1"); got != "cdefghij" {
		t.Fatalf(".1 = %q", got)
	}
}

// A second open handle makes the rename fail on Windows.
func TestFailedRenameStillLogsAndStaysBounded(t *testing.T) {
	p := filepath.Join(t.TempDir(), "child.log")
	w, err := Create(p, 64)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	reader, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	for range 20 {
		write(t, w, "0123456789")
		checkBound(t, p, 64)
	}
	if got := read(t, p); got == "" {
		t.Fatal("logging stopped after the failed rename")
	}
}

// A directory in the place of .1 makes both the rename and the copy fail.
func TestUnusableBackupStaysBounded(t *testing.T) {
	p := filepath.Join(t.TempDir(), "child.log")
	if err := os.MkdirAll(filepath.Join(p+".1", "keep"), 0o700); err != nil {
		t.Fatal(err)
	}
	w, err := Create(p, 64)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	for range 20 {
		write(t, w, "0123456789")
		if fi, err := os.Stat(p); err != nil || fi.Size() > 32 {
			t.Fatalf("log size %v, err %v", fi, err)
		}
	}
}
