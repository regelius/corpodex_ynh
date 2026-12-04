#!/usr/bin/env bash
set -euo pipefail
# Build-host helper: no sudo, no Corpodex/YunoHost data and no installation.
# Usage: scripts/prepare-dependencies.sh /absolute/path/to/go /absolute/path/to/output.tar.gz
if [[ $# != 2 || "$1" != /* || "$2" != /* || -e "$2" ]]; then
  echo 'Usage: prepare-dependencies.sh /absolute/path/to/go /absolute/path/to/new-output.tar.gz' >&2; exit 2
fi
GO_BIN="$1"; OUTPUT="$2"; ROOT=$(cd "$(dirname "$0")/.."; pwd)
[[ -x "$GO_BIN" ]] || { echo 'Go executable missing' >&2; exit 2; }
export GOTOOLCHAIN=local GOWORK=off GOENV=off GOFLAGS='' GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org GOPRIVATE='' GONOPROXY='' GONOSUMDB='' GOINSECURE=''
[[ $("$GO_BIN" version) == 'go version go1.27.4 '* ]] || { echo 'Go 1.27.4 required' >&2; exit 2; }
WORK=$(mktemp -d); trap 'rm -rf -- "$WORK"' EXIT
export GOMODCACHE="$WORK/modcache" GOCACHE="$WORK/buildcache" GOPATH="$WORK/gopath"
mkdir -p "$WORK/src" "$WORK/result"
cp -a "$ROOT/go.mod" "$ROOT/cmd" "$ROOT/internal" "$ROOT/web" "$WORK/src/"
[[ ! -f "$ROOT/go.sum" ]] || cp "$ROOT/go.sum" "$WORK/src/"
cd "$WORK/src"
"$GO_BIN" mod tidy
"$GO_BIN" mod download all
"$GO_BIN" mod verify
[[ $("$GO_BIN" list -m -f '{{.Version}}' modernc.org/sqlite) == v1.63.0 ]]
[[ $("$GO_BIN" list -m -f '{{.Version}}' golang.org/x/crypto) == v0.59.0 ]]
cp go.mod go.sum "$WORK/result/"
mkdir "$WORK/result/proxy"
cp -a "$GOMODCACHE/cache/download/." "$WORK/result/proxy/"
# Do not collect lock files, temporary files, credentials, or build caches.
find "$WORK/result/proxy" -type f \( -name '*.lock' -o -name '*.tmp' -o -name '*.partial' \) -delete
"$GO_BIN" list -m -json all > "$WORK/result/modules.json"
(cd "$WORK/result"; find . -type f -print0 | sort -z | xargs -0 sha256sum > "$WORK/SHA256SUMS")
cp "$WORK/SHA256SUMS" "$WORK/result/"
tar -C "$WORK/result" -czf "$WORK/dependencies.tar.gz" .
# Refuse overwrites, even if the destination appeared while downloading.
(set -o noclobber; cat "$WORK/dependencies.tar.gz" > "$OUTPUT")
sha256sum "$OUTPUT"
