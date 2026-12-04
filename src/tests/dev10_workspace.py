"""Atomic imports, profile workspace, format 5 compatibility, no real data."""
import io, json, pathlib, tempfile, zipfile, hashlib, subprocess, sqlite3
from dev2_api import Client,start,stop,ok,restore,changed_zip

def multi(meta,filename,body,extra=False):
 boundary='cdx-dev10-e1c8b0';h=(f'--{boundary}\r\nContent-Disposition: form-data; name="metadata"\r\n\r\n').encode()+json.dumps(meta).encode()+f'\r\n--{boundary}\r\nContent-Disposition: form-data; name="file"; filename="{filename}"\r\nContent-Type: application/octet-stream\r\n\r\n'.encode()+body
 if extra:h+=f'\r\n--{boundary}\r\nContent-Disposition: form-data; name="surprise"\r\n\r\nextra'.encode()
 return h+f'\r\n--{boundary}--\r\n'.encode(),{'Content-Type':'multipart/form-data; boundary='+boundary}

def imp(c,meta,filename,data,status=200,route='documents/import',extra=False):
 b,h=multi(meta,filename,data,extra);return c.req(route,'POST',b,h,status=status)

with tempfile.TemporaryDirectory(prefix='cdx-dev10-') as td:
 root=pathlib.Path(td);src=root/'src';dst=root/'dst';src.mkdir();dst.mkdir();ps=[]
 try:
  p=start(src,18841);ps.append(p);c=Client(18841);c.login();c2=Client(18841);c2.login()
  campaign=c.req('campaigns','POST',{'title':'Campagne Fictive','status':'Active'});company=c.req('companies','POST',{'name':'Société Fictive','country':'France','campaigns':[campaign['id']]});prefs=c.req('preferences');before=c.req('snapshot')
  patch={'activeCampaign':campaign['id'],'dashboard':[{'kind':'recruitment','width':2,'height':1},{'kind':'docs','width':1,'height':2}],'moduleDefaults':{'docs':{'view':'tree','dirSize':'50','dirSort':'recent'}},'themeMode':'auto','density':'compact','accent':'#eebbcc','textScale':105,'weekStart':'0','dateFormat':'iso','defaultCurrency':'USD','documentLimitMiB':1,'opacity':80,'blur':4,'animationMs':400}
  a=c.req('preferences','PATCH',{**prefs,**patch});b=c2.req('preferences');assert all(b[k]==v for k,v in patch.items());assert a['rev']==b['rev'];ok('Workspace: contexte, widgets, apparence, formats et modules dans le profil serveur partagé')
  c2.req('preferences','PATCH',{**prefs,'activeCampaign':''},status=409);assert c.req('preferences')['activeCampaign']==campaign['id'];ok('Conflit de révision entre deux sessions')
  for invalid in [{'documentLimitMiB':33},{'documentLimitMiB':1.5},{'dashboard':[{'kind':'x','width':1,'height':1}]},{'dashboard':[{'kind':'docs','width':1,'height':1}]*2},{'accent':'url(https://example.invalid)'},{'moduleDefaults':{'docs':{'view':'kanban'}}},{'defaultCurrency':'eur'},{'opacity':120},{'activeCampaign':'wrong'}]:
   c.req('preferences','PATCH',{**c.req('preferences'),**invalid},status=400)
  assert all(c.req('preferences')[k]==v for k,v in patch.items());ok('Validation des réglages et refus des valeurs malformées')
  m={'name':'Premier','kind':'CV','companies':[company['id']],'campaigns':[campaign['id']]};doc=imp(c,m,'cv.txt',b'CV de test');assert doc['fileRev']==1 and doc['rev']==1 and doc['size']==10 and doc['companies']==[company['id']];assert c.req('docs/'+doc['id']+'/file',raw=True)==b'CV de test';assert len(c.req('docs/'+doc['id']+'/versions'))==1;ok('Création atomique de la fiche et du fichier avec première version cohérente')
  snap=c.req('snapshot');imp(c,{**m,'name':'Refusé'},'bad.exe',b'MZ',400);imp(c,{**m,'name':''},'absent.txt',b'contenu sans titre',400);imp(c,m,'large.txt',b'a'*((1<<20)+1),400);imp(c,m,'extra.txt',b'texte',400,extra=True);assert c.req('snapshot')==snap;assert len(list((src/'documents').glob('*/*')))==1;ok('Aucun document vide ou blob orphelin après quatre refus')
  stale=imp(c,{'rev':0,'name':'Stale'},'cv2.txt',b'cv v2',409,route='docs/'+doc['id']+'/replace-with-file');assert c.req('docs/'+doc['id'])==doc;ok('Remplacement avec révision périmée refusé sans changement')
  newer=imp(c,{'rev':doc['rev'],'name':'Deuxième'},'cv2.txt',b'cv v2',route='docs/'+doc['id']+'/replace-with-file');assert newer['rev']==2 and newer['fileRev']==2 and newer['name']=='Deuxième';assert c.req('docs/'+doc['id']+'/file?version=1',raw=True)==b'CV de test';assert c.req('docs/'+doc['id']+'/file?version=2',raw=True)==b'cv v2';ok('Remplacement atomique : anciennes versions documentaires inchangées')
  dup=imp(c,{'name':'Duplicata','kind':'CV'},'dup.txt',b'cv v2');assert dup['hash']==newer['hash'];stats=c.req('storage');assert stats['documents']==len(b'CV de test')+len(b'cv v2') and stats['versions']==3 and stats['documentLimitMiB']==1 and stats['logicalDatabaseBytes']>0 and stats['availableBytes']>0;ok('Déduplication physique et métriques de stockage vérifiées')
  c.req('docs/'+doc['id']+'/file','POST',b'x'*((1<<20)+1),{'X-Filename':'cv.txt','X-Revision':str(newer['rev']),'Content-Type':'application/octet-stream'},status=400);assert c.req('docs/'+doc['id'])==newer;ok('La limite configurable protège aussi l’ancienne route de versionnement')
  # Inject a database failure on an isolated fixture, after staging succeeds.
  conn=sqlite3.connect(src/'corpodex.sqlite',timeout=10)
  conn.execute("CREATE TRIGGER test_refuse_version BEFORE INSERT ON file_versions BEGIN SELECT RAISE(ABORT,'test refuse'); END")
  conn.commit();snap=c.req('snapshot');paths=set((src/'documents').glob('*/*'))
  imp(c,{'name':'Echec SQL','kind':'CV'},'sql.txt',b'Unique SQL 1',400)
  c.req('docs/'+doc['id']+'/file','POST',b'Unique SQL 2',{'X-Filename':'sql.txt','X-Revision':str(newer['rev']),'Content-Type':'application/octet-stream'},status=400)
  assert c.req('snapshot')==snap and set((src/'documents').glob('*/*'))==paths
  # Reusing a referenced blob during the same failure must never delete it.
  imp(c,{'name':'Echec SQL bis','kind':'CV'},'sql.txt',b'cv v2',400)
  assert c.req('docs/'+doc['id']+'/file?version=2',raw=True)==b'cv v2'
  conn.execute('DROP TRIGGER test_refuse_version');conn.commit();conn.close();ok('Erreur SQL injectee : nettoyage des nouveaux blobs sur les deux routes, blobs references preserves')
  archive=c.req('export',raw=True);p2=start(dst,18842);ps.append(p2);t=Client(18842);t.login();restore(t,archive);assert t.req('snapshot')==c.req('snapshot');assert all(t.req('preferences')[k]==v for k,v in patch.items());assert t.req('docs/'+doc['id']+'/file?version=1',raw=True)==b'CV de test';ok('Archive portable v6 conserve profils, versions et contenus')
  reset={**c.req('preferences'),'dashboard':[],'moduleDefaults':{},'activeCampaign':'','documentLimitMiB':32,'themeMode':'dark'};snap=c.req('snapshot');c.req('preferences','PATCH',reset);assert c.req('snapshot')==snap and not c.req('preferences')['dashboard'];assert c.req('docs/'+doc['id']+'/file?version=1',raw=True)==b'CV de test';ok('Réinitialisation de présentation : données et fichiers inchangés')
  assert not c.req('integrity')['critical'] and not t.req('integrity')['critical'];ok('Intégrité SQLite et documentaire après les essais')
 finally:
  for p in ps:stop(p)
