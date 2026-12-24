# TODO

- Android README screenshots are from v6.2; retake them from a phone.
- Tunnel health check (re-select the WARP endpoint when it stops answering): build it only after `tunnel_stall` shows up in a real `ozevpn.log`; the loopback lab test in `tunnel_dead_test.go` is ready to extend.
- `gracefulExit` closes the server first, so the last `disconnect`/`child_exit` events may be missing from the log.
- Tests that call `EmergencyReset`/`Stop` switch off the real Windows proxy setting of the current user; inject it like the kill switch.
- CodeQL `go/zipslip` alerts #8 and #9: judged false positives (embedded archive, `zipTarget` in `internal/embedded/verify_zip.go` plus tests). The next scan on `main` may close them; otherwise the owner dismisses them on GitHub.
