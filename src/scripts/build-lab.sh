#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# Offline laboratory adapter: not the accepted production architecture.
# Requires Go 1.27.4, gcc, libsqlite3-dev, libargon2.so.1 and TypeScript compiler.
export CGO_ENABLED=1
export CGO_LDFLAGS_ALLOW='-l:libargon2\.so\.1'
tsc --target ES2022 --module none --outFile web/app.js web/app.ts --skipLibCheck --noEmitOnError true
mkdir -p bin
go build -modfile=local.mod -tags localtest -o bin/corpodex-local ./cmd/corpodex
