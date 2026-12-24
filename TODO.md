# TODO

- Android README screenshots are from v6.2; retake them from a phone.
- Short drops: WARP ignores the running WireGuard session after the source port changes (NAT remap, new network) until the 15 s timer forces a new handshake. Measured 4 of 4 times, 15.3-15.6 s, over the real WARP (`TestLiveTunnelSurvivesNetworkChanges`); restarting sing-box at once took 0.8 s. The tunnel never stayed dead, so re-selecting the endpoint is not needed. Proposal waiting for approval: restart sing-box when `net_change` fires or voice stalls, without leaking while the TUN adapter is gone.
- `gracefulExit` closes the server first, so the last `disconnect`/`child_exit` events may be missing from the log.
- Tests that call `EmergencyReset`/`Stop` switch off the real Windows proxy setting of the current user; inject it like the kill switch.
- CodeQL `go/zipslip` alerts #8 and #9: judged false positives (embedded archive, `zipTarget` in `internal/embedded/verify_zip.go` plus tests). The next scan on `main` may close them; otherwise the owner dismisses them on GitHub.
