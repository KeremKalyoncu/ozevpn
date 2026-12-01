package updater

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func testKey(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func sha(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func TestManifestRoundTripAndTamper(t *testing.T) {
	pub, priv := testKey(t)
	m, err := BuildManifest("v6.2.3", map[string]string{ExeAsset: strings.Repeat("ab", 32)})
	if err != nil {
		t.Fatal(err)
	}
	sig := SignatureEncode(ed25519.Sign(priv, m))
	got, err := VerifyManifest(m, sig, pub)
	if err != nil || got.Version != "v6.2.3" || got.SHA256[ExeAsset] != strings.Repeat("ab", 32) {
		t.Fatalf("verify: %+v %v", got, err)
	}
	tampered := bytes.Replace(m, []byte("v6.2.3"), []byte("v9.9.9"), 1)
	if _, err := VerifyManifest(tampered, sig, pub); err == nil {
		t.Fatal("tampered manifest accepted")
	}
	otherPub, _ := testKey(t)
	if _, err := VerifyManifest(m, sig, otherPub); err == nil {
		t.Fatal("manifest accepted under a different key")
	}
	if _, err := VerifyManifest(m, []byte("!!"), pub); err == nil {
		t.Fatal("garbage signature accepted")
	}
}

func TestParseManifestStrict(t *testing.T) {
	ok := "ozevpn-release-manifest v1\nversion v1.2.3\nsha256 " + strings.Repeat("0", 64) + " OzeVPN.exe\n"
	if _, err := parseManifest([]byte(ok)); err != nil {
		t.Fatal(err)
	}
	bad := []string{
		"",
		"something else\n",
		"ozevpn-release-manifest v1\nversion v1.2.3\n", // no exe digest
		"ozevpn-release-manifest v1\nversion v1.2\nsha256 " + strings.Repeat("0", 64) + " OzeVPN.exe\n",
		ok + "version v1.2.4\n",
		ok + "sha256 " + strings.Repeat("1", 64) + " OzeVPN.exe\n",
		ok + "extra line\n",
		strings.Replace(ok, "OzeVPN.exe", "../evil.exe", 1),
	}
	for _, b := range bad {
		if _, err := parseManifest([]byte(b)); err == nil {
			t.Errorf("accepted bad manifest %q", b)
		}
	}
}

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"v6.2.3", "v6.2.2", 1}, {"v6.2.2", "v6.2.3", -1}, {"v6.10.0", "v6.9.9", 1}, {"v6.2.2", "v6.2.2", 0},
	}
	for _, c := range cases {
		if got := CompareVersions(c.a, c.b); got != c.want {
			t.Errorf("%s vs %s = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

type fakeRelease struct {
	srv      *httptest.Server
	tag      string
	manifest []byte
	sig      []byte
	exe      []byte
	omit     string
}

func newFakeRelease(t *testing.T, tag string, priv ed25519.PrivateKey, exe []byte, signedVersion, signedSHA string) *fakeRelease {
	t.Helper()
	f := &fakeRelease{tag: tag, exe: exe}
	m, err := BuildManifest(signedVersion, map[string]string{ExeAsset: signedSHA})
	if err != nil {
		t.Fatal(err)
	}
	f.manifest = m
	f.sig = SignatureEncode(ed25519.Sign(priv, m))
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		base := "http://" + r.Host + "/dl/" + f.tag + "/"
		switch r.URL.Path {
		case "/latest":
			var assets []map[string]string
			for _, n := range []string{ExeAsset, ManifestAsset, SignatureAsset} {
				if n != f.omit {
					assets = append(assets, map[string]string{"name": n, "browser_download_url": base + n})
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"tag_name": f.tag, "assets": assets})
		case "/dl/" + f.tag + "/" + ManifestAsset:
			_, _ = w.Write(f.manifest)
		case "/dl/" + f.tag + "/" + SignatureAsset:
			_, _ = w.Write(f.sig)
		case "/dl/" + f.tag + "/" + ExeAsset:
			_, _ = w.Write(f.exe)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeRelease) opts(exe string, pub ed25519.PublicKey) Options {
	return Options{APIURL: f.srv.URL + "/latest", AssetPrefix: f.srv.URL + "/dl/", Current: "v6.2.2", ExePath: exe, PublicKey: pub}
}

func writeExe(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "OzeVPN.exe")
	if err := os.WriteFile(p, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestStageSwapsAndRollsBack(t *testing.T) {
	pub, priv := testKey(t)
	newExe := []byte("MZ new build")
	f := newFakeRelease(t, "v6.2.3", priv, newExe, "v6.2.3", sha(newExe))
	exe := writeExe(t, "MZ old build")

	st, err := Stage(context.Background(), f.opts(exe, pub))
	if err != nil {
		t.Fatal(err)
	}
	if st.Version != "v6.2.3" || readFile(t, exe) != "MZ new build" || readFile(t, st.OldPath) != "MZ old build" {
		t.Fatalf("swap wrong: %+v", st)
	}
	if err := st.Rollback(); err != nil {
		t.Fatal(err)
	}
	if readFile(t, exe) != "MZ old build" {
		t.Fatal("rollback did not restore the previous binary")
	}
	CleanupLeftovers(exe)
	for _, p := range []string{OldPath(exe), NewPath(exe), exe + ".failed"} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("leftover %s not removed", p)
		}
	}
}

func TestStageRejectsAndLeavesExeUntouched(t *testing.T) {
	pub, priv := testKey(t)
	_, otherPriv := testKey(t)
	good := []byte("MZ new build")
	cases := map[string]func() *fakeRelease{
		"sha mismatch": func() *fakeRelease {
			return newFakeRelease(t, "v6.2.3", priv, []byte("MZ tampered"), "v6.2.3", sha(good))
		},
		"wrong key": func() *fakeRelease {
			return newFakeRelease(t, "v6.2.3", otherPriv, good, "v6.2.3", sha(good))
		},
		"signed version differs from tag (replay)": func() *fakeRelease {
			return newFakeRelease(t, "v6.2.4", priv, good, "v6.2.3", sha(good))
		},
		"downgrade": func() *fakeRelease {
			return newFakeRelease(t, "v6.2.1", priv, good, "v6.2.1", sha(good))
		},
		"same version": func() *fakeRelease {
			return newFakeRelease(t, "v6.2.2", priv, good, "v6.2.2", sha(good))
		},
		"not a PE": func() *fakeRelease {
			return newFakeRelease(t, "v6.2.3", priv, []byte("#!/bin/sh"), "v6.2.3", sha([]byte("#!/bin/sh")))
		},
		"missing signature asset": func() *fakeRelease {
			f := newFakeRelease(t, "v6.2.3", priv, good, "v6.2.3", sha(good))
			f.omit = SignatureAsset
			return f
		},
	}
	for name, mk := range cases {
		t.Run(name, func(t *testing.T) {
			f := mk()
			exe := writeExe(t, "MZ old build")
			if _, err := Stage(context.Background(), f.opts(exe, pub)); err == nil {
				t.Fatal("Stage accepted a bad release")
			}
			if readFile(t, exe) != "MZ old build" {
				t.Fatal("running exe was modified")
			}
			for _, p := range []string{OldPath(exe), NewPath(exe)} {
				if _, err := os.Stat(p); err == nil {
					t.Errorf("stray %s left behind", p)
				}
			}
		})
	}
}

func TestStageRejectsForeignAssetURL(t *testing.T) {
	pub, priv := testKey(t)
	good := []byte("MZ new build")
	f := newFakeRelease(t, "v6.2.3", priv, good, "v6.2.3", sha(good))
	o := f.opts(writeExe(t, "MZ old build"), pub)
	o.AssetPrefix = "https://github.com/KeremKalyoncu/ozevpn/releases/download/"
	if _, err := Stage(context.Background(), o); err == nil {
		t.Fatal("assets outside the pinned prefix were accepted")
	}
}

func TestStageSizeLimit(t *testing.T) {
	pub, priv := testKey(t)
	big := append([]byte("MZ"), make([]byte, 4096)...)
	f := newFakeRelease(t, "v6.2.3", priv, big, "v6.2.3", sha(big))
	o := f.opts(writeExe(t, "MZ old build"), pub)
	o.MaxExeBytes = 1024
	if _, err := Stage(context.Background(), o); err == nil {
		t.Fatal("oversized exe accepted")
	}
}

// fakeInstance mimics the new instance's loopback API during a handoff.
type fakeInstance struct {
	version   atomic.Value
	ks        atomic.Bool
	connected atomic.Bool
}

func (fi *fakeInstance) server(t *testing.T, token string) *httptest.Server {
	fi.version.Store("")
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/healthz":
			v := fi.version.Load().(string)
			if v == "" {
				http.Error(w, "starting", http.StatusServiceUnavailable)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "version": v})
		case "/api/status":
			if r.Header.Get("X-OzeVPN-Token") != token {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"running": fi.connected.Load(), "singbox_ready": fi.connected.Load(), "kill_switch_active": fi.ks.Load(),
			})
		}
	}))
	t.Cleanup(s.Close)
	return s
}

