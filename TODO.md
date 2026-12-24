# TODO

- Triage the 2 open CodeQL `go/zipslip` alerts in `internal/embedded/verify_zip.go` (the code checks the destination prefix, so likely false positives).
- Android README screenshots are from v6.2; retake them from a phone. `docs/screenshots/demo.gif` and `signal-cockpit-*.png` are no longer used.
- README graphics are 960 px wide, so their text is small on phones; consider narrow variants.
- A browser route pinned to "direct" also beats the default Europe domains and sites added with "Avrupa'ya al"; the UI does not say so.
- Route advice runs only for a service's first launch per connection (`appwatch.Watcher`); an app already open at connect, or reopened after getting stuck, is not checked again.
- Tunnel health check (re-select the WARP endpoint when it stops answering): build it only after `tunnel_stall` shows up in a real `ozevpn.log`; the loopback lab test in `tunnel_dead_test.go` is ready to extend.
- `gracefulExit` closes the server first, so the last `disconnect`/`child_exit` events may be missing from the log.
- Tests that call `EmergencyReset`/`Stop` switch off the real Windows proxy setting of the current user; inject it like the kill switch.
