"""Preserve a real dev.9 database and portable v5 archive in dev.10."""
import pathlib,sys,tempfile
import dev2_api as api
from dev2_api import Client,start,stop,ok,restore
assert len(sys.argv) in (2,3)
expected_version=sys.argv[2] if len(sys.argv)==3 else "0.1.0-dev.10"
oldbin=pathlib.Path(sys.argv[1]).resolve();newbin=api.BIN
with tempfile.TemporaryDirectory(prefix='cdx-dev10-migration-') as td:
 root=pathlib.Path(td);old=root/'old';old.mkdir();dst=root/'restored';dst.mkdir();ps=[]
 try:
  api.BIN=oldbin;p=start(old,18844);ps.append(p);c=Client(18844);c.login();assert c.req('session')['version']=='0.1.0-dev.9'
  co=c.req('companies','POST',{'name':'Ancienne societe','country':'France'});doc=c.req('docs','POST',{'name':'Ancien original','kind':'CV','company':co['id']});payload=b'Ancien original intact';c.req('docs/'+doc['id']+'/file','POST',payload,{'X-Filename':'cv.txt','X-Revision':str(doc['rev'])});prefs=c.req('preferences','PATCH',{**c.req('preferences'),'opacity':65,'language':'en','historySearch':True});c.req('activity-history','POST',{'history':'search','query':'ancienne'});snap=c.req('snapshot');history=c.req('activity-history');archive=c.req('export',raw=True);stop(p)
  api.BIN=newbin;p=start(old,18844,initialize=False);ps.append(p);c=Client(18844);c.login();assert c.req('session')['version']==expected_version;assert c.req('snapshot')==snap and c.req('activity-history')==history;assert c.req('docs/'+doc['id']+'/file',raw=True)==payload and c.req('preferences')['opacity']==65 and c.req('preferences')['language']=='en';assert not c.req('integrity')['critical'];ok('Reprise reelle dev.9 vers dev.10 sans changement de schema ni perte de donnees')
  p=start(dst,18845);ps.append(p);d=Client(18845);d.login();restore(d,archive);assert d.req('snapshot')==snap and d.req('activity-history')==history;assert d.req('docs/'+doc['id']+'/file',raw=True)==payload;assert not d.req('integrity')['critical'];ok('Archive portable dev.9 v5 restauree en dev.10 avec historique et document')
 finally:
  for p in ps:stop(p)
