#!/bin/sh
# Rejects a commit message that names an OzeVPN version. Version numbers belong in tags, releases
# and CHANGELOG.md. Install once per clone: cp scripts/commit-msg.sh .git/hooks/commit-msg
# Write a dependency version without "v" (Go 1.27.5, Wails 3.2.0).
bad=$(sed '/^# -* >8 -*/,$d' "$1" | grep -vE '^(#|Merge )' |
  grep -iE '(^|[^[:alnum:]])v[0-9]+\.[0-9]+|(sürüm|surum|version|release)[^0-9]{0,12}[0-9]+\.[0-9]+')
[ -z "$bad" ] && exit 0
echo "ENGELLENDI: commit mesajında sürüm numarası var:" >&2
printf '%s\n' "$bad" | sed 's/^/  /' >&2
echo "Numarayı çıkar; sürüm yalnız etikette, GitHub Releases'ta ve CHANGELOG.md'de yazar." >&2
exit 1
