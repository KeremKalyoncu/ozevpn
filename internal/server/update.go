package server

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"ozevpn/internal/config"
	"ozevpn/internal/updater"
)

// AppVersion is the current OzeVPN semantic version (overrideable via -ldflags).
var AppVersion = "v6.2.5"

const (
	latestReleaseAPI = "https://api.github.com/repos/KeremKalyoncu/ozevpn/releases/latest"
	installOneLiner  = "irm https://raw.githubusercontent.com/KeremKalyoncu/ozevpn/main/scripts/install.ps1 | iex"
)

type updateCheckResult struct {
	Current         string `json:"current"`
	Latest          string `json:"latest"`
	UpdateAvailable bool   `json:"update_available"`
	ReleaseURL      string `json:"release_url"`
	PublishedAt     string `json:"published_at,omitempty"`
	InstallCmd      string `json:"install_cmd"`
}

// compareSemVer compares two vX.Y.Z strings; returns -1 if a<b, 0 if equal, +1 if a>b.
func compareSemVer(a, b string) int {
	pa := parseSemVerParts(a)
	pb := parseSemVerParts(b)
	for i := range 3 {
		if pa[i] < pb[i] {
			return -1
		}
		if pa[i] > pb[i] {
			return 1
		}
	}
	return 0
}

func parseSemVerParts(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if idx := strings.IndexAny(v, "-+"); idx != -1 {
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		if n, err := strconv.Atoi(parts[i]); err == nil && n >= 0 {
			out[i] = n
		}
	}
	return out
}

// latestReleaseAPIURL and latestReleasePageURL are variables only so tests can point them at an
// httptest server.
var (
	latestReleaseAPIURL  = latestReleaseAPI
	latestReleasePageURL = updater.DefaultLatestPageURL
)

// cachedUpdate holds the most recent successful check (manual or automatic) so the panel can
// show "update available" on open without issuing a network request of its own.
var cachedUpdate struct {
	mu        sync.Mutex
	res       *updateCheckResult
	checkedAt time.Time
}

func storeCachedUpdate(res updateCheckResult) {
	cachedUpdate.mu.Lock()
	defer cachedUpdate.mu.Unlock()
	r := res
	cachedUpdate.res = &r
	cachedUpdate.checkedAt = time.Now()
}

func loadCachedUpdate() (updateCheckResult, time.Time, bool) {
	cachedUpdate.mu.Lock()
	defer cachedUpdate.mu.Unlock()
	if cachedUpdate.res == nil {
		return updateCheckResult{}, time.Time{}, false
	}
	return *cachedUpdate.res, cachedUpdate.checkedAt, true
}

// fetchLatestRelease asks the GitHub Releases API for the latest tag. Only the tag name, release
// URL and publish date are read; nothing about the user or the device is sent besides the
// User-Agent carrying the running version.
func fetchLatestRelease(ctx context.Context) (updateCheckResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestReleaseAPIURL, nil)
	if err != nil {
		return updateCheckResult{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "OzeVPN-UpdateCheck/"+AppVersion)

	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return updateCheckResult{}, fmt.Errorf("GitHub sürüm sunucusuna ulaşılamadı: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil || resp.StatusCode != http.StatusOK {
		// 403/429: the API's per-IP limit, easily used up on shared Tor/WARP exit IPs.
		tag, rErr := updater.LatestTagViaRedirect(ctx, client, latestReleasePageURL, "OzeVPN-UpdateCheck/"+AppVersion)
		if rErr != nil {
			return updateCheckResult{}, fmt.Errorf("GitHub sürüm bilgisi alınamadı (HTTP %d)", resp.StatusCode)
		}
		res := updateCheckResult{
			Current:         AppVersion,
			Latest:          tag,
			UpdateAvailable: compareSemVer(AppVersion, tag) < 0,
			ReleaseURL:      strings.TrimSuffix(latestReleasePageURL, "/latest") + "/tag/" + tag,
			InstallCmd:      installOneLiner,
		}
		storeCachedUpdate(res)
		return res, nil
	}
	var gh struct {
		TagName     string `json:"tag_name"`
		HTMLURL     string `json:"html_url"`
		PublishedAt string `json:"published_at"`
	}
	if err := json.Unmarshal(body, &gh); err != nil || strings.TrimSpace(gh.TagName) == "" {
		return updateCheckResult{}, errors.New("geçersiz GitHub sürüm yanıtı")
	}
	relURL := strings.TrimSpace(gh.HTMLURL)
	if !strings.HasPrefix(relURL, "https://github.com/KeremKalyoncu/ozevpn/") {
		relURL = "https://github.com/KeremKalyoncu/ozevpn/releases"
	}
	res := updateCheckResult{
		Current:         AppVersion,
		Latest:          strings.TrimSpace(gh.TagName),
		UpdateAvailable: compareSemVer(AppVersion, gh.TagName) < 0,
		ReleaseURL:      relURL,
		PublishedAt:     gh.PublishedAt,
		InstallCmd:      installOneLiner,
	}
	storeCachedUpdate(res)
	return res, nil
}

