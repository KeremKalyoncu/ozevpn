// Command release-sign writes the Ed25519-signed update manifest (OzeVPN-release.txt + .sig)
// that one-click updates verify. CI runs it with the private key in OZEVPN_UPDATE_SIGNING_KEY.
//
//	release-sign -version v6.2.3 -out dist dist/OzeVPN.exe
//	release-sign -genkey <private-key-file>   (prints only the public key)
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"ozevpn/internal/updater"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "release-sign:", err)
		os.Exit(1)
	}
}

func run() error {
	version := flag.String("version", "", "release version (vX.Y.Z)")
	outDir := flag.String("out", ".", "output directory")
	genkey := flag.String("genkey", "", "generate a new key pair: write the private key here and print the public key")
	flag.Parse()

	if *genkey != "" {
		return generate(*genkey)
	}
	if flag.NArg() == 0 {
		return errors.New("no files to list in the manifest")
	}
	priv, err := loadKey(os.Getenv("OZEVPN_UPDATE_SIGNING_KEY"))
	if err != nil {
		return err
	}
	// Refuse to publish a manifest that the shipped binary could not verify.
	pub, err := updater.PublicKey()
	if err != nil {
		return err
	}
	if !pub.Equal(priv.Public()) {
		return errors.New("signing key does not match the public key compiled into internal/updater")
	}

	files := map[string]string{}
	for _, p := range flag.Args() {
		sum, err := fileSHA256(p)
		if err != nil {
			return err
		}
		files[filepath.Base(p)] = sum
	}
	manifest, err := updater.BuildManifest(*version, files)
	if err != nil {
		return err
	}
	sig := updater.SignatureEncode(ed25519.Sign(priv, manifest))
	if _, err := updater.VerifyManifest(manifest, sig, pub); err != nil {
		return fmt.Errorf("self-check failed: %w", err)
	}
	if err := os.WriteFile(filepath.Join(*outDir, updater.ManifestAsset), manifest, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(*outDir, updater.SignatureAsset), sig, 0o644); err != nil {
		return err
	}
	fmt.Printf("UPDATE_MANIFEST_SIGNED %s\n%s", *version, manifest)
	return nil
}

func loadKey(b64 string) (ed25519.PrivateKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil {
		return nil, errors.New("OZEVPN_UPDATE_SIGNING_KEY is not valid base64")
	}
	switch len(raw) {
	case ed25519.SeedSize:
		return ed25519.NewKeyFromSeed(raw), nil
	case ed25519.PrivateKeySize:
		return ed25519.PrivateKey(raw), nil
	case 0:
		return nil, errors.New("OZEVPN_UPDATE_SIGNING_KEY is not set")
	default:
		return nil, errors.New("OZEVPN_UPDATE_SIGNING_KEY has the wrong length")
	}
}

func generate(path string) error {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(base64.StdEncoding.EncodeToString(priv.Seed())); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Println(base64.StdEncoding.EncodeToString(pub))
	return nil
}

func fileSHA256(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
