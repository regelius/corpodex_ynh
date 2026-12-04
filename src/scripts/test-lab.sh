#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
T=$(mktemp -d)
P=''
BIN=${CORPODEX_TEST_BIN:-bin/corpodex-local}
cleanup(){ if [[ -n "$P" ]]; then kill "$P" 2>/dev/null || true; wait "$P" 2>/dev/null || true; fi; rm -rf -- "$T"; }
trap cleanup EXIT
printf '%s\n' 'Recette-Test-2026-Only!' | "$BIN" -data "$T" -init-owner recette
"$BIN" -data "$T" > "$T/server.log" 2>&1 & P=$!
sleep 1
kill -0 "$P"
python3 tests/smoke.py
# tests/browser.py is an end-to-end attempt, not qualified in this environment.
# tests/browser_offline.py requires Playwright and /usr/bin/chromium, uses simulated API.
