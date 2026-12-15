# TODO

- Triage the 2 open CodeQL `go/zipslip` alerts in `internal/embedded/verify_zip.go` (the code checks the destination prefix, so likely false positives).
- On the next release, check that both `*.intoto.jsonl` assets were uploaded (added to `release.yml`, not run yet).
- Android README screenshots are from v6.2; retake them from a phone. `docs/screenshots/demo.gif` and `signal-cockpit-*.png` are no longer used.
- README graphics are 960 px wide, so their text is small on phones; consider narrow variants.
