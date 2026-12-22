# TODO

- Triage the 2 open CodeQL `go/zipslip` alerts in `internal/embedded/verify_zip.go` (the code checks the destination prefix, so likely false positives).
- Android README screenshots are from v6.2; retake them from a phone. `docs/screenshots/demo.gif` and `signal-cockpit-*.png` are no longer used.
- README graphics are 960 px wide, so their text is small on phones; consider narrow variants.
- A browser route pinned to "direct" also beats the default Europe domains and sites added with "Avrupa'ya al"; the UI does not say so.
- Route advice runs only for a service's first launch per connection (`appwatch.Watcher`); an app already open at connect, or reopened after getting stuck, is not checked again.
- The app keeps no log file (GUI build), so a missed tray notice cannot be diagnosed afterwards.
