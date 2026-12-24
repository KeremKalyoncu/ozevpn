# Live Windows Field Verification Report

This document records repeatable, real-world Windows host verification results for **OzeVPN** (distinct from CI unit tests and static analysis badges). All public IP addresses and hardware identifiers are redacted.

## How to Reproduce Locally

While OzeVPN is running and connected, run the read-only verification harness from the repository root:

```powershell
.\tools\verify-live.ps1
```

The script makes **zero** system mutations and automatically redacts public IPv4/IPv6 addresses.

## Kill Switch Leak Test (Opt-in, Host-Mutating)

`internal/killswitch/killswitch_e2e_windows_test.go` simulates a dropped tunnel (Kill Switch engaged, no `ozevpn0` adapter) and asserts that a non-allowlisted process cannot leak direct IPv4/IPv6 TCP or plain UDP DNS, while loopback and an allowlisted program (`System32\curl.exe`) still work; it then verifies full recovery with no orphaned rules. It is excluded from normal `go test ./...` runs by the `integration` build tag and the `OZEVPN_E2E` gate.

Run only on a test machine, from an **elevated** PowerShell (internet is blocked machine-wide for ~10–20 s):

```powershell
$env:OZEVPN_E2E = "1"; go test -count=1 -tags integration -run TestE2E -v ./internal/killswitch/
```

The test only exercises the native WFP backend, whose dynamic session Windows removes automatically if the test process dies; if only the `netsh` fallback is available it disables it and skips. If connectivity is ever stuck, follow the recovery runbook in [SECURITY.md](../SECURITY.md).

**Latest run (`2026-12-01`, Windows 11 `amd64`, elevated, `wfp-native`):** `5 / 5` subtests passed — `loopback_allowed`, `ipv4_tcp_blocked`, `plain_dns_blocked`, `ipv6_blocked` (native IPv6 present), `allowlisted_program_passes`; host fully restored afterwards. This run was the first to exercise the native WFP path end-to-end and uncovered the WFP constant/layout bug fixed in the same change (see CHANGELOG).

## Latest Live Windows Run (`2026-11-28`, Windows 11 `amd64`, administrator TUN mode)

| Check | Status | Verified Evidence (Redacted) |
| :--- | :---: | :--- |
| **Control-Plane `/api/healthz` + Strict Headers** | **PASS** | `HTTP 200` · `X-Frame-Options: DENY` · `CSP: default-src 'self'` |
| **Fail-Closed Auth (`GET /api/config`)** | **PASS** | `HTTP 401` without `X-OzeVPN-Token` / session cookie |
| **PAC Endpoint (`/proxy.pac`)** | **PASS** | `HTTP 200` · valid `FindProxyForURL` JS payload |
| **Dual-Stack TUN Adapter (`ozevpn0`)** | **PASS** | `Interface=ozevpn0` · `IPv4=True` (`172.19.0.1/30`) · `IPv6=True` (`fdfe:dcba:9876::1/126`) |
| **Encrypted WARP WireGuard Tunnel Trace** | **PASS** | `https://1.1.1.1/cdn-cgi/trace` · `warp=on` · `colo=AMS` · `avgRTT=131ms` (`n=3`) |
| **Runtime Process Integrity** | **PASS** | `OzeVPN.exe` + `sing-box.exe` live > 3 hours uninterrupted (`0` watchdog crashes) |
| **WFP Firewall Residue Inspection** | **PASS** | Clean rule state (`0` orphaned `OzeVPN-KS-*` rules when Kill Switch disabled) |

**Result:** `7 / 7` checks passed.

## v6.6.0 checks (`2026-12-24`)

| Check | Result |
| :--- | :--- |
| Recovery after a network change (real WARP, change simulated, no TUN adapter) | back in 3.7-6.3 s, 3 of 3 tries; 15.3-15.6 s before the fix |
| Release files | SHA-256, GitHub attestations, both `*.intoto.jsonl` bundles and the signed update manifest verified after download |
| Elevated run by the maintainer | connected through WARP in 2.3-3.0 s, 3 of 3; made with a build two small fixes older than the release |

Not tried in this version: a real Wi-Fi or cable change, sleep and wake, the Kill Switch while the tunnel restarts, a real screen reader, a Windows contrast theme, and the Android package on a phone (its code did not change). The harness table above was not repeated for v6.6.0.

## Scope & Limitations

- This verification confirms real-world behavior on a Windows 11 `amd64` residential connection; it is **not** a third-party penetration test.
- Since v6.3 the Windows app runs only elevated, so it always uses full-system IPv4+IPv6+UDP TUN tunneling with the WFP Kill Switch (results above for the former non-admin proxy mode apply to v6.2.x only).
- External exit networks (Cloudflare WARP / Tor) are third-party infrastructures; users requiring full end-to-end exit ownership can import their own WireGuard (with Post-Quantum `PresharedKey`) or `VLESS+TLS/Reality` VPS via the `custom` profile (see [`vps/setup-vps.sh`](../vps/setup-vps.sh)).

## Live WARP test (no administrator rights)

`internal/engine/live_test.go` connects to the real Cloudflare WARP without the TUN adapter. It checks which exit banks, Discord, Wattpad and other sites use, how fast traffic returns after sing-box ends, what a cut line or a new source port does to the tunnel, and how fast the watchdog restores it after a (simulated) network change. It uses a copy of the saved WARP identity and sets the Windows proxy while it runs; disconnect OzeVPN first. It takes about seven minutes.

```powershell
$env:OZEVPN_LIVE = "1"; go test -count=1 -tags integration -run TestLive -v ./internal/engine/
```
