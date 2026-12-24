# TODO

- Android README screenshots are from v6.2; retake them from a phone.
- Short drops: a network change now restarts sing-box (`routeWatch` in `internal/engine/netsig.go`). Still open: a NAT remap by the router or the provider is invisible to the PC and takes the 15 s WireGuard timer; connections without an IPv4 gateway (some PPP/mobile adapters) are not watched. Not yet tried on a real adapter change or with the Kill Switch on (needs an elevated run).
- `gracefulExit` closes the server first, so the last `disconnect`/`child_exit` events may be missing from the log.
- Tests that call `EmergencyReset`/`Stop` switch off the real Windows proxy setting of the current user; inject it like the kill switch.
- CodeQL `go/zipslip` alerts #8 and #9: judged false positives (embedded archive, `zipTarget` in `internal/embedded/verify_zip.go` plus tests). The next scan on `main` may close them; otherwise the owner dismisses them on GitHub.
- Native window (`internal/panel`): state changes are not announced to screen readers; not tried with Narrator/NVDA, on two monitors with different scaling, or in the elevated process. `panel_windows.go` is over 500 lines; split it when the next screen is added.
