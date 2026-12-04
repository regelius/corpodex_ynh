#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# Uses target AMD64, not the CGO laboratory executable. Optional three old
# binary paths for true historical migrations. All data created in temp dirs.
export CORPODEX_TEST_BIN="$PWD/bin/corpodex-linux-amd64"
[[ -x "$CORPODEX_TEST_BIN" ]]
bash scripts/test-lab.sh
python3 tests/dev2_api.py
python3 tests/dev2_incidents.py "${1:-}"
python3 tests/dev3_relations.py "${2:-}"
python3 tests/dev4_business.py "${3:-}"
python3 tests/dev4_documents.py
python3 tests/dev5_backup.py
python3 tests/dev5_reports.py
python3 tests/target_transport.py
python3 tests/package_templates.py
python3 tests/target_nginx.py
python3 tests/dev6_search.py
# Separate root-isolated fixture: python3 tests/dev6_package.py
# Separate UI fixture: python3 tests/browser_dev6.py
