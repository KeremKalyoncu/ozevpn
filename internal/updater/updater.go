package updater

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultAssetPrefix pins downloads to this repository's release assets.
	DefaultAssetPrefix = "https://github.com/KeremKalyoncu/ozevpn/releases/download/"

	maxReleaseJSON   = 256 << 10
	maxManifestBytes = 8 << 10
	maxSigBytes      = 1 << 10
	defaultMaxExe    = 256 << 20
)

// Options configures Stage. Zero values get safe defaults, except APIURL, Current and ExePath.
type Options struct {
	Client      *http.Client
	APIURL      string // GitHub "latest release" API URL
	LatestURL   string // optional releases/latest page, used when the API refuses (rate limit)
	AssetPrefix string // every asset URL must start with this
	Current     string // running version, e.g. v6.2.3
	ExePath     string // path of the running executable to replace
	PublicKey   ed25519.PublicKey
	MaxExeBytes int64
	UserAgent   string
}

// Staged is a verified update that has already been swapped into ExePath.
// The previous binary sits at OldPath until Rollback or CleanupLeftovers.
type Staged struct {
	Version string
	ExePath string
	OldPath string
	SHA256  string
}

// NewPath and OldPath name the transient files next to the executable.
func NewPath(exe string) string { return exe + ".new" }
func OldPath(exe string) string { return exe + ".old" }

// Stage downloads the latest release, verifies it against the signed manifest and atomically
// swaps it into ExePath (old binary renamed to ExePath.old). Nothing is changed on any error.
func Stage(ctx context.Context, o Options) (*Staged, error) {
	if o.Client == nil {
		o.Client = &http.Client{Timeout: 10 * time.Minute}
	}
	if o.AssetPrefix == "" {
		o.AssetPrefix = DefaultAssetPrefix
	}
	if o.MaxExeBytes <= 0 {
		o.MaxExeBytes = defaultMaxExe
	}
	if o.UserAgent == "" {
		o.UserAgent = "OzeVPN-Updater/" + o.Current
	}
	if len(o.PublicKey) == 0 {
		pub, err := PublicKey()
		if err != nil {
			return nil, err
		}
		o.PublicKey = pub
	}
	if o.ExePath == "" {
		return nil, errors.New("çalışan exe yolu bilinmiyor")
	}

	tag, assets, err := fetchRelease(ctx, o)
	if err != nil {
		return nil, err
	}
	if CompareVersions(tag, o.Current) <= 0 {
		return nil, fmt.Errorf("zaten güncel (%s)", o.Current)
	}
	for _, name := range []string{ManifestAsset, SignatureAsset, ExeAsset} {
		if assets[name] == "" {
			return nil, fmt.Errorf("%s sürümünde %s yok; tek tık güncelleme bu sürüm için kullanılamaz", tag, name)
		}
	}

	manifest, err := download(ctx, o, assets[ManifestAsset], maxManifestBytes)
	if err != nil {
		return nil, err
	}
	sig, err := download(ctx, o, assets[SignatureAsset], maxSigBytes)
	if err != nil {
		return nil, err
	}
	m, err := VerifyManifest(manifest, sig, o.PublicKey)
	if err != nil {
		return nil, err
	}
	// The signed version must match the release tag and be newer: blocks replay of an old,
	// validly signed manifest (downgrade) under a newer-looking release.
	if m.Version != tag {
		return nil, fmt.Errorf("imzalı sürüm (%s) ile yayın etiketi (%s) uyuşmuyor", m.Version, tag)
	}
	if CompareVersions(m.Version, o.Current) <= 0 {
		return nil, errors.New("imzalı sürüm mevcut sürümden yeni değil (geri sürüm engellendi)")
	}

	newPath := NewPath(o.ExePath)
	_ = os.Remove(newPath)
	sum, err := downloadToFile(ctx, o, assets[ExeAsset], newPath)
	if err != nil {
		_ = os.Remove(newPath)
		return nil, err
	}
	if sum != m.SHA256[ExeAsset] {
		_ = os.Remove(newPath)
		return nil, fmt.Errorf("SHA-256 uyuşmazlığı: imzalı=%s indirilen=%s", m.SHA256[ExeAsset], sum)
	}
	if err := checkPE(newPath); err != nil {
		_ = os.Remove(newPath)
		return nil, err
	}

	oldPath := OldPath(o.ExePath)
	_ = os.Remove(oldPath)
	// Windows lets a running image be renamed (not deleted), so the swap is two renames.
	if err := os.Rename(o.ExePath, oldPath); err != nil {
		_ = os.Remove(newPath)
		return nil, fmt.Errorf("çalışan exe yedeklenemedi: %w", err)
	}
	if err := os.Rename(newPath, o.ExePath); err != nil {
		_ = os.Rename(oldPath, o.ExePath)
		_ = os.Remove(newPath)
		return nil, fmt.Errorf("yeni exe yerleştirilemedi: %w", err)
	}
	return &Staged{Version: m.Version, ExePath: o.ExePath, OldPath: oldPath, SHA256: sum}, nil
}

