#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
DATA="${CORPODEX_LAB_DATA:-$PWD/lab-data}"
BIN="$PWD/bin/corpodex-local"
if [[ ! -x "$BIN" ]]; then echo 'Compiler le binaire de laboratoire avec scripts/build-lab.sh.'; exit 1; fi
mkdir -p -m 700 "$DATA"
if [[ ! -f "$DATA/corpodex.sqlite" ]]; then
  read -r -p 'Identifiant propriétaire : ' owner
  read -r -s -p 'Mot de passe (12 octets minimum) : ' password; echo
  printf '%s\n' "$password" | "$BIN" -data "$DATA" -init-owner "$owner"
  unset password
fi
exec "$BIN" -data "$DATA" -listen 127.0.0.1:8765 -origin http://127.0.0.1:8765
