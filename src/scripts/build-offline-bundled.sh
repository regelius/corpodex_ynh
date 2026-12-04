#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/..";pwd)
[[ $(uname -s) == Linux && $(uname -m) == x86_64 ]] || { echo 'Bundled compiler is Linux AMD64 only; use build-offline.sh with Go 1.27.4 on other hosts.' >&2;exit 2; }
TOOL=$(mktemp -d);trap 'rm -rf -- "$TOOL"' EXIT
(cd "$ROOT/../toolchain";sha256sum -c SHA256SUMS)
tar -C "$TOOL" -xzf "$ROOT/../toolchain/go1.27.4.linux-amd64.tar.gz"
GO_BIN="$TOOL/go/bin/go" bash "$ROOT/scripts/build-offline.sh" "${1:-$ROOT/build-offline-output}"
