"""Real HTTP tests in disposable local instances. No external sites contacted."""
import base64, hashlib, hmac, http.cookiejar, io, json, os, pathlib, sqlite3, struct, subprocess, tempfile, time, urllib.error, urllib.request, zipfile
ROOT=pathlib.Path(__file__).resolve().parents[1]
BIN=pathlib.Path(os.environ.get('CORPODEX_TEST_BIN',str(ROOT/'bin/corpodex-local'))).resolve()
PASS='Recette-Test-2026-Only!'; ARCHPASS='Archive-Recette-Only!'; count=0

def ok(label):
 global count
 count+=1; print('OK',label,flush=True)
class Client:
 def __init__(self,port):
  self.base=f'http://127.0.0.1:{port}';self.op=urllib.request.build_opener(urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()));self.csrf=''
 def req(self,route,method='GET',data=None,headers=None,status=200,raw=False):
  h={'Origin':self.base,'X-CSRF-Token':self.csrf,**(headers or {})}
  if isinstance(data,dict):data=json.dumps(data).encode();h['Content-Type']='application/json'
  req=urllib.request.Request(self.base+'/api/v1/'+route,data=data,headers=h,method=method)
  try:
   with self.op.open(req,timeout=30) as r:code=r.status;b=r.read()
  except urllib.error.HTTPError as e:code=e.code;b=e.read()
  assert code==status,(route,code,status,b[:400]);return b if raw else json.loads(b)
 def login(self,name='owner',password=PASS,code=None,status=200):
  d={'username':name,'password':password};
  if code is not None:d['code']=code
  out=self.req('login','POST',d,status=status)
  if status==200:self.csrf=self.req('session')['csrf']
  return out

def start(dir,port,name='owner',initialize=True):
 args=[str(BIN),'-data',str(dir),'-listen',f'127.0.0.1:{port}','-origin',f'http://127.0.0.1:{port}']
 if initialize:subprocess.run(args+['-init-owner',name],input=(PASS+'\n').encode(),check=True,stdout=subprocess.DEVNULL)
 log=open(dir/'test-server.log','ab');p=subprocess.Popen(args,stdout=log,stderr=log);log.close()
 for _ in range(60):
  try:
   urllib.request.urlopen(f'http://127.0.0.1:{port}/',timeout=.5).close();return p
  except Exception:
   if p.poll() is not None:raise RuntimeError((dir/'test-server.log').read_text())
   time.sleep(.1)
 p.terminate();raise RuntimeError('server not ready')

def stop(p):
 if p.poll() is None:p.terminate();p.wait(timeout=10)

def totp(secret,step):
 h=hmac.new(base64.b32decode(secret+'='*((-len(secret))%8)),struct.pack('>Q',step),'sha1').digest();o=h[-1]&15;return str((struct.unpack('>I',h[o:o+4])[0]&0x7fffffff)%1000000).zfill(6)

def multipart(archive,password):
 b='cdx-test-boundary-7f57d2';data=(f'--{b}\r\nContent-Disposition: form-data; name="password"\r\n\r\n{password}\r\n--{b}\r\nContent-Disposition: form-data; name="archive"; filename="portability.cdx"\r\nContent-Type: application/octet-stream\r\n\r\n').encode()+archive+f'\r\n--{b}--\r\n'.encode();return data,{'Content-Type':'multipart/form-data; boundary='+b}

def restore(client,data,password=None,status=200):
 word=client.req('restore/challenge','POST',{})['word'];headers={'X-Confirmation':word}
 if password is not None:data,extra=multipart(data,password);headers.update(extra)
 return client.req('restore','POST',data,headers,status)

def changed_zip(archive,mutator):
 with zipfile.ZipFile(io.BytesIO(archive)) as z:m={n:z.read(n) for n in z.namelist()}
 mutator(m);out=io.BytesIO()
 with zipfile.ZipFile(out,'w',zipfile.ZIP_DEFLATED) as z:
  for n,b in m.items():z.writestr(n,b)
 return out.getvalue()

