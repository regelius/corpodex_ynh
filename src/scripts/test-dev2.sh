#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# Lab only. Use free ports 8765 and 18765-18769. Optional argument: verified dev.1 binary.
export CGO_ENABLED=1
export CGO_LDFLAGS_ALLOW='-l:libargon2\.so\.1'
go test -modfile=local.mod -tags localtest -count=1 -v ./...
go vet -modfile=local.mod -tags localtest ./...
scripts/test-lab.sh
python3 tests/dev2_api.py
python3 tests/dev2_incidents.py "$@"
# Separate, simulated UI-only tests. Requires Python Playwright and /usr/bin/chromium.
if [[ "${CORPODEX_TEST_BROWSER:-0}" == "1" ]]; then
 python3 tests/browser_offline.py
 python3 tests/browser_dev2.py
fi
