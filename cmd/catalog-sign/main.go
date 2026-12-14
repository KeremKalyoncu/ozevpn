// Command catalog-sign makes and signs the remote service catalog (catalog/catalog.json + .sig).
// The private key stays on the maintainer's computer; it never goes into the repository or CI.
//
//	catalog-sign -genkey                      new key pair: private key to -key, public key to internal/catalog/pubkey.txt
//	catalog-sign -export catalog/catalog.json the built-in catalog as a starting point to edit
//	catalog-sign catalog/catalog.json         check the catalog and write catalog/catalog.json.sig
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"ozevpn/internal/catalog"
	"ozevpn/internal/config"
	"ozevpn/internal/secfs"
)

// compiledKey is the key the app will verify with; a test seam.
var compiledKey = catalog.PublicKey

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "catalog-sign:", err)
		os.Exit(1)
	}
}

func defaultKeyPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "catalog-signing.key"
	}
	return filepath.Join(home, ".ozevpn-keys", "catalog-signing.key")
}

func run(args []string) error {
	fs := flag.NewFlagSet("catalog-sign", flag.ContinueOnError)
	keyPath := fs.String("key", defaultKeyPath(), "private key file (outside the repository)")
	genkey := fs.Bool("genkey", false, "create a new key pair")
	pubFile := fs.String("pubkey-file", filepath.Join("internal", "catalog", "pubkey.txt"), "where -genkey writes the public key")
	export := fs.String("export", "", "write the built-in catalog here, with today's version")
	if err := fs.Parse(args); err != nil {
		return err
	}
	switch {
	case *genkey:
		return generate(*keyPath, *pubFile)
	case *export != "":
		return exportBuiltin(*export, time.Now())
	case fs.NArg() == 1:
		return sign(fs.Arg(0), *keyPath)
	default:
		return errors.New("usage: catalog-sign -genkey | -export <file> | <catalog.json>")
	}
}

func generate(keyPath, pubFile string) error {
	if _, err := os.Stat(keyPath); err == nil {
		return fmt.Errorf("%s already exists; a new key would lock out every installed copy", keyPath)
	}
	// Installed copies only trust the key they were built with: replacing it needs a new release.
	if old, err := os.ReadFile(pubFile); err == nil && strings.TrimSpace(string(old)) != "" {
		return fmt.Errorf("%s already holds a public key; empty it first if you really mean to replace it", pubFile)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	if err := secfs.WritePrivateFile(keyPath, []byte(base64.StdEncoding.EncodeToString(priv.Seed())+"\n")); err != nil {
		return err
	}
	if err := os.WriteFile(pubFile, []byte(base64.StdEncoding.EncodeToString(pub)+"\n"), 0o644); err != nil {
		return err
	}
	fmt.Printf("private key: %s (back it up; never commit it)\npublic key:  %s\n", keyPath, pubFile)
	return nil
}

// exportBuiltin writes the built-in catalog as indented JSON with a version for today (yyyymmdd01).
func exportBuiltin(out string, now time.Time) error {
	y, m, d := now.UTC().Date()
	version := int64(y)*1_000_000 + int64(m)*10_000 + int64(d)*100 + 1
	if version <= config.BuiltinCatalogVersion {
		version = config.BuiltinCatalogVersion + 1
	}
	b, err := json.MarshalIndent(config.Catalog{Version: version, Services: config.Services()}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	return os.WriteFile(out, append(b, '\n'), 0o644)
}

func loadKey(path string) (ed25519.PrivateKey, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("private key not readable: %w", err)
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
	if err != nil || len(raw) != ed25519.SeedSize {
		return nil, errors.New("private key file is not a base64 Ed25519 seed")
	}
	return ed25519.NewKeyFromSeed(raw), nil
}

func sign(path, keyPath string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	priv, err := loadKey(keyPath)
	if err != nil {
		return err
	}
	// Refuse to publish what the shipped app could not verify.
	pub, ok, err := compiledKey()
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("internal/catalog/pubkey.txt is empty: run -genkey first")
	}
	if !pub.Equal(priv.Public()) {
		return errors.New("private key does not match internal/catalog/pubkey.txt")
	}
	sig := catalog.Sign(data, priv)
	c, err := catalog.Verify(data, sig, pub)
	if err != nil {
		return err
	}
	if c.Version <= config.BuiltinCatalogVersion {
		return fmt.Errorf("version %d is not above the built-in %d: apps would ignore it", c.Version, config.BuiltinCatalogVersion)
	}
	if err := os.WriteFile(path+catalog.SigSuffix, sig, 0o644); err != nil {
		return err
	}
	fmt.Printf("signed %s: version %d, %d services\n", path, c.Version, len(c.Services))
	return nil
}
