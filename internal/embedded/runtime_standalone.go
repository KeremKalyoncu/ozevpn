//go:build standalone

package embedded

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"ozevpn/internal/secfs"
	"ozevpn/internal/winapi"
)

// A string, not []byte: it stays in the read-only section, so Windows does not charge the whole
// archive to the process's private memory.
//
//go:embed runtime.zip
var runtimeZip string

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
	tag := archiveTag(runtimeZip)

	targetRoot, underProgramFiles := selectRuntimeRoot(tag)
	// Older versions' folders are dead weight; drop them in the background (in-use ones stay).
	go func() {
		pruneOldRuntimes(filepath.Dir(targetRoot), tag)
		if underProgramFiles {
			// Portable runs before the installer extracted to %LOCALAPPDATA%; nothing uses it now.
			pruneOldRuntimes(filepath.Join(localAppData(), "OzeVPN", "runtime"), "")
		}
	}()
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
	// OzeVPN runs elevated: an elevated process must not run binaries from a folder the
	// unelevated user can write (%LOCALAPPDATA%). A portable exe started elevated therefore
	// extracts under %ProgramFiles%\OzeVPN as well.
	if winapi.IsElevated() {
		pf := strings.TrimSpace(os.Getenv("ProgramFiles"))
		if pf == "" {
			pf = `C:\Program Files`
		}
		return filepath.Join(pf, "OzeVPN", "runtime", tag), true
	}
	return filepath.Join(localAppData(), "OzeVPN", "runtime", tag), false
}

func localAppData() string {
	if localApp := os.Getenv("LOCALAPPDATA"); localApp != "" {
		return localApp
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, "AppData", "Local")
}
