"""Offline native backup and restore, using real temporary instances."""
import json, pathlib, shutil, sqlite3, subprocess, tempfile
from dev2_api import BIN, PASS, Client, start, stop, ok

def run(*args, success=True):
 p=subprocess.run([str(BIN),*map(str,args)],capture_output=True,timeout=60)
 assert (p.returncode==0)==success,(p.args,p.returncode,p.stdout,p.stderr)
 return p

with tempfile.TemporaryDirectory(prefix='corpodex-native-') as td:
 root=pathlib.Path(td); src=root/'src'; src.mkdir(); backup=root/'backup'; dst=root/'restored'; p=None; q=None
 try:
  p=start(src,18781);c=Client(18781);c.login();co=c.req('companies','POST',{'name':'Sauvegarde native','country':'France'});doc=c.req('docs','POST',{'name':'CV','kind':'CV','company':co['id']});c.req('docs/'+doc['id']+'/file','POST',b'old version',{'X-Filename':'cv.txt','X-Revision':str(doc['rev'])});d=c.req('docs/'+doc['id']);c.req('docs/'+doc['id']+'/file','POST',b'new version',{'X-Filename':'cv.txt','X-Revision':str(d['rev'])});prefs=c.req('preferences');c.req('preferences','PATCH',{'rev':prefs['rev'],'opacity':85});snapshot=c.req('snapshot');prefs=c.req('preferences')
  run('-data',src,'-native-backup',backup,success=False);assert not backup.exists();ok('Sauvegarde technique refusee si service actif')
  stop(p);p=None
  run('-data',src,'-native-backup',backup);run('-verify-native-backup',backup);m=json.loads((backup/'native-manifest.json').read_text());assert len(m['files'])==3 and set(m['files'])=={'corpodex.sqlite',*[f'documents/{x[:2]}/{x}' for x in [__import__('hashlib').sha256(y).hexdigest() for y in [b'old version',b'new version']]]};ok('Snapshot SQLite et deux versions physiques verifies par manifeste')
  run('-data',src,'-native-backup',backup,success=False);run('-data',src,'-native-backup',src/'nested',success=False);ok('Sauvegarde sans ecrasement ni copie dans sa propre source')
  run('-native-restore',backup,'-data',dst);q=start(dst,18782,initialize=False);t=Client(18782);t.login();assert t.req('snapshot')==snapshot and t.req('preferences')==prefs;assert t.req('docs/'+doc['id']+'/file?version=1',raw=True)==b'old version';assert t.req('docs/'+doc['id']+'/file',raw=True)==b'new version';assert len(t.req('sessions'))==1;ok('Restauration technique : proprietaire, documents, donnees, preferences conserves, sessions neuves')
  stop(q);q=None
  run('-native-restore',backup,'-data',dst,success=False);ok('Restauration refusee sur instance existante')
  corrupt=root/'corrupt';shutil.copytree(backup,corrupt);path=next(x for x in (corrupt/'documents').glob('*/*') if x.is_file());path.write_bytes(b'changed');run('-verify-native-backup',corrupt,success=False);run('-native-restore',corrupt,'-data',root/'bad',success=False);assert not (root/'bad').exists();ok('Alteration detectee avant toute restauration')
  extra=root/'extra';shutil.copytree(backup,extra);(extra/'extra.txt').write_text('unexpected');run('-verify-native-backup',extra,success=False);ok('Fichier non declare refuse')
  bad=root/'bad-manifest';shutil.copytree(backup,bad);mp=bad/'native-manifest.json';j=json.loads(mp.read_text());j['files']['../outside']=j['files']['corpodex.sqlite'];mp.write_text(json.dumps(j));run('-verify-native-backup',bad,success=False);ok('Chemin dangereux refuse dans le manifeste')
  link=root/'symlink';shutil.copytree(backup,link);(link/'corpodex.sqlite').unlink();(link/'corpodex.sqlite').symlink_to(backup/'corpodex.sqlite');run('-verify-native-backup',link,success=False);ok('Lien symbolique refuse meme si le contenu cible est identique')
  path=next(x for x in (src/'documents').glob('*/*') if x.is_file());path.unlink();run('-data',src,'-native-backup',root/'broken',success=False);assert not (root/'broken').exists();ok('Source documentaire endommagee : aucune sauvegarde declaree valide')
  result=run('-data',src,'-systemd-socket','-origin','https://corpodex.example.org',success=False); assert b'binaire laboratoire interdit' in result.stderr or b'socket systemd absent ou ambigu' in result.stderr, result.stderr; ok('Transport de production refuse sans binaire cible et socket systemd valide')
 finally:
  if p:stop(p)
  if q:stop(q)
