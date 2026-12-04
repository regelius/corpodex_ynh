"""Version coherence and profile image round trip on the actual API."""
import tempfile,pathlib,io,json,hashlib,base64
from PIL import Image
from dev2_api import Client,start,stop,ok,restore,changed_zip
with tempfile.TemporaryDirectory(prefix='cdx-dev12-integrity-') as td:
 root=pathlib.Path(td); src=root/'src'; dst=root/'dst';src.mkdir();dst.mkdir();ps=[]
 try:
  ps.append(start(src,18931));ps.append(start(dst,18932));c=Client(18931);c.login();d=Client(18932);d.login()
  company=c.req('companies','POST',{'name':'Société test','country':'France'});cid=company['id'];company=c.req('companies/'+cid,'PATCH',{'rev':company['rev'],'city':'Paris'})
  doc=c.req('docs','POST',{'name':'CV','kind':'CV','company':cid});c.req('docs/'+doc['id']+'/file','POST',b'Original',{'X-Filename':'cv.txt','X-Revision':str(doc['rev'])})
  buf=io.BytesIO();Image.new('RGB',(16,16),(30,70,110)).save(buf,format='JPEG');image='data:image/jpeg;base64,'+base64.b64encode(buf.getvalue()).decode()
  c.req('preferences','PATCH',{**c.req('preferences'),'backgroundMode':'image','backgroundImage':'https://example.invalid/a.jpg'},status=400)
  c.req('preferences','PATCH',{**c.req('preferences'),'backgroundMode':'image','backgroundImage':image});assert c.req('preferences')['backgroundImage']==image;ok('Wallpaper valid and server stored; external image refused')
  archive=c.req('export',raw=True)
  def modify(m,remove):
   x=json.loads(m['data.json']);vs=x['versions'][cid];v=next(v for v in vs if v['rev']==company['rev']);
   if remove:vs.remove(v)
   else:v['name']='Changed history only'
   m['data.json']=json.dumps(x).encode();manifest=json.loads(m['manifest.json']);manifest['data.json']=hashlib.sha256(m['data.json']).hexdigest();m['manifest.json']=json.dumps(manifest).encode()
  for remove in (False,True):
   restore(d,changed_zip(archive,lambda m:modify(m,remove)),status=400);assert all(not x for x in d.req('snapshot').values());ok('ZIP v6 with '+('missing' if remove else 'divergent')+' current version refused atomically')
  restore(d,archive);assert d.req('snapshot')==c.req('snapshot');assert d.req('preferences')['backgroundImage']==image;assert not d.req('integrity')['critical'];ok('Valid archive retains records, document and wallpaper')
 finally:
  for p in ps:stop(p)
