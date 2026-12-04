#!/bin/bash
# Corpodex YunoHost package shared operations. All paths are scoped to this app.
# The production service runs as the provisioned system user, never root.
cdx_validate_context() {
    [[ "$app" == corpodex ]] || ynh_die 'Unexpected application identity'
    [[ "$domain" =~ ^[A-Za-z0-9][A-Za-z0-9.-]*$ ]] || ynh_die 'Invalid domain'
    [[ "$path" == / || "$path" =~ ^(/[A-Za-z0-9._~-]+)+$ ]] || ynh_die 'Invalid path'
    [[ "$path" != *'/../'* && "$path" != *'/./'* && "$path" != */.. && "$path" != */. ]] || ynh_die 'Invalid path segment'
    for dir in "$install_dir" "$data_dir"; do
        [[ "$dir" =~ ^/[A-Za-z0-9._/-]+$ && "$dir" != / && "$dir" == "$(realpath -m -- "$dir")" && ! -L "$dir" ]] || ynh_die 'Unsafe application directory'
        [[ "$dir" != /etc && "$dir" != /home && "$dir" != /var && "$dir" != /usr && "$dir" != /root ]] || ynh_die 'Unsafe application directory'
    done
    [[ "${install_dir##*/}" == "$app" && "${data_dir##*/}" == "$app" ]] || ynh_die 'Application directories must be app-specific'
    [[ "$install_dir" != "$data_dir" && "$install_dir" != "$data_dir/"* && "$data_dir" != "$install_dir/"* ]] || ynh_die 'Data and code directories must be separate'
    prefix=${path%/}
    instance="$data_dir/instance"
    binary="$install_dir/corpodex"
}
cdx_as_app() { env -u password -u YNH_APP_ARG_PASSWORD -u recovery_password runuser -u "$app" -- "$@"; }
cdx_permissions() {
    # Root-controlled parents stop the service user replacing code or rollback directories.
    [[ -d "$install_dir" && -d "$data_dir" && ! -L "$install_dir" && ! -L "$data_dir" ]] || ynh_die 'Application directories not provisioned'
    chown root:"$app" "$install_dir" "$data_dir"
    chmod 0750 "$install_dir" "$data_dir"
    if [[ -e "$instance" || -L "$instance" ]]; then
        [[ -d "$instance" && ! -L "$instance" ]] || ynh_die 'Unsafe instance directory'
    else
        install -d -o "$app" -g "$app" -m 0700 "$instance"
    fi
    chown "$app:$app" "$instance"; chmod 0700 "$instance"
}
cdx_arch() {
    local a; a=$(dpkg --print-architecture)
    [[ "$a" == amd64 || "$a" == arm64 ]] || ynh_die 'Unsupported architecture'
    printf '%s\n' "$a"
}
cdx_select_binary() (
    set -e -o pipefail
    local assetdir=$1 a stage
    a=$(cdx_arch)
    [[ -d "$assetdir" && ! -L "$assetdir" ]] || ynh_die 'Missing binary assets'
    # SHA list covers both compressed assets. It is generated from verified local builds.
    cdx_verify_assets "$assetdir"
    stage=$(mktemp -d "$install_dir/.deploy.XXXXXX")
    trap 'rm -rf -- "$stage"' EXIT
    # The archive has exactly one regular member, named corpodex. No arbitrary extraction as root.
    python3 - "$assetdir/corpodex-linux-$a.tar.gz" "$stage/corpodex" "$a" <<'PY'
import sys,tarfile,struct,os,shutil
src,dst,arch=sys.argv[1:]
with tarfile.open(src,'r:gz') as t:
    members=t.getmembers()
    if len(members)!=1 or members[0].name!='corpodex' or not members[0].isfile() or not 1<=members[0].size<=100*1024*1024:
        raise SystemExit('Invalid application archive')
    with t.extractfile(members[0]) as inp, open(dst,'xb') as out:
        head=inp.read(64)
        if head[:6]!=b'\x7fELF\x02\x01' or struct.unpack_from('<H',head,18)[0]!={'amd64':62,'arm64':183}[arch]:
            raise SystemExit('Wrong executable architecture')
        out.write(head);shutil.copyfileobj(inp,out)
        out.flush();os.fsync(out.fileno())
    os.chmod(dst,0o750)
PY
    chown root:"$app" "$stage/corpodex"
    # Atomic replacement on the same filesystem; no running old code during upgrade.
    mv -T -- "$stage/corpodex" "$binary"
)
cdx_verify_assets() {
    local src=$1 f
    for f in SHA256SUMS corpodex-linux-amd64.tar.gz corpodex-linux-arm64.tar.gz; do
        [[ -f "$src/$f" && ! -L "$src/$f" ]] || ynh_die 'Unsafe asset file'
    done
    python3 - "$src/SHA256SUMS" <<'PYTHON'
import sys,re,pathlib
lines=pathlib.Path(sys.argv[1]).read_text().splitlines()
if len(lines)!=2 or set(x.split()[-1] for x in lines if re.fullmatch(r'[0-9a-f]{64}  corpodex-linux-(amd64|arm64)\.tar\.gz',x))!={'corpodex-linux-amd64.tar.gz','corpodex-linux-arm64.tar.gz'}:
    raise SystemExit('Invalid asset checksum manifest')
PYTHON
    (cd "$src"; sha256sum --strict -c SHA256SUMS)
}
# 0.2.1 requires freshly built, complete archives. The source checkout alone
# is intentionally not an installable package; never relabel dev.14 fragments.
cdx_require_target_assets() {
    local src=$1
    [[ -d "$src" && ! -L "$src" && -f "$src/VERSION" && ! -L "$src/VERSION" && ! -e "$src/parts" && ! -L "$src/parts" ]] || ynh_die 'Corpodex 0.2.1 binaries not built; source checkout is not installable'
    [[ "$(cat "$src/VERSION")" == '0.2.1' ]] || ynh_die 'Wrong Corpodex asset version'
    cdx_verify_assets "$src"
}
# Git transport may use bounded parts. No version-specific sizes are hardcoded.
# Full tarballs are still accepted for a local autonomous package.
cdx_prepare_target_assets() {
    local src=$1
    cdx_target_assets=$src
    if [[ -e "$src/parts" || -L "$src/parts" ]]; then
        [[ -d "$src" && ! -L "$src" && -d "$src/parts" && ! -L "$src/parts" ]] || ynh_die 'Unsafe asset parts directory'
        [[ ! -e "$src/corpodex-linux-amd64.tar.gz" && ! -L "$src/corpodex-linux-amd64.tar.gz" && ! -e "$src/corpodex-linux-arm64.tar.gz" && ! -L "$src/corpodex-linux-arm64.tar.gz" ]] || ynh_die 'Ambiguous asset format'
        cdx_target_assets=$(mktemp -d "$src/.prepared.XXXXXX")
        if ! python3 - "$src" "$cdx_target_assets" <<'PYTHON'
import os, pathlib, stat, sys, re
src,dest=map(pathlib.Path,sys.argv[1:]);parts=src/'parts';chunk=2400000
names={p.name for p in parts.iterdir()}
if not names or any(not re.fullmatch(r'(amd64|arm64)-[0-9]{2}\.part',n) for n in names):raise SystemExit('Unexpected asset part')
def read_regular(p,maximum,exact=None):
    fd=os.open(p,os.O_RDONLY|os.O_NOFOLLOW|os.O_NONBLOCK)
    with os.fdopen(fd,'rb') as f:
        info=os.fstat(f.fileno())
        if not stat.S_ISREG(info.st_mode) or not 1<=info.st_size<=maximum or exact is not None and info.st_size!=exact:raise SystemExit('Unsafe or incorrectly sized asset part')
        b=f.read(info.st_size+1)
        if len(b)!=info.st_size:raise SystemExit('Asset part changed during read')
        return b
for name,size in [('SHA256SUMS',188),('VERSION',6)]:
    (dest/name).write_bytes(read_regular(src/name,size,size))
for arch in ('amd64','arm64'):
    ns=sorted(n for n in names if n.startswith(arch+'-'))
    if not 1<=len(ns)<=44 or ns!=[f'{arch}-{i:02}.part' for i in range(1,len(ns)+1)]:raise SystemExit('Missing or excessive asset parts')
    total=0
    with (dest/f'corpodex-linux-{arch}.tar.gz').open('xb') as f:
        for i,n in enumerate(ns):
            b=read_regular(parts/n,chunk,chunk if i<len(ns)-1 else None);total+=len(b)
            if total>100*1024*1024:raise SystemExit('Excessive archive size')
            f.write(b)
        f.flush();os.fsync(f.fileno())
PYTHON
        then
            rm -rf -- "$cdx_target_assets"
            ynh_die 'Asset reconstruction failed'
        fi
    fi
    cdx_require_target_assets "$cdx_target_assets"
}
cdx_cleanup_target_assets() {
    local src=$1
    if [[ "$cdx_target_assets" == "$src"/.prepared.* && -d "$cdx_target_assets" && ! -L "$cdx_target_assets" ]]; then rm -rf -- "$cdx_target_assets"; fi
}