func TestWaitHandoffReleasesKillSwitchOnlyAfterNewOneIsActive(t *testing.T) {
	fi := &fakeInstance{}
	s := fi.server(t, "tok")
	var released atomic.Int32
	done := make(chan error, 1)
	go func() {
		done <- WaitHandoff(context.Background(), HandoffOptions{
			BaseURL: s.URL, Token: "tok", WantVersion: "v6.2.3", NeedConnected: true,
			KillSwitchHeld: true, ReleaseKillSwitch: func() { released.Add(1) },
			Exited: make(chan struct{}), Timeout: 5 * time.Second, Poll: 10 * time.Millisecond,
		})
	}()
	time.Sleep(50 * time.Millisecond)
	fi.version.Store("v6.2.3")
	time.Sleep(80 * time.Millisecond)
	if released.Load() != 0 {
		t.Fatal("old kill switch released before the new one was active")
	}
	fi.ks.Store(true)
	time.Sleep(80 * time.Millisecond)
	if released.Load() != 1 {
		t.Fatalf("kill switch released %d times, want 1", released.Load())
	}
	select {
	case err := <-done:
		t.Fatalf("returned before reconnect: %v", err)
	default:
	}
	fi.connected.Store(true)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if released.Load() != 1 {
		t.Fatal("kill switch released more than once")
	}
}

