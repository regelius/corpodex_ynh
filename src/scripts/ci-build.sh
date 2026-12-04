#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
# Connected build worker, never the YunoHost production machine.
export GOTOOLCHAIN=local GOWORK=off GOENV=off GOFLAGS='' GOPROXY=https://proxy.golang.org GOSUMDB=sum.golang.org GOPRIVATE='' GONOPROXY='' GONOSUMDB='' GOINSECURE=''
[[ $(go version) == 'go version go1.27.4 '* ]]
[[ $(tsc --version) == 'Version 5.8.3' ]]
mkdir -p build-info
# Never let tidy silently replace the established direct or transitive sources.
go mod tidy
go mod download -json all > build-info/downloaded-modules.json
go mod verify
python3 - <<'PY'
import json,pathlib
s=pathlib.Path('build-info/downloaded-modules.json').read_text();decoder=json.JSONDecoder();modules={}
while s.strip():
 s=s.lstrip();v,n=decoder.raw_decode(s);s=s[n:];modules[v['Path']]=v
for m in json.loads(pathlib.Path('docs/SOURCE_MODULES.json').read_text())['modules']:
 x=modules.get(m['module'],{});assert not x.get('Error') and x.get('Version')==m['version'] and x.get('Sum')==m['go_module_hash'] and x.get('GoModSum')==m['go_mod_hash'],(m['module'],x)
print('All 11 pinned module versions and canonical sums match')
PY
go list -m -json all > build-info/modules.json
cp go.mod go.sum build-info/
node --check web/repertoire.js
bash scripts/build-target.sh
[[ $(bin/corpodex-linux-amd64 -version) == 0.2.1 ]]
for arch in amd64 arm64; do
 file "bin/corpodex-linux-$arch"
 if readelf -l "bin/corpodex-linux-$arch" | grep 'INTERP' > /dev/null; then exit 1; fi
 grep -q 'CGO_ENABLED=0' "bin/corpodex-linux-$arch.modules.txt"
 grep -q 'modernc.org/sqlite' "bin/corpodex-linux-$arch.modules.txt"
done
export CORPODEX_TEST_BIN="$PWD/bin/corpodex-linux-amd64"
# Real HTTP, proxy, storage and security regression, followed by new UI suite.
bash scripts/test-target.sh
for test in dev7_completion dev8_security dev10_workspace dev10_validation dev11_language dev12_integrity dev13_office dev13_statistics dev14_completion; do
 python3 "tests/$test.py"
done
mkdir -p docs/evidence/dev14 docs/evidence/v011
python3 tests/browser_v011.py
python3 tests/browser_dev14_workspace.py
# Exact prior binary only as historical fixture, never as the new release.
if [[ ! -f fixtures/dev14/corpodex-linux-amd64.tar.gz ]]; then
 python3 - <<'PYFIXTURE'
import pathlib,urllib.request
p=pathlib.Path('fixtures/dev14/corpodex-linux-amd64.tar.gz')
root='https://raw.githubusercontent.com/regelius/corpodex_ynh/fa154a3097592fd2b255ec652556e23fa7ea9a35/assets/parts/'
with p.open('xb') as out:
 for i in range(1,16):
  with urllib.request.urlopen(root+f'amd64-{i:02}.part',timeout=60) as f: b=f.read(786433)
  assert len(b)==min(786432,11648604-(i-1)*786432)
  out.write(b)
PYFIXTURE
fi
(cd fixtures/dev14; sha256sum --strict -c SHA256SUMS)
old=$(mktemp -d);trap 'rm -rf -- "$old"' EXIT
tar -xzf fixtures/dev14/corpodex-linux-amd64.tar.gz -C "$old"
[[ $("$old/corpodex" -version) == '0.1.0-dev.14' ]]
python3 tests/v011_migration.py "$old/corpodex" 0.2.1
# Exact 0.1.1 release, retained as migration fixture only.
old011="$old/v011"
mkdir -p "$old011"
python3 - "$old011" <<'PYOLD'
import pathlib,urllib.request,hashlib,sys
p=pathlib.Path(sys.argv[1])/'old.tar.gz'
root='https://raw.githubusercontent.com/regelius/corpodex_ynh/8b7c567adc7a30a2a69b44eda25ee6e4ecc96315/assets/parts/'
with p.open('xb') as out:
 for i in range(1,6):
  with urllib.request.urlopen(root+f'amd64-{i:02}.part',timeout=60) as f: b=f.read(2400001)
  assert len(b)==min(2400000,11650192-(i-1)*2400000)
  out.write(b)
assert hashlib.sha256(p.read_bytes()).hexdigest()=='5990e3b395fe253a1aedc39d787299cea5373958eeec410823bf8b27d14851ea'
PYOLD
tar -xzf "$old011/old.tar.gz" -C "$old011"
[[ $("$old011/corpodex" -version) == 0.1.1 ]]
CORPODEX_OLD_BIN="$old011/corpodex" python3 tests/repertoire_api.py
# Exact 0.2.0 release fixture, rebuilt from the prior immutable package commit.
old020="$old/v020"
mkdir -p "$old020"
python3 - "$old020" <<'PY020'
import pathlib,urllib.request,hashlib,sys
p=pathlib.Path(sys.argv[1])/'old.tar.gz'
root='https://raw.githubusercontent.com/regelius/corpodex_ynh/8d699ae4b80185db5a81ae4bba430afb4f983aa6/assets/parts/'
with p.open('xb') as out:
 for i in range(1,6):
  with urllib.request.urlopen(root+f'amd64-{i:02}.part',timeout=60) as f: b=f.read(2400001)
  assert len(b)==min(2400000,11705965-(i-1)*2400000)
  out.write(b)
assert hashlib.sha256(p.read_bytes()).hexdigest()=='7ca8ac38fc00d1dfb2b27e4ff006034d2cfa00d3ee096e22ed013ac5aed17056'
PY020
tar -xzf "$old020/old.tar.gz" -C "$old020"
[[ $("$old020/corpodex" -version) == 0.2.0 ]]
CORPODEX_OLD_020_BIN="$old020/corpodex" python3 tests/recruiters_api.py
python3 tests/repertoire_browser.py
if [[ -d ../assets/parts ]]; then
 [[ "${GITHUB_ACTIONS:-}" == true ]] || { echo 'Disposable CI checkout required' >&2; exit 2; }
 rm -rf -- ../assets/parts
fi
python3 scripts/package-assets.py
