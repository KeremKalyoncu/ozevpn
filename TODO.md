# TODO

- Triage the 2 open CodeQL `go/zipslip` alerts in `internal/embedded/verify_zip.go` (the code checks the destination prefix, so likely false positives).
- On the next release, check that both `*.intoto.jsonl` assets were uploaded (added to `release.yml`, not run yet).
- Android README screenshots are from v6.2; retake them from a phone. `docs/screenshots/demo.gif` and `signal-cockpit-*.png` are no longer used.
- README graphics are 960 px wide, so their text is small on phones; consider narrow variants.
- `PROGRESS.md` roadmap row 3c still says the catalog key is not generated; it is.
- A browser route pinned to "direct" also beats the default Europe domains and sites added with "Avrupa'ya al"; the UI does not say so.
- Site Kurtarici: when the tunnel or Tor itself is down, its path reads "blocked (DPI)"; probe a control host per path to tell the two apart.