func TestWaitHandoffFailures(t *testing.T) {
	t.Run("wrong version times out", func(t *testing.T) {
		fi := &fakeInstance{}
		s := fi.server(t, "tok")
		fi.version.Store("v6.2.2")
		err := WaitHandoff(context.Background(), HandoffOptions{BaseURL: s.URL, Token: "tok", WantVersion: "v6.2.3",
			Exited: make(chan struct{}), Timeout: 150 * time.Millisecond, Poll: 10 * time.Millisecond})
		if err == nil {
			t.Fatal("accepted wrong version")
		}
	})
	t.Run("kill switch never comes up", func(t *testing.T) {
		fi := &fakeInstance{}
		s := fi.server(t, "tok")
		fi.version.Store("v6.2.3")
		var released atomic.Int32
		err := WaitHandoff(context.Background(), HandoffOptions{BaseURL: s.URL, Token: "tok", WantVersion: "v6.2.3",
			KillSwitchHeld: true, ReleaseKillSwitch: func() { released.Add(1) },
			Exited: make(chan struct{}), Timeout: 150 * time.Millisecond, Poll: 10 * time.Millisecond})
		if err == nil || released.Load() != 0 {
			t.Fatalf("err=%v released=%d", err, released.Load())
		}
	})
	t.Run("process exits", func(t *testing.T) {
		fi := &fakeInstance{}
		s := fi.server(t, "tok")
		exited := make(chan struct{})
		close(exited)
		err := WaitHandoff(context.Background(), HandoffOptions{BaseURL: s.URL, WantVersion: "v6.2.3",
			Exited: exited, Timeout: time.Second, Poll: 10 * time.Millisecond})
		if err != ErrHandoffExited {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("not connected needs nothing more", func(t *testing.T) {
		fi := &fakeInstance{}
		s := fi.server(t, "tok")
		fi.version.Store("v6.2.3")
		if err := WaitHandoff(context.Background(), HandoffOptions{BaseURL: s.URL, WantVersion: "v6.2.3",
			Exited: make(chan struct{}), Timeout: time.Second, Poll: 10 * time.Millisecond}); err != nil {
			t.Fatal(err)
		}
	})
}

func TestCompiledPublicKeyIsValid(t *testing.T) {
	if _, err := PublicKey(); err != nil {
		t.Fatalf("release verification key missing or malformed: %v", err)
	}
}
