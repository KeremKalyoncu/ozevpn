// Package catalog keeps the service catalog current from a signed file in the repository.
//
// Trust model: catalog.json says which app or site leaves through which route, so a forged one
// could pull traffic off the tunnel. Every catalog is signed with an Ed25519 key whose private
// half stays on the maintainer's own computer (not in CI); its public half is compiled in from
// pubkey.txt. A catalog is used only when its signature checks out, it passes
// config.ValidateCatalog, and its version is higher than the one running (no replay of an old
// catalog). With no public key compiled in, nothing is downloaded at all.
package catalog

import (
	"bytes"
	"context"
	"crypto/ed25519"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ozevpn/internal/config"
)

const (
	// DefaultURL is the published catalog; its signature is the same URL with SigSuffix.
	DefaultURL = "https://raw.githubusercontent.com/KeremKalyoncu/ozevpn/main/catalog/catalog.json"
	SigSuffix  = ".sig"
	// CacheFile holds the last good catalog with its signature, next to the config.
	CacheFile = "catalog-cache.json"

	maxCatalogBytes = 512 << 10
	fetchTimeout    = 20 * time.Second
	firstDelay      = 1 * time.Minute
	interval        = 24 * time.Hour
)

//go:embed pubkey.txt
var publicKeyB64 string

// ErrRejected marks a catalog that arrived but must not be used: a bad signature or content
// that fails validation. Unlike a network error, it points at tampering or a publishing slip.
var ErrRejected = errors.New("katalog reddedildi")

// PublicKey returns the compiled-in catalog key; ok is false when none is set, which turns
// remote catalogs off.
func PublicKey() (ed25519.PublicKey, bool, error) {
	s := strings.TrimSpace(publicKeyB64)
	if s == "" {
		return nil, false, nil
	}
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, false, errors.New("catalog/pubkey.txt geçerli bir Ed25519 açık anahtarı değil")
	}
	return ed25519.PublicKey(raw), true, nil
}

// Sign returns the .sig file content for data: one line of standard base64.
func Sign(data []byte, priv ed25519.PrivateKey) []byte {
	return []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(priv, data)) + "\n")
}

// Verify checks sig over the exact bytes of data and returns the parsed, validated catalog.
func Verify(data, sig []byte, pub ed25519.PublicKey) (config.Catalog, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
	if err != nil || len(raw) != ed25519.SignatureSize || !ed25519.Verify(pub, data, raw) {
		return config.Catalog{}, fmt.Errorf("%w: imza geçersiz", ErrRejected)
	}
	var c config.Catalog
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return config.Catalog{}, fmt.Errorf("%w: okunamadı: %v", ErrRejected, err)
	}
	if err := config.ValidateCatalog(c); err != nil {
		return config.Catalog{}, fmt.Errorf("%w: %v", ErrRejected, err)
	}
	return c, nil
}

// cacheEntry stores the signed bytes as they were downloaded, so the cache is verified again on
// every start like a fresh download.
type cacheEntry struct {
	Data []byte `json:"data"`
	Sig  []byte `json:"sig"`
}

// Updater downloads, verifies, caches and applies the catalog.
type Updater struct {
	Dir    string // where CacheFile lives
	URL    string
	Pub    ed25519.PublicKey
	Client *http.Client
}

// LoadCache applies the cached catalog, if one is there and still valid. A missing cache is not
// an error.
func (u *Updater) LoadCache() (bool, error) {
	b, err := os.ReadFile(filepath.Join(u.Dir, CacheFile))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var e cacheEntry
	if err := json.Unmarshal(b, &e); err != nil {
		return false, fmt.Errorf("katalog önbelleği bozuk: %w", err)
	}
	c, err := Verify(e.Data, e.Sig, u.Pub)
	if err != nil {
		return false, err
	}
	return config.ApplyCatalog(c)
}

// Fetch downloads the catalog and its signature; a valid, newer one is cached and applied.
func (u *Updater) Fetch(ctx context.Context) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	data, err := u.get(ctx, u.URL)
	if err != nil {
		return false, err
	}
	sig, err := u.get(ctx, u.URL+SigSuffix)
	if err != nil {
		return false, err
	}
	c, err := Verify(data, sig, u.Pub)
	if err != nil {
		return false, err
	}
	if c.Version <= config.CatalogVersion() {
		return false, nil
	}
	if err := u.writeCache(cacheEntry{Data: data, Sig: sig}); err != nil {
		return false, err
	}
	return config.ApplyCatalog(c)
}

func (u *Updater) get(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "OzeVPN-Catalog")
	client := u.Client
	if client == nil {
		client = &http.Client{Timeout: fetchTimeout}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("katalog sunucusuna ulaşılamadı: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("katalog alınamadı (HTTP %d)", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxCatalogBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxCatalogBytes {
		return nil, errors.New("katalog dosyası çok büyük")
	}
	return b, nil
}

// writeCache replaces the cache in one rename, so a crash never leaves half a file.
func (u *Updater) writeCache(e cacheEntry) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	path := filepath.Join(u.Dir, CacheFile)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Start checks for a new catalog a minute after startup and then once a day, unless the user
// turned update checks off. onApplied runs after a new catalog becomes active.
func (u *Updater) Start(ctx context.Context, disabled func() bool, onApplied func()) {
	go func() {
		timer := time.NewTimer(firstDelay)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
			}
			if !disabled() {
				u.tick(ctx, onApplied)
			}
			timer.Reset(interval)
		}
	}()
}

func (u *Updater) tick(ctx context.Context, onApplied func()) {
	applied, err := u.Fetch(ctx)
	if err != nil {
		// Unreachable or not published yet is routine; a rejected catalog is worth a warning.
		level := slog.LevelDebug
		if errors.Is(err, ErrRejected) {
			level = slog.LevelWarn
		}
		slog.Log(ctx, level, "catalog_update_failed", "error", err)
		return
	}
	if applied {
		slog.Info("catalog_updated", "version", config.CatalogVersion())
		if onApplied != nil {
			onApplied()
		}
	}
}
