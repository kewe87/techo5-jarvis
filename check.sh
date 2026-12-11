#!/usr/bin/env bash
# Builds the add-on and runs it against the fake daemon, which checks the skin as a device would and
# draws previews. Run it in WSL or on Linux: ./check.sh [path to a techo5 checkout, default ../techo5]
set -euo pipefail
export PATH="$HOME/go-sdk/bin:$PATH"
here=$(cd "$(dirname "$0")" && pwd)
t5=${1:-$here/../techo5}
cd "$here"
go mod tidy
go vet ./...
go test ./...
mkdir -p "$here/out"
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o "$here/out/techo5-jarvis" .
cd "$t5/echod"
(sleep 20) | timeout 60 go run ./cmd/techo5-addon-fake -manifest "$here/addon.json" -size show8 \
	-png "$here/out/preview.png" -- "$here/out/techo5-jarvis" 2>&1 | tail -20 || true
ls -l "$here/out"