// Rollback puts the previous binary back at ExePath.
func (s *Staged) Rollback() error {
	failed := s.ExePath + ".failed"
	_ = os.Remove(failed)
	if err := os.Rename(s.ExePath, failed); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("başarısız sürüm kenara alınamadı: %w", err)
	}
	if err := os.Rename(s.OldPath, s.ExePath); err != nil {
		_ = os.Rename(failed, s.ExePath)
		return fmt.Errorf("önceki sürüm geri yüklenemedi: %w", err)
	}
	return nil
}

// CleanupLeftovers removes .old/.new/.failed files from an earlier update. Files still in use
// (e.g. the previous instance has not exited yet) are skipped silently.
func CleanupLeftovers(exe string) {
	for _, p := range []string{OldPath(exe), NewPath(exe), exe + ".failed"} {
		_ = os.Remove(p)
	}
}

// CheckWritable reports whether the executable's folder accepts the swap files.
func CheckWritable(exe string) error {
	probe := filepath.Join(filepath.Dir(exe), ".ozevpn-update-probe")
	f, err := os.OpenFile(probe, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return fmt.Errorf("kurulum klasörüne yazılamıyor (%s)", filepath.Dir(exe))
	}
	_ = f.Close()
	_ = os.Remove(probe)
	return nil
}

// CompareVersions compares vX.Y.Z strings: -1, 0, +1. Unparseable parts count as 0.
func CompareVersions(a, b string) int {
	pa, pb := versionParts(a), versionParts(b)
	for i := range 3 {
		if pa[i] != pb[i] {
			if pa[i] < pb[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func versionParts(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	var out [3]int
	for i, p := range strings.SplitN(v, ".", 3) {
		if n, err := strconv.Atoi(p); err == nil && n >= 0 {
			out[i] = n
		}
	}
	return out
}

func fetchRelease(ctx context.Context, o Options) (string, map[string]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, o.APIURL, nil)
	if err != nil {
		return "", nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", o.UserAgent)
	resp, err := o.Client.Do(req)
	if err != nil {
		return "", nil, fmt.Errorf("GitHub'a ulaşılamadı: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		if o.LatestURL != "" {
			if tag, rErr := LatestTagViaRedirect(ctx, o.Client, o.LatestURL, o.UserAgent); rErr == nil {
				return tag, releaseAssetsFor(o.AssetPrefix, tag), nil
			}
		}
		return "", nil, fmt.Errorf("GitHub yanıtı HTTP %d", resp.StatusCode)
	}
	var rel struct {
		TagName string `json:"tag_name"`
		Assets  []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxReleaseJSON)).Decode(&rel); err != nil {
		return "", nil, errors.New("geçersiz GitHub sürüm yanıtı")
	}
	if !versionRe.MatchString(rel.TagName) {
		return "", nil, fmt.Errorf("beklenmeyen sürüm etiketi %q", rel.TagName)
	}
	assets := map[string]string{}
	for _, a := range rel.Assets {
		if strings.HasPrefix(a.URL, o.AssetPrefix+rel.TagName+"/") {
			assets[a.Name] = a.URL
		}
	}
	return rel.TagName, assets, nil
}

func get(ctx context.Context, o Options, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", o.UserAgent)
	resp, err := o.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("indirme başarısız: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("indirme HTTP %d", resp.StatusCode)
	}
	return resp, nil
}

func download(ctx context.Context, o Options, url string, limit int64) ([]byte, error) {
	resp, err := get(ctx, o, url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, errors.New("indirilen dosya beklenenden büyük")
	}
	return b, nil
}

func downloadToFile(ctx context.Context, o Options, url, dst string) (string, error) {
	resp, err := get(ctx, o, url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return "", fmt.Errorf("kurulum klasörüne yazılamıyor: %w", err)
	}
	h := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, o.MaxExeBytes+1))
	closeErr := f.Close()
	if copyErr != nil {
		return "", fmt.Errorf("indirme yarıda kaldı: %w", copyErr)
	}
	if closeErr != nil {
		return "", closeErr
	}
	if n > o.MaxExeBytes {
		return "", errors.New("indirilen exe boyut sınırını aşıyor")
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func checkPE(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var hdr [2]byte
	if _, err := io.ReadFull(f, hdr[:]); err != nil || hdr != [2]byte{'M', 'Z'} {
		return errors.New("indirilen dosya Windows programı değil")
	}
	return nil
}
