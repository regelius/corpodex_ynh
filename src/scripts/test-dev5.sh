#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
scripts/test-dev4.sh "${1:-}" "${2:-}" "${3:-}"
python3 tests/dev5_backup.py
python3 tests/dev5_reports.py
python3 tests/package_templates.py
if [[ "${CORPODEX_TEST_BROWSER:-0}" == "1" ]]; then
 python3 tests/browser_dev5.py
fi
