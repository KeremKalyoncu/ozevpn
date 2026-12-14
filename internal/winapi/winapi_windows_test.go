//go:build windows

package winapi

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRegistryRoundTrip(t *testing.T) {
	path := fmt.Sprintf(`Software\OzeVPN-Test-%d`, os.Getpid())
	defer func() {
		_ = DeleteValue(CurrentUser, path, "s")
		_ = DeleteValue(CurrentUser, path, "d")
		_ = exec.Command(filepath.Join(systemDir(), "reg.exe"), "delete", `HKCU\`+path, "/f").Run()
	}()
	if err := SetString(CurrentUser, path, "s", "127.0.0.1:10808"); err != nil {
		t.Fatal(err)
	}
	if err := SetDWORD(CurrentUser, path, "d", 1); err != nil {
		t.Fatal(err)
	}
	if v, ok := String(CurrentUser, path, "s"); !ok || v != "127.0.0.1:10808" {
		t.Fatalf("String = %q, %v", v, ok)
	}
	if v, ok := DWORD(CurrentUser, path, "d"); !ok || v != 1 {
		t.Fatalf("DWORD = %d, %v", v, ok)
	}
	if err := DeleteValue(CurrentUser, path, "s"); err != nil {
		t.Fatal(err)
	}
	if _, ok := String(CurrentUser, path, "s"); ok {
		t.Fatal("value still present after delete")
	}
	if err := DeleteValue(CurrentUser, path, "missing"); err != nil {
		t.Fatalf("deleting a missing value: %v", err)
	}
}

func TestProcessesNamedFindsSelf(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Skip(err)
	}
	found := false
	for _, p := range ProcessesNamed(filepath.Base(self)) {
		if p.PID == uint32(os.Getpid()) {
			if p.Name != strings.ToLower(filepath.Base(self)) {
				t.Fatalf("name %q, want lowercase %q", p.Name, filepath.Base(self))
			}
			if p.Session != CurrentSession() {
				t.Fatalf("session %d != %d", p.Session, CurrentSession())
			}
			found = strings.EqualFold(p.Path, self)
			if !found {
				t.Fatalf("path %q != %q", p.Path, self)
			}
		}
	}
	if !found {
		t.Fatal("own process not listed")
	}
}

func TestBindToParentAcceptsChild(t *testing.T) {
	cmd := exec.Command(filepath.Join(systemDir(), "cmd.exe"), "/c", "ping -n 3 127.0.0.1 >nul")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	if err := BindToParent(cmd); err != nil {
		t.Fatalf("BindToParent: %v", err)
	}
}

func TestInstanceMutex(t *testing.T) {
	name := fmt.Sprintf(`Local\OzeVPN-Test-%d-%d`, os.Getpid(), time.Now().UnixNano())
	if InstanceMutexExists(name) {
		t.Fatal("mutex reported before creation")
	}
	if !TryInstanceMutex(name, false) {
		t.Fatal("first TryInstanceMutex failed")
	}
	if !InstanceMutexExists(name) {
		t.Fatal("held mutex not reported")
	}
	if TryInstanceMutex(name, false) {
		t.Fatal("second TryInstanceMutex must fail while held")
	}
}

func TestRestrictOwnerOnly(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "secret.txt")
	if err := os.WriteFile(p, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := RestrictOwnerOnly(p, false); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(filepath.Join(systemDir(), "icacls.exe"), p).CombinedOutput()
	if err != nil {
		t.Fatalf("icacls: %v", err)
	}
	acl := string(out)
	if strings.Contains(acl, "(I)") {
		t.Fatalf("inherited entries kept:\n%s", acl)
	}
	if !strings.Contains(acl, "NT AUTHORITY\\SYSTEM") && !strings.Contains(acl, "SYSTEM") {
		t.Fatalf("SYSTEM missing:\n%s", acl)
	}
	if b, err := os.ReadFile(p); err != nil || string(b) != "x" {
		t.Fatalf("owner can no longer read the file: %v", err)
	}
	if err := RestrictOwnerOnly(dir, true); err != nil {
		t.Fatal(err)
	}
}

func TestIsElevatedDoesNotPanic(t *testing.T) {
	_ = IsElevated()
	if CurrentUserSID() == "" {
		t.Fatal("empty user SID")
	}
}

func TestParentPIDMatchesOS(t *testing.T) {
	if got, want := ParentPID(), uint32(os.Getppid()); got != want {
		t.Fatalf("ParentPID = %d, os.Getppid = %d", got, want)
	}
}

func TestDefaultNetworkShape(t *testing.T) {
	n, ok := DefaultNetwork()
	if !ok {
		t.Skip("no adapter with an IPv4 default gateway")
	}
	if ip := net.ParseIP(n.Gateway); ip == nil || ip.To4() == nil {
		t.Fatalf("gateway %q is not IPv4", n.Gateway)
	}
	if n.Interface == "" || strings.Contains(strings.ToLower(n.Interface), "ozevpn") {
		t.Fatalf("bad interface %q", n.Interface)
	}
	seen := map[string]bool{}
	for _, d := range n.DNS {
		if seen[d] {
			t.Fatalf("duplicate DNS %q in %v", d, n.DNS)
		}
		seen[d] = true
	}
}
