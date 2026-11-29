//go:build standalone

package embedded

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ozevpn/internal/secfs"
)

//go:embed runtime.zip
var runtimeZip []byte

// EnsureRuntime extracts the embedded sing-box and Tor binaries into a protected
// runtime directory and verifies SHA-256 integrity of every extracted binary on
// every launch before returning (eliminating TOCTOU / tampered-cache LPE risks).
//
// When OzeVPN.exe runs from an Administrator-protected Program Files directory,
// binaries are placed under <ProgramFiles>\OzeVPN\runtime\<hash>\ (non-admin
// users cannot write there). Otherwise they are placed under %LOCALAPPDATA%.
func EnsureRuntime(fallbackDir string) (string, error) {
	if len(runtimeZip) == 0 {
		return fallbackDir, nil
	}
	sum := sha256.Sum256(runtimeZip)
	tag := hex.EncodeToString(sum[:6])

	targetRoot, underProgramFiles := selectRuntimeRoot(tag)
	if verifyExtractedZip(runtimeZip, targetRoot) {
		return targetRoot, nil
	}

	if err := extractZipSafe(runtimeZip, targetRoot); err != nil {
		return fallbackDir, fmt.Errorf("gömülü çalışma zamanı çıkarılamadı: %w", err)
	}
	if !verifyExtractedZip(runtimeZip, targetRoot) {
		return fallbackDir, fmt.Errorf("gömülü çalışma zamanı bütünlük doğrulaması başarısız")
	}
	if !underProgramFiles {
		_ = secfs.RestrictDirOwnerOnly(targetRoot)
	}
	return targetRoot, nil
}

func selectRuntimeRoot(tag string) (string, bool) {
	if exe, err := os.Executable(); err == nil && exe != "" {
		cleanExe := filepath.Clean(exe)
		lowExe := strings.ToLower(cleanExe)
		for _, envKey := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
			pf := strings.TrimSpace(os.Getenv(envKey))
			if pf == "" {
				continue
			}
			lowPF := strings.ToLower(filepath.Clean(pf)) + string(os.PathSeparator)
			if strings.HasPrefix(lowExe, lowPF) {
				return filepath.Join(filepath.Dir(cleanExe), "runtime", tag), true
			}
		}
	}
	localApp := os.Getenv("LOCALAPPDATA")
	if localApp == "" {
		home, _ := os.UserHomeDir()
		localApp = filepath.Join(home, "AppData", "Local")
	}
	return filepath.Join(localApp, "OzeVPN", "runtime", tag), false
}
