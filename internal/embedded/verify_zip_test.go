package embedded

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func buildTestRuntimeZip(t *testing.T, files map[string][]byte) string {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create %s: %v", name, err)
		}
		if _, err := w.Write(content); err != nil {
			t.Fatalf("zip write %s: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.String()
}

func TestVerifyExtractedZipDetectsSingleByteTampering(t *testing.T) {
	zipData := buildTestRuntimeZip(t, map[string][]byte{
		"sing-box.exe":    []byte("official-sing-box-binary-payload-v1"),
		"tor/tor/tor.exe": []byte("official-tor-binary-payload-v1"),
	})

	dest := t.TempDir()
	if verifyExtractedZip(zipData, dest) {
		t.Fatal("empty directory must fail integrity check")
	}
	if err := extractZipSafe(zipData, dest); err != nil {
		t.Fatalf("extractZipSafe failed: %v", err)
	}
	if !verifyExtractedZip(zipData, dest) {
		t.Fatal("freshly extracted archive must pass SHA-256 verification")
	}

	// Flip 1 single byte in extracted sing-box.exe (simulates local tampering / LPE attempt)
	sbPath := filepath.Join(dest, "sing-box.exe")
	raw, err := os.ReadFile(sbPath)
	if err != nil {
		t.Fatal(err)
	}
	raw[len(raw)-1] ^= 0xFF
	if err := os.WriteFile(sbPath, raw, 0700); err != nil {
		t.Fatal(err)
	}
	if verifyExtractedZip(zipData, dest) {
		t.Fatal("tampered binary (1-byte flip) MUST fail SHA-256 verification")
	}

	// Re-extraction restores clean verified state
	if err := extractZipSafe(zipData, dest); err != nil {
		t.Fatalf("re-extract failed: %v", err)
	}
	if !verifyExtractedZip(zipData, dest) {
		t.Fatal("re-extracted binary must pass SHA-256 verification")
	}
}

func TestZipRejectsNamesOutsideTheDestination(t *testing.T) {
	root := t.TempDir()
	dest := filepath.Join(root, "runtime")
	for _, name := range []string{
		"../evil.exe", "a/../../evil.exe", `..\evil.exe`, `a\..\..\evil.exe`,
		"/evil.exe", `\evil.exe`, `\\host\share\evil.exe`, "//host/share/evil.exe",
		"C:/evil.exe", `C:\evil.exe`, "C:evil.exe", "sing-box.exe:evil",
		"../runtime-evil/evil.exe", `..\runtime-evil\evil.exe`, // a sibling that shares the prefix
	} {
		archive := buildTestRuntimeZip(t, map[string][]byte{name: []byte("malicious")})
		if err := extractZipSafe(archive, dest); err == nil {
			t.Errorf("%q was extracted", name)
		}
		if verifyExtractedZip(archive, dest) {
			t.Errorf("%q passed verification", name)
		}
	}
	// Only the empty destination may exist, and nothing next to it.
	outside, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	inside, err := os.ReadDir(dest)
	if err != nil {
		t.Fatal(err)
	}
	if len(outside) != 1 || len(inside) != 0 {
		t.Fatalf("files were written: %v %v", outside, inside)
	}
}

func TestZipAcceptsBackslashFolders(t *testing.T) {
	dest := t.TempDir()
	archive := buildTestRuntimeZip(t, map[string][]byte{`bin\tor\tor.exe`: []byte("tor"), "bin/..data": []byte("x")})
	if err := extractZipSafe(archive, dest); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, "bin", "tor", "tor.exe")); err != nil || !verifyExtractedZip(archive, dest) {
		t.Fatalf("backslash folders must extract and verify: %v", err)
	}
}

// The tag names the runtime folder, so it must stay the digest of the whole archive.
func TestArchiveTagIsDigestPrefix(t *testing.T) {
	data := buildTestRuntimeZip(t, map[string][]byte{"sing-box.exe": []byte("payload")})
	sum := sha256.Sum256([]byte(data))
	if got, want := archiveTag(data), hex.EncodeToString(sum[:6]); got != want {
		t.Fatalf("archiveTag = %q, want %q", got, want)
	}
}
