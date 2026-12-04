#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
scripts/test-dev2.sh "${1:-}"
python3 tests/dev3_relations.py "${2:-}"
if [[ "${CORPODEX_TEST_BROWSER:-0}" == "1" ]]; then
 python3 tests/browser_dev3.py
fi
