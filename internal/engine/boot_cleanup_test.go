package engine

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// A copy started from another runtime folder stands in for the installed app's sing-box.
func TestNewManagerLeavesRunningCopiesAlone(t *testing.T) {
	self, err := os.ReadFile(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(t.TempDir(), "runtime", "0123456789ab", "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(bin, "sing-box.exe")
	if err := os.WriteFile(exe, self, 0o700); err != nil {
		t.Fatal(err)
	}
	if !runtimeChildRe.MatchString(exe) && filepath.Separator == '\\' {
		t.Fatalf("%q does not look like a runtime child, the test proves nothing", exe)
	}
	cmd := exec.Command(exe, "-test.run=^TestChildHelper$")
	cmd.Env = append(os.Environ(), "OZEVPN_CHILD_HELPER=sleep")
	cmd.Stdout, cmd.Stderr = io.Discard, io.Discard
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	defer func() { _ = cmd.Process.Kill(); <-done }()

	NewManager(t.TempDir(), nil)
	select {
	case <-done:
		t.Fatal("NewManager ended a process it did not start")
	case <-time.After(500 * time.Millisecond):
	}
}
