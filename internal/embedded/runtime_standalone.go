//go:build standalone

package embedded

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"fmt"
	"io"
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

// verifyExtractedZip validates that every file entry inside data exists under destDir
// and matches its exact SHA-256 digest byte-for-byte.
func verifyExtractedZip(data []byte, destDir string) bool {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return false
	}
	cleanDest := filepath.Clean(destDir)
	for _, f := range zr.File {
		isDir := f.FileInfo().IsDir() || strings.HasSuffix(f.Name, "/") || strings.HasSuffix(f.Name, "\\")
		if isDir {
			continue
		}
		rel := filepath.Clean(strings.ReplaceAll(f.Name, "\\", "/"))
		if strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
			return false
		}
		outPath := filepath.Join(cleanDest, rel)
		if !strings.HasPrefix(outPath, cleanDest+string(os.PathSeparator)) && outPath != cleanDest {
			return false
		}
		rc, err := f.Open()
		if err != nil {
			return false
		}
		wantH := sha256.New()
		_, copyErr := io.Copy(wantH, rc)
		_ = rc.Close()
		if copyErr != nil {
			return false
		}
		diskFile, err := os.Open(outPath)
		if err != nil {
			return false
		}
		gotH := sha256.New()
		_, diskErr := io.Copy(gotH, diskFile)
		_ = diskFile.Close()
		if diskErr != nil {
			return false
		}
		if !bytes.Equal(wantH.Sum(nil), gotH.Sum(nil)) {
			return false
		}
	}
	return true
}

func extractZipSafe(data []byte, destDir string) error {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	cleanDest := filepath.Clean(destDir)
	if err := os.MkdirAll(cleanDest, 0700); err != nil {
		return err
	}
	for _, f := range zr.File {
		// Normalize Windows/Unix separators and block Zip Slip path traversal
		isDir := f.FileInfo().IsDir() || strings.HasSuffix(f.Name, "/") || strings.HasSuffix(f.Name, "\\")
		rel := filepath.Clean(strings.ReplaceAll(f.Name, "\\", "/"))
		if strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
			return fmt.Errorf("geçersiz arşiv yolu engellendi: %s", f.Name)
		}
		outPath := filepath.Join(cleanDest, rel)
		if !strings.HasPrefix(outPath, cleanDest+string(os.PathSeparator)) && outPath != cleanDest {
			return fmt.Errorf("arşiv yol kaçışı engellendi: %s", f.Name)
		}
		if isDir {
			if err := os.MkdirAll(outPath, 0700); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(outPath), 0700); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		outFile, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0700)
		if err != nil {
			_ = rc.Close()
			return err
		}
		_, copyErr := io.Copy(outFile, rc)
		_ = rc.Close()
		_ = outFile.Close()
		if copyErr != nil {
			return copyErr
		}
	}
	return nil
}
