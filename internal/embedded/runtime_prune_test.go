package embedded

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func mkRuntime(t *testing.T, parent, name string) string {
	t.Helper()
	bin := filepath.Join(parent, name, "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "sing-box.exe"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(parent, name)
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func TestPruneOldRuntimes(t *testing.T) {
	parent := t.TempDir()
	keep := mkRuntime(t, parent, "aaaaaaaaaaaa")
	old := mkRuntime(t, parent, "bbbbbbbbbbbb")
	other := mkRuntime(t, parent, "not-a-runtime")

	if n := pruneOldRuntimes(parent, "aaaaaaaaaaaa"); n != 1 {
		t.Fatalf("removed %d folders, want 1", n)
	}
	if !exists(keep) || !exists(other) {
		t.Fatal("current runtime or unrelated folder was removed")
	}
	if exists(old) {
		t.Fatal("old runtime folder was not removed")
	}
}

func TestPruneOldRuntimesSkipsRunningExe(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("in-use probe relies on Windows locking a running image")
	}
	parent := t.TempDir()
	busy := mkRuntime(t, parent, "cccccccccccc")
	src, err := os.ReadFile(filepath.Join(os.Getenv("SystemRoot"), "System32", "PING.EXE"))
	if err != nil {
		t.Skip("PING.EXE not available")
	}
	exe := filepath.Join(busy, "bin", "tor.exe")
	if err := os.WriteFile(exe, src, 0o700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-n", "20", "127.0.0.1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	time.Sleep(300 * time.Millisecond)

	if n := pruneOldRuntimes(parent, "aaaaaaaaaaaa"); n != 0 {
		t.Fatalf("removed %d folders while one of their exes was running", n)
	}
	if !exists(filepath.Join(busy, "bin", "sing-box.exe")) {
		t.Fatal("files of an in-use runtime folder were deleted")
	}
}
