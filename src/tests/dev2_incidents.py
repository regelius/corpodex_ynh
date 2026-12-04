"""Disposable integration tests: migration, scheduler, corruption protection, file checks."""
import io,json,sqlite3,subprocess,tempfile,time,zipfile,sys
from pathlib import Path
from dev2_api import BIN,PASS,Client,start,stop,ok,restore

from dev4_compat import migrated

def wait_for(check,seconds=12):
 until=time.monotonic()+seconds
 while time.monotonic()<until:
  value=check()
  if value:return value
  time.sleep(.2)
 raise AssertionError('condition not met')

with tempfile.TemporaryDirectory(prefix='corpodex-incidents-') as td:
 root=Path(td);a=root/'source';b=root/'target';a.mkdir();b.mkdir();ps=[]
 try:
  # The prior binary is read directly from the verified release archive if supplied.
  old=Path(sys.argv[1]) if len(sys.argv)>1 else None
  if old and old.is_file():
   args=[str(old),'-data',str(a),'-listen','127.0.0.1:18767','-origin','http://127.0.0.1:18767'];subprocess.run(args+['-init-owner','owner'],input=(PASS+'\n').encode(),check=True,stdout=subprocess.DEVNULL);p=subprocess.Popen(args,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL);ps.append(p);time.sleep(.6);c=Client(18767);c.login();co=c.req('companies','POST',{'name':'Société dev.1','country':'France'});d=c.req('docs','POST',{'name':'Pièce','kind':'CV','company':co['id']});c.req('docs/'+d['id']+'/file','POST',b'dev1 document',{'X-Filename':'dev1.txt','X-Revision':str(d['rev'])});before=c.req('snapshot');oldarchive=c.req('export',raw=True);stop(p)
   p=start(a,18767,initialize=False);ps.append(p);c=Client(18767);c.login();assert c.req('snapshot')==migrated(before) and c.req('docs/'+d['id']+'/file',raw=True)==b'dev1 document';withdb=sqlite3.connect(a/'corpodex.sqlite');assert withdb.execute("SELECT value FROM meta WHERE key='schema'").fetchone()==('5',);withdb.close();ok('Migration réelle dev.1 vers schéma 5 : données et document inchangés')
   p2=start(b,18768);ps.append(p2);t=Client(18768);t.login();assert restore(t,oldarchive)['records']==2 and t.req('snapshot')==migrated(before);ok('Restauration ZIP format 1 produit par le binaire dev.1')
  else:
   p=start(a,18767);ps.append(p);c=Client(18767);c.login()
  # File checks do not modify the business record on rejection.
  d=c.req('docs','POST',{'name':'Document contrôlé','kind':'CV'});c.req('docs/'+d['id']+'/file','POST',b'not a PDF',{'X-Filename':'forged.pdf','X-Revision':str(d['rev'])},status=400);c.req('docs/'+d['id']+'/file','POST',b'MZ binary',{'X-Filename':'forged.exe','X-Revision':str(d['rev'])},status=400);assert c.req('docs/'+d['id'])['rev']==d['rev'];c.req('docs/'+d['id']+'/file','POST',b'Text document',{'X-Filename':'ok.txt','X-Revision':str(d['rev'])});ok('Type de fichier contrôlé ; faux PDF et exécutable rejetés sans modifier la révision')
  # Create an already due reminder, then restart without a browser login.
  task=c.req('tasks','POST',{'title':'Relance persistante','type':'Relance','status':'À faire','date':'2020-01-01','time':'12:00','reminder':'60'});c.req('logout','POST',{});stop(p);p=start(a,18767,initialize=False);ps.append(p)
  def persisted():
   con=sqlite3.connect(a/'corpodex.sqlite');r=con.execute('SELECT id FROM reminder_notices WHERE task=?',(task['id'],)).fetchall();con.close();return r
  r=wait_for(persisted);assert len(r)==1;ok('Rappel généré sur le serveur sans session navigateur après redémarrage')
  c=Client(18767);c.login();n=next(x for x in c.req('reminders') if x['task']==task['id']);c.req('reminders/action','POST',{'id':n['id'],'action':'read'});assert c.req('tasks/'+task['id'])['status']=='À faire' and next(x for x in c.req('reminders') if x['id']==n['id'])['readAt'];c.req('reminders/action','POST',{'id':n['id'],'action':'snooze','minutes':15});assert next(x for x in c.req('reminders') if x['id']==n['id'])['snoozeUntil'];assert c.req('tasks/'+task['id'])['date']=='2020-01-01';ok('Lecture et report du rappel indépendants du statut et de la date de la tâche')
  archive=c.req('export',raw=True);data=json.loads(zipfile.ZipFile(io.BytesIO(archive)).read('data.json'));assert data['format']==6 and any(x['id']==n['id'] and x['snoozeUntil'] for x in data['reminders']);cdir=root/'third';cdir.mkdir();p3=start(cdir,18769);ps.append(p3);third=Client(18769);third.login();restore(third,archive);assert next(x for x in third.req('reminders') if x['id']==n['id'])['snoozeUntil'];ok('Restauration du rappel et de son report dans le ZIP format 6')
  c.req('tasks/'+task['id'],'PATCH',{'rev':task['rev'],'status':'Terminée'});wait_for(lambda:next(x for x in c.req('reminders') if x['id']==n['id'])['obsolete']);assert len(persisted())==1;ok('Achèvement rend le rappel obsolète, sans duplicata')
  # Corrupt only a disposable copy using an external SQL connection. No real data.
  stop(p);con=sqlite3.connect(a/'corpodex.sqlite');con.execute('PRAGMA foreign_keys=OFF');con.execute('INSERT INTO links VALUES(?,?,?)',(task['id'],'company','00000000-0000-4000-8000-000000000000'));con.commit();con.close();p=start(a,18767,initialize=False);ps.append(p);c=Client(18767);c.login();assert c.req('session')['protected'];diag=c.req('integrity');assert diag['critical'] and diag['foreignKeys']==1;c.req('companies','POST',{'name':'Blocked'},status=503);ok('Référence corrompue détectée au démarrage ; écritures métier refusées')
  stop(p);con=sqlite3.connect(a/'corpodex.sqlite');con.execute('DELETE FROM links WHERE target=?',('00000000-0000-4000-8000-000000000000',));con.commit();con.close();p=start(a,18767,initialize=False);ps.append(p);c=Client(18767);c.login();assert not c.req('session')['protected'];assert c.req('integrity')['sqlite']=='ok';c.req('companies','POST',{'name':'Reprise contrôlée'});ok('Reprise des écritures après correction hors ligne et contrôle au redémarrage')
 finally:
  for p in ps:stop(p)
