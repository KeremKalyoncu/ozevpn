package embedded

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func buildTestRuntimeZip(t *testing.T, files map[string][]byte) []byte {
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
	return buf.Bytes()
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

func TestExtractZipSafeRejectsZipSlip(t *testing.T) {
	badZip := buildTestRuntimeZip(t, map[string][]byte{
		"../evil.exe": []byte("malicious"),
	})
	if err := extractZipSafe(badZip, t.TempDir()); err == nil {
		t.Fatal("expected Zip Slip path traversal to be rejected")
	}
}
