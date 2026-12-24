package embedded

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// archiveTag names the runtime folder after the archive's digest. The reader is wrapped so
// hashing goes through a small buffer instead of copying the whole archive.
func archiveTag(data string) string {
	h := sha256.New()
	_, _ = io.Copy(h, io.NewSectionReader(strings.NewReader(data), 0, int64(len(data))))
	return hex.EncodeToString(h.Sum(nil)[:6])
}

// zipTarget returns where the archive entry name belongs under destDir. It refuses every name
// that is not a plain relative path: "..", rooted and UNC paths, drive letters, NTFS streams
// ("a.exe:b") and device names ("NUL").
func zipTarget(destDir, name string) (string, error) {
	slashed := strings.ReplaceAll(name, "\\", "/")
	rel := filepath.FromSlash(slashed)
	if strings.Contains(slashed, ":") || !filepath.IsLocal(rel) {
		return "", fmt.Errorf("geçersiz arşiv yolu engellendi: %s", name)
	}
	return filepath.Join(destDir, rel), nil
}

// verifyExtractedZip validates that every file entry inside zipData exists under destDir
// and matches its exact SHA-256 digest byte-for-byte.
func verifyExtractedZip(data string, destDir string) bool {
	zr, err := zip.NewReader(strings.NewReader(data), int64(len(data)))
	if err != nil {
		return false
	}
	for _, f := range zr.File {
		isDir := f.FileInfo().IsDir() || strings.HasSuffix(f.Name, "/") || strings.HasSuffix(f.Name, "\\")
		if isDir {
			continue
		}
		outPath, err := zipTarget(destDir, f.Name)
		if err != nil {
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

func extractZipSafe(data string, destDir string) error {
	zr, err := zip.NewReader(strings.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(destDir, 0700); err != nil {
		return err
	}
	for _, f := range zr.File {
		isDir := f.FileInfo().IsDir() || strings.HasSuffix(f.Name, "/") || strings.HasSuffix(f.Name, "\\")
		outPath, err := zipTarget(destDir, f.Name)
		if err != nil {
			return err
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
