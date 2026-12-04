#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# Developer-only tests on isolated temporary data. Optional old binaries are
# required to reproduce the respective historical migrations.
export CORPODEX_TEST_BIN="$PWD/bin/corpodex-linux-amd64"
bash scripts/test-target.sh "${1:-}" "${2:-}" "${3:-}"
python3 tests/dev7_completion.py
python3 tests/dev8_security.py
python3 tests/dev8_pdf.py
python3 tests/dev9_completion.py "${4:-}"
python3 tests/dev10_workspace.py
python3 tests/dev10_validation.py
if [[ -n "${5:-}" ]]; then python3 tests/dev10_migration.py "$5" 0.1.0-dev.12; fi
python3 tests/pdf_visual.py
python3 tests/dev11_language.py
if [[ -n "${6:-}" ]]; then python3 tests/dev11_migration.py "$6" 0.1.0-dev.12; fi
if [[ -n "${7:-}" ]]; then python3 tests/dev12_migration.py "$7"; fi
python3 tests/dev12_integrity.py
# Run packaging and browser fixtures separately in suitable isolated developer environments:
# python3 tests/dev6_package.py
# python3 tests/browser_dev10.py
# python3 tests/browser_dev11.py
# python3 tests/browser_dev12.py
