"""Local indexing, preview and mail opt-in, no external communications."""
from pathlib import Path
import io,time,tempfile,zipfile,urllib.parse,sqlite3
from dev2_api import Client,start,stop,ok,restore

def wait_preview(c,d,rev):
 for _ in range(50):
  p=c.req(f'docs/{d}/preview?version={rev}')
  if p['state']!='pending':return p
  time.sleep(.5)
 raise AssertionError('document index timeout')
def upload(c,d,name,b):
 d=c.req('docs/'+d['id']);r=c.req('docs/'+d['id']+'/file','POST',b,{'X-Filename':urllib.parse.quote(name),'X-Revision':str(d['rev'])});return r['fileRev']
def check():
 with tempfile.TemporaryDirectory(prefix='corpodex-dev4-doc-') as td:
  root=Path(td);a=root/'a';b=root/'b';a.mkdir();b.mkdir();ps=[]
  try:
   p=start(a,18779);ps.append(p);c=Client(18779);c.login();d=c.req('docs','POST',{'name':'Fiche documentaire','kind':'CV'});r=upload(c,d,'version1.txt','Ancienne compétence en photogrammétrie.'.encode());assert r==1;r=upload(c,d,'version2.txt','Nouvelle compétence en géophysique.'.encode());assert r==2
   Client(18779).req('docs/'+d['id']+'/preview?version=1',status=401);ok('Aperçu de version privé')
   x=wait_preview(c,d['id'],1);assert x['state']=='ready' and 'photogrammétrie' in x['text'];x=wait_preview(c,d['id'],2);assert x['state']=='ready' and 'géophysique' in x['text'];ok('Deux versions immuables indexées par le moteur de tâches')
   assert c.req('docs/'+d['id']+'/file?version=1',raw=True)=='Ancienne compétence en photogrammétrie.'.encode();m=c.req('search?q=photogrammetrie');assert len(m)==1 and m[0]['id']==d['id'] and m[0]['matchFileRev']==1 and '[photogrammétrie]' in m[0]['matchSnippet'];m=c.req('search?q=competence');assert len(m)==1 and sorted(m[0]['matchedFileRevs'])==[1,2];ok('Recherche sans accents, résultat dédupliqué et accès exact à la version ancienne')
   p=c.req('preferences');p.update(mailEnabled=True,mailAddress='x@example.test\r\nBcc: other@example.test');c.req('preferences','PATCH',p,status=400);p=c.req('preferences');p.update(mailEnabled=True,mailAddress='owner@example.test',quietEnabled=True,quietStart='22:00',quietEnd='07:00',browserNotices=True);c.req('preferences','PATCH',p);status=c.req('notifications/status');assert status['mailEnabled'] and not status['localMailAvailable'] and not status['sent'];ok('Paramètres validés, transport local désactivé : aucun e-mail émis')
   archive=c.req('export',raw=True);ps.append(start(b,18780));t=Client(18780);t.login();restore(t,archive);p=t.req('preferences');assert p['mailEnabled']==False and p['mailAddress']=='owner@example.test' and p['quietEnabled'];assert not t.req('notifications/status')['sent'];ok('Portabilité : réautorisation e-mail obligatoire dans une nouvelle instance')
   assert wait_preview(t,d['id'],1)['state']=='ready';assert t.req('search?q=photogrammetrie')[0]['matchFileRev']==1;ok('Index documentaire reconstruit automatiquement après restauration')
   c.req('integrity/rebuild-index','POST',{});assert wait_preview(c,d['id'],1)['state']=='ready';assert wait_preview(c,d['id'],2)['state']=='ready';assert c.req('search?q=geophysique')[0]['matchFileRev']==2;ok('Reconstruction explicite du texte dérivé')
   d2=c.req('docs','POST',{'name':'PDF de laboratoire','kind':'Autre'});r=upload(c,d2,'minimal.pdf',b'%PDF-1.4\n%%EOF');assert wait_preview(c,d2['id'],r)['state']=='unsupported';ok('Pas d’extraction PDF non isolée')
   d=c.req('docs/'+d['id']);c.req('docs/'+d['id']+'/state','PATCH',{'rev':d['rev'],'state':'trash'});assert not c.req('search?q=photogrammetrie');ok('Document dans la corbeille exclu de la recherche')
  finally:
   for p in ps:stop(p)
if __name__=='__main__':check()
