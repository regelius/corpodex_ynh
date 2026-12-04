"""Verify exact source archive hashes and unpack fixed module roots into empty dir."""
import hashlib,json,pathlib,re,stat,sys,zipfile
src=pathlib.Path(sys.argv[1]).resolve();dst=pathlib.Path(sys.argv[2]).resolve()
assert dst.is_dir() and not any(dst.iterdir()), 'destination must be empty'
manifest=json.loads((src/'modules.json').read_text());rows=manifest['modules'];assert len(rows)==11
seen=set()
for row in rows:
 folder=row['folder'];archive=row['archive'];assert re.fullmatch(r'[A-Za-z0-9._-]+',folder) and folder not in {'.','..'} and folder not in seen;seen.add(folder)
 assert archive=='archives/'+folder+'.zip'
 p=src/archive;assert p.is_file() and not p.is_symlink() and p.stat().st_size==row['bytes']
 with p.open('rb') as f:assert hashlib.file_digest(f,'sha256').hexdigest()==row['sha256'],f'bad hash: {archive}'
 with zipfile.ZipFile(p) as z:
  paths=set();total=0
  for entry in z.infolist():
   name=entry.filename;path=pathlib.PurePosixPath(name)
   assert not path.is_absolute() and '\\' not in name and '..' not in path.parts and path.parts[0]==folder and not stat.S_ISLNK(entry.external_attr>>16),name
   key=str(path);assert key not in paths,name;paths.add(key);total+=entry.file_size
  assert total<=512*1024*1024,'archive too large'
  assert z.testzip() is None
  z.extractall(dst)
 mod=(dst/folder/'go.mod').read_text();assert re.search(r'^module\s+(\S+)',mod,re.M)[1]==row['module']
 print('OK',row['module'],row['version'])
