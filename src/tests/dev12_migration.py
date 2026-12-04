"""Preserve real dev.11 instance and portable ZIP v5 in new build."""
import pathlib,sys,tempfile
import dev2_api as api
from dev2_api import Client,start,stop,ok,restore
assert len(sys.argv) in (2,3)
expected_version=sys.argv[2] if len(sys.argv)==3 else "0.1.0-dev.12"
oldbin=pathlib.Path(sys.argv[1]).resolve();newbin=api.BIN
with tempfile.TemporaryDirectory(prefix='cdx-dev12-migration-') as td:
 root=pathlib.Path(td);old=root/'old';old.mkdir();dst=root/'restored';dst.mkdir();ps=[]
 try:
  api.BIN=oldbin;p=start(old,18933);ps.append(p);c=Client(18933);c.login();assert c.req('session')['version']=='0.1.0-dev.11'
  co=c.req('companies','POST',{'name':'Société de recette','country':'France'});doc=c.req('docs','POST',{'name':'Original','kind':'CV','company':co['id']});payload=b'Original intact';c.req('docs/'+doc['id']+'/file','POST',payload,{'X-Filename':'cv.txt','X-Revision':str(doc['rev'])});prefs=c.req('preferences','PATCH',{**c.req('preferences'),'opacity':65,'language':'en','historySearch':True,'documentLimitMiB':2});c.req('activity-history','POST',{'history':'search','query':'ancienne'});snap=c.req('snapshot');history=c.req('activity-history');archive=c.req('export',raw=True);stop(p)
  api.BIN=newbin;p=start(old,18933,initialize=False);ps.append(p);c=Client(18933);c.login();assert c.req('session')['version']==expected_version;assert c.req('snapshot')==snap and c.req('activity-history')==history;assert c.req('docs/'+doc['id']+'/file',raw=True)==payload and c.req('preferences')['opacity']==65 and c.req('preferences')['language']=='en' and c.req('preferences')['documentLimitMiB']==2;assert not c.req('integrity')['critical'];ok('Real dev.11 database reopened without data or profile change')
  p=start(dst,18934);ps.append(p);d=Client(18934);d.login();restore(d,archive);assert d.req('snapshot')==snap and d.req('activity-history')==history;assert d.req('docs/'+doc['id']+'/file',raw=True)==payload;assert not d.req('integrity')['critical'];ok('Portable dev.11 ZIP v5 restored with data and history')
 finally:
  for p in ps:stop(p)
