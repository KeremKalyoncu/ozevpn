<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/readme/hero-en-dark.svg">
  <img alt="OzeVPN: free, open-source VPN for blocked services" src="assets/readme/hero-en-light.svg" width="100%">
</picture>

[Türkçe](README.md) · **English**

<p>
  <a href="https://github.com/KeremKalyoncu/ozevpn/releases/latest"><img src="https://img.shields.io/github/v/release/KeremKalyoncu/ozevpn?color=0EA5E9" alt="Latest release"></a>
  <a href="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/ci.yml"><img src="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/android.yml"><img src="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/android.yml/badge.svg" alt="Android CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-GPL--3.0-22C55E" alt="License: GPL-3.0"></a>
</p>

[Features](#what-it-does) · [Install](#install) · [Routes](#routes) · [Trust](#trust-and-verification) · [Docs](#documentation) · [ozevpn.tech](https://ozevpn.tech/)

</div>

OzeVPN is a VPN client for people whose connection blocks or throttles everyday services such as chat, games and social media. It runs on your device and connects through Cloudflare WARP (WireGuard), Tor or your own server. The name joins the Turkish **"Öz"** (pure, unadorned) and **Oze** (a natural pass); the mascot is the Anatolian lynx.

## What it does

<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="assets/readme/features-narrow-en-dark.svg">
  <source media="(max-width: 600px)" srcset="assets/readme/features-narrow-en-light.svg">
  <source media="(prefers-color-scheme: dark)" srcset="assets/readme/features-en-dark.svg">
  <img alt="Features: UDP for games and voice, DPI bypass, a route per service, direct banking, kill switch, home sharing" src="assets/readme/features-en-light.svg" width="100%">
</picture>

<details>
<summary><b>All features by platform</b></summary>

<br>

| Feature | Windows | Android |
| :--- | :---: | :---: |
| Cloudflare WARP (WireGuard, TCP+UDP) | Yes | Yes |
| Banking and e-government stay direct | Yes (in every mode) | Yes (Hybrid TR mode) |
| European exit over Tor (web only) | Yes (with Snowflake bridge) | Yes (pick a country) |
| Ad and tracker blocking (DNS) | Yes | Yes |
| DPI bypass (local IP, full speed) | Yes | No |
| Route per service (Discord, Roblox, YouTube, Wattpad…) | Yes | No |
| Kill switch (WFP) | Yes | No |
| Home network sharing (off by default) | Yes | No |
| Your own server (VLESS, WireGuard) | Yes | No |
| Live speed readout | Yes | Yes |
| Quick Settings tile | No | Yes |

</details>

## Screenshots

<div align="center">
  <img src="docs/screenshots/app-en.png" alt="OzeVPN main window on Windows: connection status and the route of each app" width="88%">
  <br><br>
  <img src="docs/screenshots/android-en-simple.png" alt="OzeVPN on Android, simple view: connected" width="270">
  <img src="docs/screenshots/android-en-advanced.png" alt="OzeVPN on Android, advanced view" width="270">
</div>

## Routes

<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="assets/readme/routes-narrow-en-dark.svg">
  <source media="(max-width: 600px)" srcset="assets/readme/routes-narrow-en-light.svg">
  <source media="(prefers-color-scheme: dark)" srcset="assets/readme/routes-en-dark.svg">
  <img alt="Routes: direct, DPI bypass, fast tunnel, Europe over Tor, your own server" src="assets/readme/routes-en-light.svg" width="100%">
</picture>

In DPI-bypass mode (confusing the packet inspection used for blocking), a site group that still fails to open moves to the WARP tunnel automatically. Details: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Install

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/readme/steps-en-dark.svg">
  <img alt="Three steps: download, allow, connect" src="assets/readme/steps-en-light.svg" width="100%">
</picture>

**Windows:** download `OzeVPN-Setup.exe` from the [latest release](https://github.com/KeremKalyoncu/ozevpn/releases/latest) and run it. `OzeVPN.exe` is the single-file option. You can also install with PowerShell (it checks the SHA-256 itself):

```powershell
irm https://raw.githubusercontent.com/KeremKalyoncu/ozevpn/main/scripts/install.ps1 | iex
```

OzeVPN runs only with administrator rights and does not start without them. To remove it use *Settings → Apps → OzeVPN* or `.\OzeVPN.exe -uninstall`.

In the window that opens you connect and drag apps to pick their routes. Mode, DNS, Kill Switch and everything else are in the **Advanced** view of the same window. It is drawn with Microsoft Edge WebView2 (preinstalled on Windows 11); without it the older small window opens.

**Android 10+ (no root):** download `OzeVPN-Android-arm64.apk` from the same page (`OzeVPN-Android-universal.apk` if unsure). On the first install the phone asks to allow apps from this source.

**Updating:** install the new version over the old one; your settings stay and there is no need to uninstall. On Windows the update card in the app does the same.

**Winget:** the submission is [in review](https://github.com/microsoft/winget-pkgs/pull/491333) and not published yet.

<details>
<summary><b>Build from source, router and VPS</b></summary>

<br>

```powershell
# Requirements: Go 1.26.11+ (Windows amd64; Go fetches the 1.27.5 toolchain itself) and bin/ binaries matching BINARY_CHECKSUMS.txt
go run ./cmd/ozevpn

# Format, static analysis, race detector and all tests
gofmt -l .
go vet ./...
go test -race -cover ./...

# Official sing-box + Tor archives, SHA-256 pinned
.\scripts\fetch-runtime.ps1
# Single-file EXE with checksum verification and CycloneDX SBOM
.\scripts\build-single-exe.ps1
```

- **Whole home (OpenWrt router):** export `sing-box-openwrt.json` from *Advanced → Engine and router*, then follow [router/README.md](router/README.md).
- **Your own VPS (WireGuard):** run [vps/setup-vps.sh](vps/setup-vps.sh) on Ubuntu or Debian.

`cmd/ozevpn/rsrc_windows_amd64.syso` is generated from `assets/ozevpn.rc` with `windres`; regenerate both when you bump the version (`cmd/ozevpn/versionres_test.go` checks this).

</details>

## Trust and verification

<picture>
  <source media="(max-width: 600px) and (prefers-color-scheme: dark)" srcset="assets/readme/trust-narrow-en-dark.svg">
  <source media="(max-width: 600px)" srcset="assets/readme/trust-narrow-en-light.svg">
  <source media="(prefers-color-scheme: dark)" srcset="assets/readme/trust-en-dark.svg">
  <img alt="Audit board: OpenSSF Best Practices, Scorecard, SonarCloud, REUSE, SLSA, CodeQL" src="assets/readme/trust-en-light.svg" width="100%">
</picture>

<div align="center">

<p>
  <a href="https://www.bestpractices.dev/projects/17200"><img src="https://www.bestpractices.dev/projects/17200/badge" alt="OpenSSF Best Practices"></a>
  <a href="https://www.bestpractices.dev/projects/17200/baseline-1"><img src="https://www.bestpractices.dev/projects/17200/baseline" alt="OpenSSF Baseline"></a>
  <a href="https://scorecard.dev/viewer/?uri=github.com/KeremKalyoncu/ozevpn"><img src="https://api.scorecard.dev/projects/github.com/KeremKalyoncu/ozevpn/badge" alt="OpenSSF Scorecard"></a>
  <a href="https://sonarcloud.io/summary/new_code?id=KeremKalyoncu_ozevpn"><img src="https://sonarcloud.io/api/project_badges/measure?project=KeremKalyoncu_ozevpn&metric=alert_status" alt="SonarCloud Quality Gate"></a>
  <a href="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/codeql.yml"><img src="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/codeql.yml/badge.svg" alt="CodeQL"></a>
  <a href="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/release.yml"><img src="https://github.com/KeremKalyoncu/ozevpn/actions/workflows/release.yml/badge.svg" alt="Release provenance"></a>
  <a href="https://api.reuse.software/info/github.com/KeremKalyoncu/ozevpn"><img src="https://api.reuse.software/badge/github.com/KeremKalyoncu/ozevpn" alt="FSFE REUSE"></a>
</p>

</div>

> [!NOTE]
> The board shows the values on the measurement date; click a badge for the current result. Best Practices and Baseline are self-assessments and the others are automated tools. **There has been no independent penetration test**; applications were sent to OTF Security Lab and OSTIF. Windows files are not Authenticode-signed, so SmartScreen may warn you ([code signing policy](CODE_SIGNING_POLICY.md)).

Verify what you downloaded:

```powershell
# SHA-256: the hash must match OzeVPN.exe.sha256 from the release
(Get-FileHash .\OzeVPN.exe -Algorithm SHA256).Hash

# Build provenance (GitHub CLI): shows the file was built from this repository
gh attestation verify OzeVPN.exe -R KeremKalyoncu/ozevpn
gh attestation verify OzeVPN-Android-arm64.apk -R KeremKalyoncu/ozevpn
```

Android signing certificate (SHA-256): `05:F7:B3:D9:28:4F:B0:2B:7D:FD:E8:4A:34:5B:78:46:67:5E:93:81:6E:DD:0C:3B:17:98:44:B1:90:D7:4C:45`

Every release ships a software bill of materials (`sbom.cdx.json`).

<details>
<summary><b>Security controls in detail</b></summary>

<br>

- **Local IPC Hardening:** Per-session 256-bit `crypto/rand` token (`/auth?t=...` → `HttpOnly; SameSite=Strict` cookie + required `X-OzeVPN-Token` header with `subtle.ConstantTimeCompare`), loopback-only `Host` check, `Origin`/`Sec-Fetch-Site` CSRF guard, rate & concurrency limiting.
- **Secret Isolation:** Custom server credentials and native WARP WireGuard private keys are encrypted via Windows **DPAPI** (`CryptProtectData`) and restricted with owner-only **NTFS DACL**. Active `sing-box-active.json` is deleted on disconnect.
- **Protocol Hardening:** Rejects plaintext `vless://`, remote plaintext `socks5://`, `allowInsecure=1`, and `tls.insecure: true`; supports WireGuard Post-Quantum `PresharedKey`; masks secrets in error logs (`RedactSecrets`).
- **Leak Protection & Kill Switch:** Dual-stack `IPv4 + IPv6` TUN (`fdfe:dcba:9876::1/126`), tunnel-detoured DoH DNS (`1.1.1.1`), `ipconfig /flushdns` on state transitions, WebRTC non-proxied UDP restriction, and a fail-closed native **WFP** (Windows Filtering Platform) sublayer Kill Switch (dynamic session: Windows removes the filters if the process dies; Windows Firewall `OzeVPN-KS-*` fallback), leak behavior verified by an elevated e2e test ([VERIFICATION.md](docs/VERIFICATION.md)).
- **Anti-SSRF & Strict CSP:** Blocks RFC1918/loopback/link-local/`.local`/`.internal` on `/api/rescue`; strict `default-src 'self'` CSP with zero unsafe inline DOM sinks.

See [SECURITY.md](SECURITY.md), [PRIVACY.md](PRIVACY.md), [docs/THREAT-MODEL.md](docs/THREAT-MODEL.md), and the live Windows field report in [docs/VERIFICATION.md](docs/VERIFICATION.md) for full details.

</details>

## Documentation

| Document | Contents |
| :--- | :--- |
| [CHANGELOG.md](CHANGELOG.md) | Release history |
| [CONTRIBUTING.md](CONTRIBUTING.md) | How to contribute |
| [SECURITY.md](SECURITY.md) | Vulnerability reporting and emergency recovery |
| [PRIVACY.md](PRIVACY.md) | Data flows and anonymity limits |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | Architecture decisions |
| [docs/THREAT-MODEL.md](docs/THREAT-MODEL.md) | Threat model |
| [docs/VERIFICATION.md](docs/VERIFICATION.md) | Windows field verification report |
| [docs/OPERATIONS.md](docs/OPERATIONS.md) | Operations and key rotation |
| [docs/INTERFACES.md](docs/INTERFACES.md) | Local API, command line and other external interfaces |
| [docs/DEPENDENCIES.md](docs/DEPENDENCIES.md) | How dependencies are chosen and tracked |
| [docs/DESIGN.md](docs/DESIGN.md) | Interface design system |
| [docs/ROADMAP.md](docs/ROADMAP.md) | Roadmap |
| [GOVERNANCE.md](GOVERNANCE.md) | Roles, decisions and access |
| [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) | Community rules |
| [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md) | Third-party licenses |

<details>
<summary><b>Updating the README graphics</b></summary>

<br>

The graphics are generated by [tools/readmeart](tools/readmeart), not drawn by hand. Text lives in `text.go`, drawing in `art.go`. Windows screenshots use example data: `TestLook` in `internal/panel` opens the main window, `go run ./tools/screenshots` serves the other settings (`http://127.0.0.1:7788/`).

```powershell
# redraw after changing text or layout
go run ./tools/readmeart

# refresh the audit board with live results
go run ./tools/readmeart -refresh
```

</details>

Bugs and requests go to [GitHub Issues](https://github.com/KeremKalyoncu/ozevpn/issues/new/choose). License: [GPL-3.0-or-later](LICENSE).
