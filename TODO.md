# TODO

- Android README screenshots are from v6.2; retake them from a phone.
- Short drops: a network change now restarts sing-box (`routeWatch` in `internal/engine/netsig.go`). Still open: a NAT remap by the router or the provider is invisible to the PC and takes the 15 s WireGuard timer; connections without an IPv4 gateway (some PPP/mobile adapters) are not watched. Not yet tried on a real adapter change or with the Kill Switch on (needs an elevated run).
- `gracefulExit` closes the server first, so the last `disconnect`/`child_exit` events may be missing from the log.
- Tests that call `EmergencyReset`/`Stop` switch off the real Windows proxy setting of the current user; inject it like the kill switch.
- Native window (`internal/panel`): announcements are proven through UI Automation only; not tried with a real Narrator/NVDA, in the elevated process, or under a real Windows contrast theme. `panel_windows.go` is over 750 lines and `canvas_windows.go` over 500; split them when the next screen is added.
- White flashes in the native window: fixed in v6.6.0 and measured on sample data only; the owner's trials ran an older build. Confirm on a real connection with the released build.
- An `OzeVPN.exe` with the same version number as the installed copy starts the installed copy (`launchMarkerPath` in `internal/installer/installer.go`), so a rebuilt exe is silently not the one that runs. Compare the file digest too, or raise the version for trial builds.
- CI does not compile the desktop code for Linux/macOS; `cmd/ozevpn` was broken there unnoticed. Add `GOOS=linux go vet ./cmd/... ./internal/...`.
- `TestStateChangesAreAnnounced` fails with `-count=2`: the `heard` list is not reset between runs.
- Native window: the owner sees a few UI gaps (2026-12-24, not listed yet); collect the list before the next UI change.
- The signed remote catalog is still `2026121502`, older than the built-in `2026122301`, so v6.5.0 does not get the Riot process names. v6.5.0 rejects a catalog with a process name that contains a space; publish only once most users are on v6.6.0.
- Winget submission (microsoft/winget-pkgs#491333) is still open but for v6.1.2; update it to the current release or it will install an old version.
- Interface program (`ui/`): `.github/dependabot.yml` has no `gomod` entry for `/ui`; the GoReleaser slim binary ships without it (falls back to the native window).
- Preset group names and service names from the core config stay Turkish in the English interface.
- Installed-app detection reads the folders of the elevated account; with a different admin account the wizard finds less.
- New window: keyboard-opened dialogs still animate, notification cards have no exit animation, a flipped-up menu grows from the wrong corner.
- e2e check "uygulama yolu yazılır" (tools/webtest/e2e/advanced.mjs) failed once and passed on reruns; watch it.
- `web/index.html` panel and the native window can be removed after one release without fallbacks in the field.
