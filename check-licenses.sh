#!/bin/bash
# check-licenses.sh: every Go module the add-on is built with is in LICENSES-THIRD-PARTY.txt, in the version used.
set -euo pipefail
cd "$(dirname "$0")"
mods=$(for arch in arm arm64; do
	CGO_ENABLED=0 GOOS=linux GOARCH=$arch GOARM=7 go list -deps -f '{{with .Module}}{{if not .Main}}{{with .Replace}}{{.Path}} {{.Version}}{{else}}{{.Path}} {{.Version}}{{end}}{{end}}{{end}}' .
done | sort -u)
[ -n "$mods" ]
missing=0
while read -r mod; do
	[ -z "$mod" ] || grep -qxF "$mod" LICENSES-THIRD-PARTY.txt || { echo "not in LICENSES-THIRD-PARTY.txt: $mod" >&2; missing=1; }
done <<< "$mods"
exit $missing
