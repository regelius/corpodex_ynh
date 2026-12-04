#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# Build prerequisites only: outputs remain local-only, not production qualified.
# For offline use, import go.mod/go.sum from a verified prepare-dependencies
# bundle and set GOPROXY=file:///absolute/path/to/proxy, GOSUMDB=off only after
# verifying the sumdb-checked archive and its hashes on the build host.
export GOTOOLCHAIN=local GOWORK=off
[[ $(go version) == 'go version go1.27.4 '* ]]
[[ -s go.sum ]] || { echo 'Missing verified go.sum: use prepare-dependencies.sh on a connected build host.' >&2; exit 2; }
tmp=$(mktemp -d);trap 'rm -rf -- "$tmp"' EXIT
tsc --target ES2022 --module none --outFile "$tmp/app.js" web/app.ts --skipLibCheck --noEmitOnError true
cmp web/app.js "$tmp/app.js"
go mod download all
go mod verify
CGO_ENABLED=0 go test -mod=readonly ./...
CGO_ENABLED=0 go vet -mod=readonly ./...
mkdir -p bin
for arch in amd64 arm64; do
  GOOS=linux GOARCH="$arch" CGO_ENABLED=0 go build -mod=readonly -trimpath -buildvcs=false -o "bin/corpodex-linux-$arch" ./cmd/corpodex
  go version -m "bin/corpodex-linux-$arch" > "bin/corpodex-linux-$arch.modules.txt"
done
