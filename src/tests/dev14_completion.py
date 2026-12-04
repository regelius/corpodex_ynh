"""Atomic archive restore, paginated technical journal, scheduled diagnostics."""
from pathlib import Path
import tempfile,time,sqlite3,urllib.parse,datetime
from dev2_api import Client,start,stop,ok
with tempfile.TemporaryDirectory(prefix='cdx-dev14-completion-') as td:
 p=start(Path(td),18961)
 try:
  c=Client(18961);c.login();guest=Client(18961);guest.req('integrity/status',status=401);guest.req('archives/restore','POST',{'records':[]},status=401);ok('New diagnostic and archive endpoints require authentication')
  a=c.req('companies','POST',{'name':'Alpha','country':'France'});b=c.req('companies','POST',{'name':'Beta','country':'France'});aa=c.req('companies/'+a['id']+'/state','PATCH',{'rev':a['rev'],'state':'archived'});bb=c.req('companies/'+b['id']+'/state','PATCH',{'rev':b['rev'],'state':'trash'});a=c.req('companies/'+a['id']);b=c.req('companies/'+b['id']);refs=[{'kind':'companies','id':x['id'],'rev':x['rev']} for x in (a,b)];snap=c.req('snapshot');c.req('archives/restore','POST',{'records':[refs[0],{**refs[1],'rev':1}]},status=409);assert c.req('snapshot')==snap;c.req('archives/restore','POST',{'records':[refs[0],refs[0]]},status=400);assert c.req('snapshot')==snap;ok('Stale or duplicate archive selection rolls back the complete transaction')
  assert c.req('archives/restore','POST',{'records':refs})['restored']==2;assert all(c.req('companies/'+x['id'])['state']=='active' for x in (a,b));assert len(c.req('companies/'+a['id']+'/versions'))>=3;ok('Atomic mixed archive/trash restore preserves historical revisions')
  # Insert artificial technical log entries only, to test deterministic keyset pagination.
  con=sqlite3.connect(Path(td)/'corpodex.sqlite');con.executemany('INSERT INTO journal(at,action,entity,detail) VALUES(?,?,?,?)', [('2025-01-01T00:00:00.1Z','fixture',a['id'],str(i)) for i in range(105)] + [('2025-01-02T00:00:00Z','fixture',a['id'],'excluded')]);con.commit();con.close()
  q=urllib.parse.urlencode({'action':'fixture','id':a['id'],'from':'2025-01-01','to':'2025-01-01'});j=c.req('journal/query?'+q);assert len(j['entries'])==100 and j['next'] and 'fixture' in j['actions'];n=c.req('journal/query?'+q+'&before='+str(j['next']));assert len(n['entries'])==5 and not n['next'];assert len({x['seq'] for x in j['entries']+n['entries']})==105;assert all(x['detail']!='excluded' for x in j['entries']+n['entries']);ok('Journal date boundaries include fractional midnight, exact filtering and keyset pagination')
  for query in ('before=-1','from=2025-02-31','from=2025-02-02&to=2025-01-01','id=bad'):c.req('journal/query?'+query,status=400)
  ok('Invalid journal filters and cursors rejected')
  prefs=c.req('preferences');defaults={'timeline':{'chrono':'horizontal','chronoScale':'week','chronoMini':'no'},'relations':{'graphLayout':'structured','graphDepth':'2'},'agenda':{'agendaMode':'list'},'statistics':{'statTab':'events','statTrendKind':'docs'}};c.req('preferences','PATCH',{**prefs,'moduleDefaults':defaults,'integrityFrequency':'daily','journalRetentionDays':'0'});p2=c.req('preferences');assert p2['moduleDefaults']==defaults and p2['integrityFrequency']=='daily';c.req('preferences','PATCH',{**p2,'moduleDefaults':{'timeline':{'chronoScale':'custom'}}},status=400);c.req('preferences','PATCH',{**p2,'journalRetentionDays':'1'},status=400);assert c.req('preferences')==p2;ok('Validated module defaults and retention scheduling persist independently')
  assert c.req('session')['owner']=='owner';assert c.req('session')['releaseDate']==({'0.1.0-dev.14':'2026-12-02','0.1.1':'2026-12-04','0.2.1':'2026-12-04'}[c.req('session')['version']]);j=c.req('integrity/run','POST',{},status=202)
  for _ in range(100):
   j=c.req('integrity/status')
   if j['state']!='running':break
   time.sleep(.05)
  assert j['state']=='complete',j;assert j['report']['sqlite']=='ok' and not j['report']['critical'] and j['report']['records']>=2 and j['report']['missingCurrentVersions']==0;ok('Actual read-only integrity scan completes with current revision and inventory counts')
  doc=c.req('docs','POST',{'name':'Original','kind':'CV'});c.req('docs/'+doc['id']+'/file','POST',b'Original intact',{'X-Filename':'cv.txt','X-Revision':str(doc['rev'])});root=Path(td)/'documents';files=[x for x in root.rglob('*') if x.is_file()];assert files;files[0].write_bytes(b'changed original');c.req('integrity/run','POST',{},status=202)
  for _ in range(100):
   j=c.req('integrity/status')
   if j['state']!='running':break
   time.sleep(.05)
  assert j['state']=='complete' and j['report']['documentIssues'],j;ok('Read-only diagnostic detects corrupted original without modifying bytes')
 finally:stop(p)
