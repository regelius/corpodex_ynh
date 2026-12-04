"""Multiple associations, optional private histories, backward migration and hostile archives."""
import tempfile,pathlib,io,json,zipfile,hashlib,urllib.parse,subprocess,os
import dev2_api as api
from dev2_api import Client,start,stop,ok,restore,changed_zip
with tempfile.TemporaryDirectory(prefix='cdx-dev9-') as td:
 root=pathlib.Path(td); src=root/'src';src.mkdir();p=start(src,18820);ps=[p]
 try:
  c=Client(18820);c.login();c2=Client(18820);c2.login()
  def make(k,**kw):return c.req(k,'POST',kw)
  def pref(**kw):return c.req('preferences','PATCH',{**c.req('preferences'),**kw})
  a,b,unrelated=[make('companies',name=n,country='France') for n in ('Alpha','Beta','Exclue')];a,b,u=[x['id'] for x in (a,b,unrelated)]
  offers=[make('offers',title='Annonce',company=k,text='Texte')['id'] for k in (a,b)]
  apps=[make('apps',title='Candidature',company=k,offer=o,type='Réponse à une annonce',status='Brouillon')['id'] for k,o in zip((a,b),offers)]
  events=[make('events',title='Entretien',company=k,offer=o,app=x,type='Entretien',date='2026-11-30')['id'] for k,o,x in zip((a,b),offers,apps)]
  tasks=[make('tasks',title='Action',company=k,type='Relance',status='À faire')['id'] for k in (a,b)]
  refs={'companies':[a,b],'offers':offers,'apps':apps,'events':events,'tasks':tasks}
  d=make('docs',name='Dossier partage',kind='CV',company=a,**refs);did=d['id'];assert all(set(d[k])==set(v) for k,v in refs.items()) and d['company']==a
  ok('Document lie a deux fiches de chacun des cinq types et ancien rattachement conserve')
  c.req('docs','POST',{'name':'Invalid','kind':'CV','companies':[offers[0]]},status=400)
  c.req('docs','POST',{'name':'Invalid','kind':'CV','tasks':['00000000-0000-4000-8000-000000000000']},status=400)
  c.req('contacts','POST',{'last':'Contact','companies':[a,b]},status=400)
  ok('Types de liens et unicite du rattachement contact proteges')
  c.req('docs/'+did+'/file','POST',b'Original partage',{'X-Filename':'cv.txt','X-Revision':str(d['rev'])});d=c.req('docs/'+did)
  res=c.req('search/advanced?'+urllib.parse.urlencode({'company':b,'kind':'docs','related':0}))['results'];assert did in [x['id'] for x in res]
  bb=c.req('companies/'+b);out=c.req('reports/record','POST',{'kind':'companies','id':b,'rev':bb['rev']},raw=True)
  with zipfile.ZipFile(io.BytesIO(out)) as z:
   data=json.loads(z.read('Donnees.json'));assert did in [x['id'] for x in data['records']['docs']];assert u not in [x['id'] for x in data['records']['companies']];assert b'Original partage' in [z.read(x['path']) for x in data['files']]
  ok('Recherche et export de la seconde entreprise retrouvent le document et son original')
  task=c.req('tasks/'+tasks[1]);c.req('tasks/'+task['id']+'/state','PATCH',{'rev':task['rev'],'state':'trash'},status=400)
  d=c.req('docs/'+did,'PATCH',{'rev':d['rev'],'tasks':[tasks[0]]});task=c.req('tasks/'+tasks[1]);c.req('tasks/'+task['id']+'/state','PATCH',{'rev':task['rev'],'state':'trash'});task=c.req('tasks/'+task['id']);c.req('purge/challenge','POST',{'kind':'tasks','id':task['id'],'rev':task['rev']},status=400)
  ok('Suppression protegee par associations actuelles puis historiques')
  c.req('activity-history','POST',{'history':'search','query':'prive'});c.req('activity-history','POST',{'history':'records','kind':'companies','id':a});h=c.req('activity-history');assert not h['search'] and not h['records'];ok('Deux historiques desactives par defaut')
  pref(historySearch=True,historyRecords=False);c.req('activity-history','POST',{'history':'search','query':'alpha'});c.req('activity-history','POST',{'history':'search','query':'beta'});c.req('activity-history','POST',{'history':'search','query':'alpha'});c.req('activity-history','POST',{'history':'records','kind':'companies','id':a});h=c.req('activity-history');assert [x['query'] for x in h['search']]==['alpha','beta'] and not h['records'];ok('Historique des recherches opt-in, dedoublonnage et ordre')
  pref(historyRecords=True);c.req('activity-history','POST',{'history':'records','kind':'companies','id':a});c2.req('activity-history','POST',{'history':'records','kind':'companies','id':b});h=c.req('activity-history');assert [x['id'] for x in h['records']]==[b,a];assert 'activityHistory' not in c.req('preferences');r=pref(activityHistory={'search':[]},opacity=66);assert 'activityHistory' not in r and c.req('activity-history')==h;ok('Historiques entre sessions, protection contre ecrasement par profil')
  c.req('activity-history','POST',{'history':'search','query':'\n invalid'},status=400);c.req('activity-history','POST',{'history':'records','kind':'docs','id':a},status=404)
  c.req('activity-history','DELETE',{'history':'search'});assert not c.req('activity-history')['search'] and len(c.req('activity-history')['records'])==2;ok('Validation des entrees et effacement independant')
  # Purging a non-referenced record removes its entry from recents only.
  disposable=make('companies',name='Disposable',country='France');c.req('activity-history','POST',{'history':'records','kind':'companies','id':disposable['id']});c.req('companies/'+disposable['id']+'/state','PATCH',{'rev':disposable['rev'],'state':'trash'});disposable=c.req('companies/'+disposable['id']);body={'kind':'companies','id':disposable['id'],'rev':disposable['rev']};word=c.req('purge/challenge','POST',body)['word'];c.req('purge','POST',{**body,'word':word});assert disposable['id'] not in [x['id'] for x in c.req('activity-history')['records']];ok('Purge definitive efface la fiche de son historique prive')
  pref(savedViews=[{'id':'view-00000000-0000-4000-8000-000000000001','name':'Groupes','kind':'relations','target':'','options':{'graphCollapse':'yes','graphExpanded':b}}]);c.req('activity-history','POST',{'history':'search','query':'restaurer'})
  snap=c.req('snapshot');h=c.req('activity-history');archive=c.req('export',raw=True)
  with zipfile.ZipFile(io.BytesIO(archive)) as z:assert json.loads(z.read('data.json'))['format']==6
  dst=root/'dst';dst.mkdir();p2=start(dst,18821);ps.append(p2);t=Client(18821);t.login()
  def invalid_history(m):
   x=json.loads(m['data.json']);x['versions'][did][-1]['companies']=[offers[0]];m['data.json']=json.dumps(x).encode();manifest=json.loads(m['manifest.json']);manifest['data.json']=hashlib.sha256(m['data.json']).hexdigest();m['manifest.json']=json.dumps(manifest).encode()
  restore(t,changed_zip(archive,invalid_history),status=400);assert all(not x for x in t.req('snapshot').values());ok('ZIP v6 : relation historique de mauvais type refusee avant publication')
  restore(t,archive);assert t.req('snapshot')==snap and t.req('activity-history')==h;assert t.req('preferences')['savedViews'][0]['options']['graphExpanded']==b;assert not t.req('integrity')['critical'];ok('Archive v6 : liens multiples, historiques et groupes restaures')
  if len(os.sys.argv)>1:
   prev=api.BIN;api.BIN=pathlib.Path(os.sys.argv[1]).resolve();old=root/'old';old.mkdir();po=start(old,18822);ps.append(po);oc=Client(18822);oc.login();x=oc.req('companies','POST',{'name':'Ancienne','country':'France'});od=oc.req('docs','POST',{'name':'Ancien CV','kind':'CV','company':x['id']});legacy=oc.req('export',raw=True);old_snapshot=oc.req('snapshot');stop(po);api.BIN=prev
   po=start(old,18822,initialize=False);ps.append(po);oc=Client(18822);oc.login();assert oc.req('snapshot')==old_snapshot;assert not oc.req('integrity')['critical'];stop(po)
   dst2=root/'legacy';dst2.mkdir();p3=start(dst2,18823);ps.append(p3);lc=Client(18823);lc.login();restore(lc,legacy);assert lc.req('snapshot')==old_snapshot
   ok('Migration reelle dev8 vers schema 5 et restauration ZIP v4 sans modification des anciennes fiches')
 finally:
  for p in ps:stop(p)
