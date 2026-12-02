package updater

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// DefaultLatestPageURL is the release page that redirects to the newest tag. Unlike the REST API
// (60 unauthenticated requests per hour per IP, quickly used up on shared Tor/WARP exits), the
// redirect is not rate limited the same way.
const DefaultLatestPageURL = "https://github.com/KeremKalyoncu/ozevpn/releases/latest"

// LatestTagViaRedirect reads the newest release tag from the Location of the releases/latest
// redirect, without following it. Only a vX.Y.Z tag on the same repository is accepted; the
// tag is a hint only, since Stage still requires the signed manifest to name it.
func LatestTagViaRedirect(ctx context.Context, client *http.Client, pageURL, userAgent string) (string, error) {
	if client == nil {
		client = &http.Client{Timeout: 8 * time.Second}
	}
	noFollow := *client
	noFollow.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, pageURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := noFollow.Do(req)
	if err != nil {
		return "", fmt.Errorf("GitHub'a ulaşılamadı: %w", err)
	}
	resp.Body.Close()
	if resp.StatusCode < 300 || resp.StatusCode > 399 {
		return "", fmt.Errorf("GitHub sürüm sayfası HTTP %d", resp.StatusCode)
	}
	loc, err := resp.Location()
	if err != nil {
		return "", errors.New("GitHub sürüm yönlendirmesi okunamadı")
	}
	prefix := strings.TrimSuffix(pageURL, "/latest") + "/tag/"
	tag, ok := strings.CutPrefix(loc.String(), prefix)
	if !ok || !versionRe.MatchString(tag) {
		return "", fmt.Errorf("beklenmeyen sürüm yönlendirmesi %q", loc.String())
	}
	return tag, nil
}

// releaseAssetsFor builds the download URLs of the one-click update assets of tag.
func releaseAssetsFor(prefix, tag string) map[string]string {
	assets := map[string]string{}
	for _, name := range []string{ManifestAsset, SignatureAsset, ExeAsset} {
		assets[name] = prefix + tag + "/" + name
	}
	return assets
}