if __name__ == '__main__':
 with tempfile.TemporaryDirectory(prefix='corpodex-dev2-') as td:
  root=pathlib.Path(td);source=root/'source';target=root/'target';source.mkdir();target.mkdir();ps=[]
  try:
   p=start(source,18765);ps.append(p);c=Client(18765);c.login();c2=Client(18765);c2.login();assert len(c.req('sessions'))==2;ok('Liste des sessions distinctes')
   # The offline reset must not alter an instance while it is running.
   x=subprocess.run([str(BIN),'-data',str(source),'-reset-owner-password'],input=b'Another-Password-123!\n',capture_output=True);assert x.returncode!=0 and b'instance' in x.stderr;ok('Récupération refusée si service actif')
   secret=c.req('security/totp/start','POST',{'password':PASS})['secret'];step=int(time.time())//30
   c.req('security/totp/confirm','POST',{'password':PASS,'code':'bad'},status=403)
   codes=c.req('security/totp/confirm','POST',{'password':PASS,'code':totp(secret,step-1)})['codes'];assert len(codes)==len(set(codes))==10;assert c.req('security')['recoveryRemaining']==10;c2.req('snapshot',status=401);ok('Activation TOTP prouvée, dix codes, révocation des autres sessions')
   c3=Client(18765);assert c3.login(status=401)['totpRequired'];ok('Mot de passe seul refusé après activation')
   now=int(time.time())//30;code=totp(secret,now);c3.login(code=code);c4=Client(18765);c4.login(code=code,status=401);ok('Code TOTP valide puis rejeu refusé')
   c4.login(code=codes[0]);assert c.req('security')['recoveryRemaining']==9;Client(18765).login(code=codes[0],status=401);ok('Code de récupération consommé une seule fois')
   other=[x for x in c.req('sessions') if not x['current']];assert len(other)==2;sid=next(x['id'] for x in other);c.req('sessions/revoke','POST',{'id':sid});assert len(c.req('sessions'))==2;ok('Révocation individuelle')
   c.req('security/totp/disable','POST',{'password':PASS,'code':codes[1]});assert c.req('security')['totp']==False and c.req('security')['recoveryRemaining']==0;assert len(c.req('sessions'))==1;ok('Désactivation TOTP confirmée et révocation')
   for url in ['http://127.0.0.1/','http://[::1]/','http://[::ffff:127.0.0.1]/','http://169.254.169.254/','file:///etc/passwd','https://example.org:8080/']:
    c.req('acquisition','POST',{'url':url},status=400)
   ok('Six destinations/protocoles interdits refusés par API')
   company=c.req('companies','POST',{'name':'Exemple énergie','country':'France'});person=c.req('contacts','POST',{'last':'Contact','companies':[company['id']]});offer=c.req('offers','POST',{'company':company['id'],'title':'Analyste','text':'Annonce complète'});app=c.req('apps','POST',{'company':company['id'],'offer':offer['id'],'title':'Analyste','type':'Réponse à une annonce','status':'Envoyée','date':'2026-12-01'});c.req('events','POST',{'company':company['id'],'contacts':[person['id']],'offer':offer['id'],'app':app['id'],'title':'Entretien','type':'Entretien','date':'2026-12-01'});d=c.req('docs','POST',{'name':'CV','kind':'CV','company':company['id']});payload=b'Original 1';f=c.req('docs/'+d['id']+'/file','POST',payload,{'X-Filename':'cv.txt','X-Revision':str(d['rev'])});d=c.req('docs/'+d['id']);c.req('docs/'+d['id']+'/file','POST',b'Original 2',{'X-Filename':'cv.txt','X-Revision':str(d['rev'])});assert len(c.req('docs/'+d['id']+'/versions'))==3;ok('Historique des révisions documentaires complété')
   c.req('companies/'+company['id']+'/state','PATCH',{'rev':company['rev'],'state':'archived'});assert len(c.req('companies/'+company['id']+'/versions'))==2;ok('Historique de l’archivage conservé')
   prefs=c.req('preferences');c.req('preferences','PATCH',{'rev':prefs['rev'],'dark':False,'opacity':64});before=c.req('snapshot');diag=c.req('integrity');assert diag['checkedBlobs']==2 and not diag['documentIssues'] and not diag['critical'];ok('Intégrité de deux blobs et des références')
   blob=source/'documents'/f['hash'][:2]/f['hash'];blob.write_bytes(b'alteration');diag=c.req('integrity');assert any(x['kind']=='altered_file' for x in diag['documentIssues']) and not diag['critical'];c.req('export',status=409);c.req('docs/'+d['id']+'/file?version=1',status=409);blob.write_bytes(payload);blob.unlink();assert any(x['kind']=='missing_file' for x in c.req('integrity')['documentIssues']);blob.write_bytes(payload);ok('Fichier altéré/manquant détecté ; export altéré refusé')
   orphan=source/'documents'/'orphan';orphan.write_bytes(b'orphan');assert any(x['kind']=='orphan_or_invalid_path' for x in c.req('integrity')['documentIssues']);assert orphan.exists();orphan.unlink();c.req('integrity/rebuild-index','POST',{});assert any(x['id']==company['id'] for x in c.req('search?q=energie'));ok('Orphelin signalé sans suppression et index reconstructible')
   archive=c.req('export',raw=True);encrypted=c.req('export','POST',{'password':ARCHPASS},raw=True);assert encrypted.startswith(b'CDXENC01') and b'Annonce compl' not in encrypted;ok('Export ZIP et enveloppe chiffrée réelle')
   # Offline decryption creates only a new output file.
   (root/'archive.cdx').write_bytes(encrypted);x=subprocess.run([str(BIN),'-decrypt-archive',str(root/'archive.cdx'),'-output',str(root/'archive.zip')],input=(ARCHPASS+'\n').encode(),capture_output=True);assert x.returncode==0;withzip=zipfile.ZipFile(root/'archive.zip');assert json.loads(withzip.read('data.json'))['records']==before;withzip.close();ok('Déchiffrement indépendant en ZIP standard')
   p2=start(target,18766,name='second-owner');ps.append(p2);t=Client(18766);t.login('second-owner');t.req('restore','POST',archive,status=403);ok('Confirmation aléatoire obligatoire')
   restore(t,b'not-a-zip',status=400);assert all(not x for x in t.req('snapshot').values());ok('ZIP invalide refusé sans écritures')
   bad=changed_zip(archive,lambda m:m.update({'../outside.txt':b'bad'}));restore(t,bad,status=400);ok('Traversée de répertoire refusée')
   bad=changed_zip(archive,lambda m:m.update({'data.json':m['data.json']+b' '}));restore(t,bad,status=400);ok('Empreinte de données falsifiée refusée')
   def broken_relation(m):
    d=json.loads(m['data.json']);d['records']['contacts'][0]['companies']=['00000000-0000-4000-8000-000000000000'];m['data.json']=json.dumps(d).encode();man=json.loads(m['manifest.json']);man['data.json']=hashlib.sha256(m['data.json']).hexdigest();m['manifest.json']=json.dumps(man).encode()
   restore(t,changed_zip(archive,broken_relation),status=400);assert all(not x for x in t.req('snapshot').values());ok('Relation falsifiée même avec manifeste recalculé refusée transactionnellement')
   restore(t,encrypted,'Wrong-Archive-Password!',status=400);assert all(not x for x in t.req('snapshot').values());ok('Mot de passe archive erroné refusé')
   bad=bytearray(encrypted);bad[-1]^=1;restore(t,bytes(bad),ARCHPASS,status=400);ok('Archive chiffrée altérée refusée')
   result=restore(t,encrypted,ARCHPASS);assert result['records']==7 and len([e for e in before['events'] if e['type']=='Candidature créée' and e['automatic']=='true'])==1;assert t.req('snapshot')==before and t.req('preferences')['opacity']==64;assert t.req('docs/'+d['id']+'/file?version=1',raw=True)==payload;t.req('restore/challenge','POST',{},status=409);assert t.req('security')['totp']==False;ok('Restauration complète des sept entités (dont création automatique), IDs, relations, versions, fichiers et préférences ; non-écrasement')
   t.req('logout','POST',{});t.login('second-owner');Client(18766).login('owner',status=401);ok('Propriétaire destination conservé, compte source non transféré')
   # Clear sessions by restarting and exercise admin recovery.
   stop(p);x=subprocess.run([str(BIN),'-data',str(source),'-reset-owner-password','-reset-totp'],input=b'New-Owner-Password!\n',capture_output=True);assert x.returncode==0,x.stderr;p=start(source,18765,initialize=False);ps.append(p);c.req('snapshot',status=401);nc=Client(18765);nc.login(password=PASS,status=401);nc.login(password='New-Owner-Password!');assert nc.req('snapshot')==before;ok('Récupération administrateur hors ligne, anciennes sessions et mot de passe invalidés, données préservées')
  finally:
   for p in ps:stop(p)
 print('TOTAL',count,'contrôles dev.2 réels (partiels)')
