#!/usr/bin/env bash
set -euo pipefail
# Build both targets in a new private work directory. No network or sudo.
ROOT=$(cd "$(dirname "$0")/..";pwd)
OUT=$(realpath -m -- "${1:-$ROOT/build-offline-output}")
GO_BIN=${GO_BIN:-go}
GO_BIN=$(command -v "$GO_BIN")
[[ -x "$GO_BIN" ]] || { echo 'Go executable missing' >&2; exit 2; }
export GOTOOLCHAIN=local GOWORK=off GOENV=off GOFLAGS='' GOPROXY=off GOSUMDB=off GOPRIVATE='' GONOPROXY='' GONOSUMDB='' GOINSECURE='' CGO_ENABLED=0
[[ $("$GO_BIN" version) == 'go version go1.27.4 '* ]] || { echo 'Go 1.27.4 required' >&2; exit 2; }
WORK=$(mktemp -d); trap 'rm -rf -- "$WORK"' EXIT
export GOMODCACHE="$WORK/modcache" GOPATH="$WORK/gopath"
mkdir -p "$WORK/src/corpodex" "$WORK/deps"
python3 "$ROOT/scripts/unpack-offline.py" "$ROOT/../dependencies" "$WORK/deps"
cp -a "$ROOT/cmd" "$ROOT/internal" "$ROOT/web" "$ROOT/offline.mod" "$ROOT/go.mod" "$WORK/src/corpodex/"
cd "$WORK/src/corpodex"
# JavaScript is embedded from the exact distributed source. If the matching TS
# compiler is available, check that rebuilding it produces identical bytes.
if command -v tsc >/dev/null && [[ $(tsc --version) == 'Version 5.8.3' ]]; then
 tsc --target ES2022 --module none --outFile "$WORK/app.js" web/app.ts --skipLibCheck --noEmitOnError true
 cmp web/app.js "$WORK/app.js"
else
 echo 'TS compiler 5.8.3 not present; using embedded distributed JavaScript' >&2
fi
"$GO_BIN" test -modfile=offline.mod -mod=readonly -count=1 ./...
"$GO_BIN" vet -modfile=offline.mod -mod=readonly ./...
mkdir -p "$WORK/out"
for arch in amd64 arm64; do
 GOOS=linux GOARCH="$arch" "$GO_BIN" build -modfile=offline.mod -mod=readonly -trimpath -buildvcs=false -o "$WORK/out/corpodex-linux-$arch" ./cmd/corpodex
 "$GO_BIN" version -m "$WORK/out/corpodex-linux-$arch" > "$WORK/out/corpodex-linux-$arch.modules.txt"
 grep -q 'CGO_ENABLED=0' "$WORK/out/corpodex-linux-$arch.modules.txt"
done
# Never overwrite any existing delivery; default output is new, not bin/.
mkdir -m 700 -- "$OUT"
cp -a "$WORK/out/." "$OUT/"
(cd "$OUT"; sha256sum corpodex-linux-* > SHA256SUMS)
echo "Offline build successful: $OUT"
