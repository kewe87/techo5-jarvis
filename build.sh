#!/bin/bash
# build.sh: the release's binaries into bin/.
set -euo pipefail
cd "$(dirname "$0")"
mkdir -p bin
for arch in arm arm64; do
	CGO_ENABLED=0 GOOS=linux GOARCH=$arch GOARM=7 go build -trimpath -ldflags "-s -w" -o "bin/techo5-jarvis-$arch" .
done
cp addon.json bin/addon.json
(cd bin && sha256sum techo5-jarvis-arm techo5-jarvis-arm64 addon.json > SHA256SUMS && cat SHA256SUMS)