// handleUpdateCheck performs an explicit, user-triggered check against GitHub Releases.
func (s *apiServer) handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	res, err := fetchLatestRelease(r.Context())
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// handleUpdateStatus returns the last cached check result without touching the network.
func (s *apiServer) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	res, at, ok := loadCachedUpdate()
	out := map[string]any{
		"current":    AppVersion,
		"auto_check": !s.store.Get().DisableUpdateCheck,
		"checked":    ok,
	}
	if ok {
		out["latest"] = res.Latest
		out["update_available"] = res.UpdateAvailable
		out["release_url"] = res.ReleaseURL
		out["install_cmd"] = res.InstallCmd
		out["checked_at"] = at.UTC().Format(time.RFC3339)
	}
	writeJSON(w, http.StatusOK, out)
}

const (
	autoUpdateFirstDelay = 2 * time.Minute
	autoUpdateInterval   = 24 * time.Hour
)

// autoUpdateTick runs one automatic check unless the user disabled it, and calls notify at most
// once per newly seen version. It returns the version that has now been announced.
func autoUpdateTick(ctx context.Context, store *config.Store, notified string, notify func(latest, releaseURL string)) string {
	if store == nil || store.Get().DisableUpdateCheck {
		return notified
	}
	res, err := fetchLatestRelease(ctx)
	if err != nil {
		slog.Debug("update_check_failed", "error", err)
		return notified
	}
	if res.UpdateAvailable && res.Latest != notified {
		slog.Info("update_available", "current", res.Current, "latest", res.Latest)
		if notify != nil {
			notify(res.Latest, res.ReleaseURL)
		}
		return res.Latest
	}
	return notified
}

// StartAutoUpdateCheck checks GitHub Releases shortly after startup and then once a day, unless
// disable_update_check is set. It only reads the public latest-release tag and runs for the
// lifetime of the process.
func StartAutoUpdateCheck(ctx context.Context, store *config.Store, notify func(latest, releaseURL string)) {
	go func() {
		timer := time.NewTimer(autoUpdateFirstDelay)
		defer timer.Stop()
		notified := ""
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
			}
			notified = autoUpdateTick(ctx, store, notified, notify)
			timer.Reset(autoUpdateInterval)
		}
	}()
}

// updateAssetPrefix pins one-click update downloads to this repository's release assets.
var updateAssetPrefix = updater.DefaultAssetPrefix

var updateApplying atomic.Bool

// Test seams: the running executable and the release verification key (nil = compiled-in key).
var (
	updateExePath = func() (string, error) {
		exe, err := os.Executable()
		if err != nil {
			return "", err
		}
		return filepath.EvalSymlinks(exe)
	}
	updatePublicKey ed25519.PublicKey
)

// handleUpdateApply downloads the latest release, verifies its Ed25519-signed manifest and the
// exe's SHA-256, swaps the binary in place and hands control to the new instance (OnUpdateStaged),
// which keeps the session token and, when connected, reconnects behind the kill switch.
func (s *apiServer) handleUpdateApply(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
		return
	}
	fail := func(status int, msg string) {
		writeJSON(w, status, map[string]any{"error": msg, "install_cmd": installOneLiner})
	}
	if s.onUpdateStaged == nil {
		fail(http.StatusNotImplemented, "tek tık güncelleme bu çalıştırma biçiminde kullanılamıyor")
		return
	}
	if s.build.Commit == "dev" {
		fail(http.StatusConflict, "geliştirme derlemesi kendini güncellemez")
		return
	}
	if !updateApplying.CompareAndSwap(false, true) {
		fail(http.StatusConflict, "güncelleme zaten sürüyor")
		return
	}
	exe, err := updateExePath()
	if err != nil {
		updateApplying.Store(false)
		fail(http.StatusInternalServerError, "çalışan exe yolu bulunamadı")
		return
	}
	if err := updater.CheckWritable(exe); err != nil {
		updateApplying.Store(false)
		fail(http.StatusConflict, err.Error()+"; kurulum komutunu kullan")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	slog.Info("audit_action", "action", "update_apply_start", "current", AppVersion)
	st, err := updater.Stage(ctx, updater.Options{
		APIURL:      latestReleaseAPIURL,
		LatestURL:   latestReleasePageURL,
		AssetPrefix: updateAssetPrefix,
		Current:     AppVersion,
		ExePath:     exe,
		PublicKey:   updatePublicKey,
	})
	if err != nil {
		updateApplying.Store(false)
		slog.Warn("update_apply_failed", "error", err.Error())
		fail(http.StatusBadGateway, err.Error())
		return
	}
	slog.Info("audit_action", "action", "update_staged", "version", st.Version, "sha256", st.SHA256)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"version": st.Version,
		"message": "OzeVPN " + st.Version + " doğrulandı ve yerleştirildi; yeni sürüme geçiliyor...",
	})
	if fl, ok := w.(http.Flusher); ok {
		fl.Flush()
	}
	go func() {
		time.Sleep(300 * time.Millisecond)
		s.onUpdateStaged(st)
		updateApplying.Store(false) // only reached when the handoff was abandoned and we kept running
	}()
}
