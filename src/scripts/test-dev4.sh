#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
scripts/test-dev3.sh "${1:-}" "${2:-}"
python3 tests/dev4_business.py "${3:-}"
python3 tests/dev4_documents.py
if [[ "${CORPODEX_TEST_BROWSER:-0}" == "1" ]]; then
 python3 tests/browser_dev4.py
fi