cdx_install_assets() (
    set -e -o pipefail
    local src=$1 f
    cdx_require_target_assets "$src"
    install -d -o root -g "$app" -m 0750 "$install_dir/assets"
    for f in VERSION SHA256SUMS corpodex-linux-amd64.tar.gz corpodex-linux-arm64.tar.gz; do
        install -o root -g "$app" -m 0640 "$src/$f" "$install_dir/assets/$f"
    done
    cdx_select_binary "$install_dir/assets"
    [[ "$(cdx_as_app "$binary" -version)" == '0.2.1' ]] || ynh_die 'Executable version mismatch'
)

cdx_stop() {
    # Stop socket and service in a single transaction to prevent socket reactivation.
    systemctl stop "$app.socket" "$app.service"
}
cdx_start() {
    systemctl start "$app.socket" "$app.service"
    local i status
    for i in $(seq 1 40); do
        if systemctl is-active --quiet "$app.service" && [[ -S "/run/$app.sock" ]]; then
            status=$(curl --silent --max-time 2 --unix-socket "/run/$app.sock" --header "Host: $domain" --output /dev/null --write-out '%{http_code}' "http://localhost$prefix/" || true)
            if [[ "$status" == 200 ]]; then return 0; fi
        fi
        sleep 0.25
    done
    ynh_die 'Corpodex service not ready'
}
cdx_configure_units() {
    # The socket helper only supports .service and .mount; use generic template for .socket.
    ynh_config_add --template=systemd.socket --destination="/etc/systemd/system/$app.socket"
    ynh_config_add_systemd
    systemctl daemon-reload
    systemctl enable "$app.socket" --quiet
    yunohost service add "$app" --description="Corpodex professional memory"
}
cdx_snapshot() (
    set -e -o pipefail
    local dest=$1 tmp
    [[ ! -e "$dest" && ! -L "$dest" ]] || ynh_die 'Snapshot destination already exists'
    tmp=$(mktemp -d "$data_dir/.snapshot.XXXXXX")
    trap 'rm -rf -- "$tmp"' EXIT
    chown "$app:$app" "$tmp"; chmod 0700 "$tmp"
    cdx_as_app "$binary" -data "$instance" -native-backup "$tmp/native"
    cdx_as_app "$binary" -verify-native-backup "$tmp/native"
    # Destination is in administrator-controlled backup workdir or rollback slot.
    mv -T -- "$tmp/native" "$dest"
    chown root:root "$dest"; chmod 0700 "$dest"
)
cdx_restore_snapshot() (
    set -e -o pipefail
    local source=$1 stage previous
    [[ -d "$source" && ! -L "$source" ]] || ynh_die 'Snapshot missing'
    # Stage and validate before moving any live data. The parent is root-controlled.
    stage=$(mktemp -d "$data_dir/.restore.XXXXXX")
    previous="$stage/previous"
    trap 'if [[ ! -e "$instance" && -d "$previous" ]]; then mv -T -- "$previous" "$instance"; fi; if [[ -d "$previous" ]]; then chmod 0700 "$stage"; echo "Preserved previous instance: $previous" >&2; else rm -rf -- "$stage"; fi' EXIT
    chmod 0750 "$stage"; chown root:"$app" "$stage"
    install -d -o "$app" -g "$app" -m 0700 "$stage/work"
    # Archive may be a read-only mount. Do not modify it or follow symbolic links.
    cp -a --no-dereference -- "$source" "$stage/work/source"
    chown -hR "$app:$app" "$stage/work/source"
    cdx_as_app "$binary" -verify-native-backup "$stage/work/source"
    cdx_as_app "$binary" -native-restore "$stage/work/source" -data "$stage/work/restored"
    cdx_as_app "$binary" -data "$stage/work/restored" -check-instance
    if [[ -d "$instance" && ! -L "$instance" ]]; then mv -T -- "$instance" "$previous"; elif [[ -e "$instance" || -L "$instance" ]]; then ynh_die 'Unsafe instance'; fi
    mv -T -- "$stage/work/restored" "$instance"
    # Previous instance is intentionally retained until caller confirms successful start.
    if [[ -d "$previous" ]]; then
        if [[ -z "$(ls -A -- "$previous")" ]]; then rmdir "$previous"; else
            chown root:root "$previous"; chmod 0700 "$previous"
            mv -T -- "$previous" "$data_dir/.previous-$(basename "$stage")"
        fi
    fi
)
# Preserve stopped state for ordinary backup/recovery. Caller decides whether to restart.
cdx_was_running() { systemctl is-active --quiet "$app.socket" || systemctl is-active --quiet "$app.service"; }
