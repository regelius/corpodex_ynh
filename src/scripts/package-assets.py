#!/usr/bin/env python3
"""Generate immutable, complete binary assets for the monorepo package.
Do not confuse the historical migration fixture with a new release build.
"""
import argparse, gzip, hashlib, io, pathlib, os, struct, subprocess, tarfile, tempfile, tomllib
p=argparse.ArgumentParser();p.add_argument('--bin-dir',type=pathlib.Path);args=p.parse_args()
source=pathlib.Path(__file__).resolve().parents[1];root=source.parent;bindir=(args.bin_dir or source/'bin').resolve();assets=root/'assets'
version=tomllib.loads((root/'manifest.toml').read_text())['version'].split('~ynh')[0]
assert version=='0.2.1'
assert subprocess.check_output([str(bindir/'corpodex-linux-amd64'),'-version'],text=True).strip()==version
assert not (assets/'parts').exists()
with tempfile.TemporaryDirectory(prefix='.build-assets-',dir=assets) as work:
 stage=pathlib.Path(work);rows=[]
 for arch,machine in [('amd64',62),('arm64',183)]:
  binary=bindir/('corpodex-linux-'+arch);b=binary.read_bytes()
  assert b[:6]==b'\x7fELF\x02\x01' and struct.unpack_from('<H',b,18)[0]==machine and 0<len(b)<=100*1024*1024
  name='corpodex-linux-'+arch+'.tar.gz';dst=stage/name
  with dst.open('wb') as f:
   with gzip.GzipFile(filename='',fileobj=f,mode='wb',mtime=0,compresslevel=9) as g,tarfile.open(fileobj=g,mode='w',format=tarfile.USTAR_FORMAT) as t:
    x=tarfile.TarInfo('corpodex');x.size=len(b);x.mode=0o755;x.mtime=0;t.addfile(x,io.BytesIO(b))
   f.flush();os.fsync(f.fileno())
  rows.append(f'{hashlib.sha256(dst.read_bytes()).hexdigest()}  {name}\n')
 (stage/'SHA256SUMS').write_text(''.join(rows));(stage/'VERSION').write_text(version+'\n')
 # Mark assets ready only after both archives and their manifest are in place.
 (assets/'VERSION').unlink(missing_ok=True)
 for n in ('corpodex-linux-amd64.tar.gz','corpodex-linux-arm64.tar.gz','SHA256SUMS','VERSION'):
  os.replace(stage/n,assets/n)
 print(''.join(rows),end='')
