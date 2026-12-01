#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
CACHE="$ROOT/.core-cache"
LIBS_DIR="$ROOT/app/libs"
JNI_ARM64="$ROOT/app/src/main/jniLibs/arm64-v8a"
JNI_X64="$ROOT/app/src/main/jniLibs/x86_64"
TOR_ASSETS="$ROOT/app/src/main/assets/tor"
TOR_VER="16.0.3"
TOR_BASE="https://archive.torproject.org/tor-package-archive/torbrowser/$TOR_VER"

mkdir -p "$CACHE" "$LIBS_DIR" "$JNI_ARM64" "$JNI_X64" "$TOR_ASSETS"

declare -A URLS=(
  ["hev-socks5-tunnel.aar"]="https://github.com/heiher/hev-socks5-tunnel/releases/download/2.20.0/hev-socks5-tunnel.aar"
  ["sing-box-1.14.6-android-arm64.tar.gz"]="https://github.com/SagerNet/sing-box/releases/download/v1.14.6/sing-box-1.14.6-android-arm64.tar.gz"
  ["sing-box-1.14.6-android-amd64.tar.gz"]="https://github.com/SagerNet/sing-box/releases/download/v1.14.6/sing-box-1.14.6-android-amd64.tar.gz"
  # Official Tor Project expert bundles (signed by the Tor Browser key EF6E286DDA85EA2A4BA7DE684E2C6E8793298290).
  ["tor-expert-bundle-android-aarch64-$TOR_VER.tar.gz"]="$TOR_BASE/tor-expert-bundle-android-aarch64-$TOR_VER.tar.gz"
  ["tor-expert-bundle-android-x86_64-$TOR_VER.tar.gz"]="$TOR_BASE/tor-expert-bundle-android-x86_64-$TOR_VER.tar.gz"
)

for name in "${!URLS[@]}"; do
  dst="$CACHE/$name"
  if [[ ! -f "$dst" ]]; then
    echo "Downloading $name..."
    curl -fsSL -o "$dst" "${URLS[$name]}"
  fi
  expected="$(awk -v f="$name" '$2 == f { print toupper($1) }' "$ROOT/ANDROID_CHECKSUMS.txt")"
  actual="$(sha256sum "$dst" | awk '{ print toupper($1) }')"
  if [[ -z "$expected" || "$actual" != "$expected" ]]; then
    rm -f "$dst"
    echo "SHA256 mismatch for $name: expected=$expected actual=$actual" >&2
    exit 1
  fi
  echo "SHA256_OK: $name"
done

cp -f "$CACHE/hev-socks5-tunnel.aar" "$LIBS_DIR/hev-socks5-tunnel.aar"

EXTRACT="$CACHE/extract"
rm -rf "$EXTRACT"
mkdir -p "$EXTRACT/arm64" "$EXTRACT/amd64"
tar -xzf "$CACHE/sing-box-1.14.6-android-arm64.tar.gz" -C "$EXTRACT/arm64"
tar -xzf "$CACHE/sing-box-1.14.6-android-amd64.tar.gz" -C "$EXTRACT/amd64"

cp -f "$(find "$EXTRACT/arm64" -name sing-box -type f | head -n1)" "$JNI_ARM64/libsingbox.so"
cp -f "$(find "$EXTRACT/amd64" -name sing-box -type f | head -n1)" "$JNI_X64/libsingbox.so"
chmod 755 "$JNI_ARM64/libsingbox.so" "$JNI_X64/libsingbox.so"

# Tor: tor/libTor.so is a PIE executable (run like libsingbox.so); data/geoip lets ExitNodes {cc} resolve.
mkdir -p "$EXTRACT/tor-arm64" "$EXTRACT/tor-x64"
tar -xzf "$CACHE/tor-expert-bundle-android-aarch64-$TOR_VER.tar.gz" -C "$EXTRACT/tor-arm64" tor/libTor.so data/geoip
tar -xzf "$CACHE/tor-expert-bundle-android-x86_64-$TOR_VER.tar.gz" -C "$EXTRACT/tor-x64" tor/libTor.so
cp -f "$EXTRACT/tor-arm64/tor/libTor.so" "$JNI_ARM64/libtor.so"
cp -f "$EXTRACT/tor-x64/tor/libTor.so" "$JNI_X64/libtor.so"
chmod 755 "$JNI_ARM64/libtor.so" "$JNI_X64/libtor.so"
cp -f "$EXTRACT/tor-arm64/data/geoip" "$TOR_ASSETS/geoip"
rm -rf "$EXTRACT"
echo "ANDROID_CORES_READY"
