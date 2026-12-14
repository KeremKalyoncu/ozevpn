package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"ozevpn/internal/catalog"
	"ozevpn/internal/config"
)

func TestGenkeyExportSign(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "keys", "catalog.key")
	pubFile := filepath.Join(dir, "pubkey.txt")
	if err := os.WriteFile(pubFile, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"-genkey", "-key", keyPath, "-pubkey-file", pubFile}); err != nil {
		t.Fatal(err)
	}
	// A second run must not replace a key that installed copies already trust.
	if err := run([]string{"-genkey", "-key", keyPath, "-pubkey-file", pubFile}); err == nil {
		t.Error("existing private key overwritten")
	}
	if err := run([]string{"-genkey", "-key", filepath.Join(dir, "other.key"), "-pubkey-file", pubFile}); err == nil {
		t.Error("existing public key overwritten")
	}

	pubB64, _ := os.ReadFile(pubFile)
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(pubB64)))
	if err != nil || len(raw) != ed25519.PublicKeySize {
		t.Fatalf("public key file: %q %v", pubB64, err)
	}
	pub := ed25519.PublicKey(raw)
	saved := compiledKey
	t.Cleanup(func() { compiledKey = saved })
	compiledKey = func() (ed25519.PublicKey, bool, error) { return pub, true, nil }

	out := filepath.Join(dir, "catalog", "catalog.json")
	if err := run([]string{"-export", out}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"-key", keyPath, out}); err != nil {
		t.Fatalf("sign: %v", err)
	}
	data, _ := os.ReadFile(out)
	sig, _ := os.ReadFile(out + catalog.SigSuffix)
	c, err := catalog.Verify(data, sig, pub)
	if err != nil || c.Version <= config.BuiltinCatalogVersion || len(c.Services) != len(config.Services()) {
		t.Fatalf("signed export does not verify: version=%d err=%v", c.Version, err)
	}

	// A catalog the app would ignore (not newer than the built-in one) is not signed.
	var stale config.Catalog
	_ = json.Unmarshal(data, &stale)
	stale.Version = config.BuiltinCatalogVersion
	b, _ := json.Marshal(stale)
	stalePath := filepath.Join(dir, "stale.json")
	_ = os.WriteFile(stalePath, b, 0o644)
	if err := run([]string{"-key", keyPath, stalePath}); err == nil {
		t.Error("stale version signed")
	}
	// Nor is one signed with a key the app does not carry.
	compiledKey = func() (ed25519.PublicKey, bool, error) { return nil, false, nil }
	if err := run([]string{"-key", keyPath, out}); err == nil {
		t.Error("signed although no public key is compiled in")
	}
}

func TestExportVersion(t *testing.T) {
	out := filepath.Join(t.TempDir(), "c.json")
	if err := exportBuiltin(out, time.Date(2030, 1, 2, 12, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	var c config.Catalog
	b, _ := os.ReadFile(out)
	if err := json.Unmarshal(b, &c); err != nil || c.Version != 2030010201 {
		t.Errorf("version = %d (%v), want 2030010201", c.Version, err)
	}
	// A clock behind the built-in catalog still yields a version the app accepts.
	if err := exportBuiltin(out, time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(out)
	_ = json.Unmarshal(b, &c)
	if c.Version <= config.BuiltinCatalogVersion {
		t.Errorf("version %d not above built-in", c.Version)
	}
}

func TestBadInput(t *testing.T) {
	dir := t.TempDir()
	if err := run(nil); err == nil {
		t.Error("no arguments accepted")
	}
	bad := filepath.Join(dir, "bad.key")
	_ = os.WriteFile(bad, []byte("not a key"), 0o600)
	if _, err := loadKey(bad); err == nil {
		t.Error("garbage key accepted")
	}
	if _, err := loadKey(filepath.Join(dir, "missing.key")); err == nil {
		t.Error("missing key accepted")
	}
}
