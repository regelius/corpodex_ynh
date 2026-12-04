#!/usr/bin/env bash
set -euo pipefail
ROOT=$(cd "$(dirname "$0")/../..";pwd)
cd "$ROOT"
# No package if the actual new build was not produced. No deployment here.
[[ -f assets/VERSION && $(cat assets/VERSION) == '0.1.1' ]]
[[ -x src/bin/corpodex-linux-amd64 && $(src/bin/corpodex-linux-amd64 -version) == '0.1.1' ]]
(cd assets; sha256sum --strict -c SHA256SUMS)
mkdir -p dist
work=$(mktemp -d);trap 'rm -rf -- "$work"' EXIT
# Include the YunoHost hooks, matching binaries and corresponding source.
# Optional offline inputs are kept in the source package; never installed by hooks.
mkdir "$work/corpodex_ynh"
for n in LICENSE README.md PACKAGE_SNAPSHOT.md manifest.toml config_panel.toml tests.toml scripts conf doc docs assets .github .gitignore; do cp -a "$n" "$work/corpodex_ynh/"; done
mkdir "$work/corpodex_ynh/src"
for n in cmd internal web scripts tests docs fixtures README.md go.mod go.sum offline.mod local.mod LICENSE; do cp -a "src/$n" "$work/corpodex_ynh/src/"; done
for n in dependencies toolchain; do
 if [[ -d "$n" ]]; then
  (cd "$n"; sha256sum --strict -c SHA256SUMS)
  cp -a "$n" "$work/corpodex_ynh/"
 fi
done
# Preserve reproducible dependency inputs but no caches or user data.
(cd "$work/corpodex_ynh"; find . -type f ! -path '*/__pycache__/*' -print0 | sort -z | xargs -0 sha256sum > "$work/SHA256SUMS.release"; mv "$work/SHA256SUMS.release" SHA256SUMS.release)
name=Corpodex_v0.1.1~ynh1.tar.gz
tar --exclude='*/__pycache__' --sort=name --mtime='UTC 1970-01-01' --owner=0 --group=0 -C "$work" -czf "dist/$name" corpodex_ynh
(cd dist; sha256sum "$name" > "$name.sha256")
