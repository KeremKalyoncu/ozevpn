// Package updater downloads, verifies and swaps in a new OzeVPN.exe.
//
// Trust model: every release publishes OzeVPN-release.txt (a small text manifest naming the version
// and the SHA-256 of OzeVPN.exe) plus OzeVPN-release.txt.sig, an Ed25519 signature over the exact
// manifest bytes. The public key is compiled into the binary, so a tampered asset, a swapped hash
// file or an older (downgrade) manifest is rejected even though everything comes from the same
// GitHub release. Only the standard library is used.
package updater

import (
	"bufio"
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

const (
	ManifestAsset  = "OzeVPN-release.txt"
	SignatureAsset = "OzeVPN-release.txt.sig"
	ExeAsset       = "OzeVPN.exe"

	manifestHeader = "ozevpn-release-manifest v1"
)

// releasePublicKeyB64 is the Ed25519 public key whose private half lives only in the
// OZEVPN_UPDATE_SIGNING_KEY GitHub Actions secret. Replace together with that secret.
var releasePublicKeyB64 = "cYu3wrsJdQ5n9TfWkyVw4SKMFx9S39sXzBWfVjyfzZo="

var (
	versionRe = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)
	hexRe     = regexp.MustCompile(`^[0-9a-f]{64}$`)
	nameRe    = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
)

// Manifest is the verified content of OzeVPN-release.txt.
type Manifest struct {
	Version string
	SHA256  map[string]string // asset name -> lowercase hex digest
}

// PublicKey returns the compiled-in release verification key.
func PublicKey() (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(releasePublicKeyB64)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, errors.New("güncelleme doğrulama anahtarı bu derlemede yok")
	}
	return ed25519.PublicKey(raw), nil
}

// BuildManifest renders the canonical manifest text that CI signs.
func BuildManifest(version string, files map[string]string) ([]byte, error) {
	if !versionRe.MatchString(version) {
		return nil, fmt.Errorf("geçersiz sürüm %q", version)
	}
	var b bytes.Buffer
	b.WriteString(manifestHeader + "\n")
	fmt.Fprintf(&b, "version %s\n", version)
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		d := strings.ToLower(files[n])
		if !nameRe.MatchString(n) || !hexRe.MatchString(d) {
			return nil, fmt.Errorf("geçersiz manifest girdisi %q", n)
		}
		fmt.Fprintf(&b, "sha256 %s %s\n", d, n)
	}
	return b.Bytes(), nil
}

// SignatureEncode renders a signature as one line of standard base64 (the .sig asset format).
func SignatureEncode(sig []byte) []byte {
	return []byte(base64.StdEncoding.EncodeToString(sig) + "\n")
}

// VerifyManifest checks the Ed25519 signature over the exact manifest bytes and parses it strictly.
func VerifyManifest(manifest, sigFile []byte, pub ed25519.PublicKey) (Manifest, error) {
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sigFile)))
	if err != nil || len(sig) != ed25519.SignatureSize {
		return Manifest{}, errors.New("imza dosyası bozuk")
	}
	if len(pub) != ed25519.PublicKeySize || !ed25519.Verify(pub, manifest, sig) {
		return Manifest{}, errors.New("sürüm imzası doğrulanamadı (dosya değiştirilmiş olabilir)")
	}
	return parseManifest(manifest)
}

func parseManifest(data []byte) (Manifest, error) {
	m := Manifest{SHA256: map[string]string{}}
	sc := bufio.NewScanner(bytes.NewReader(data))
	line := 0
	for sc.Scan() {
		t := sc.Text()
		line++
		switch {
		case line == 1:
			if t != manifestHeader {
				return Manifest{}, errors.New("bilinmeyen manifest biçimi")
			}
		case strings.HasPrefix(t, "version "):
			if m.Version != "" {
				return Manifest{}, errors.New("manifestte birden fazla sürüm")
			}
			m.Version = strings.TrimPrefix(t, "version ")
			if !versionRe.MatchString(m.Version) {
				return Manifest{}, errors.New("manifest sürümü geçersiz")
			}
		case strings.HasPrefix(t, "sha256 "):
			f := strings.Fields(t)
			if len(f) != 3 || !hexRe.MatchString(f[1]) || !nameRe.MatchString(f[2]) {
				return Manifest{}, fmt.Errorf("manifest satırı %d geçersiz", line)
			}
			if _, dup := m.SHA256[f[2]]; dup {
				return Manifest{}, fmt.Errorf("manifestte yinelenen dosya %q", f[2])
			}
			m.SHA256[f[2]] = f[1]
		default:
			return Manifest{}, fmt.Errorf("manifest satırı %d tanınmıyor", line)
		}
	}
	if err := sc.Err(); err != nil {
		return Manifest{}, err
	}
	if m.Version == "" || m.SHA256[ExeAsset] == "" {
		return Manifest{}, errors.New("manifest eksik (sürüm veya OzeVPN.exe özeti yok)")
	}
	return m, nil
}
