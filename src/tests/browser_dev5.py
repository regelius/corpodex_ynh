"""Chromium report exports via test-only bridge to real SQLite API."""
from pathlib import Path
from playwright.sync_api import sync_playwright
import base64,io,json,tempfile,urllib.request,urllib.error,zipfile,subprocess,xml.etree.ElementTree as ET
from dev2_api import Client,start,stop,ok
base=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory(prefix='corpodex-ui-dev5-') as td:
 root=Path(td);p=start(root,18784)
 try:
  c=Client(18784);c.login();co=c.req('companies','POST',{'name':'Asteria Énergies','country':'France'});ct=c.req('contacts','POST',{'last':'Contact test','companies':[co['id']]});e=c.req('events','POST',{'title':'Échange sélectionné','company':co['id'],'contacts':[ct['id']],'date':'2026-11-01','type':'Courriel'});other=c.req('events','POST',{'title':'Autre date','company':co['id'],'date':'2025-11-01','type':'Courriel'})
  def request_bridge(source,path,method,body):
   assert path.startswith('api/v1/') and method in ('GET','POST','PATCH');data=body.encode() if isinstance(body,str) else None;headers={'Origin':c.base,'X-CSRF-Token':c.csrf};
   if data is not None:headers['Content-Type']='application/json'
   req=urllib.request.Request(c.base+'/'+path,data=data,headers=headers,method=method)
   try:
    with c.op.open(req,timeout=10) as r:
     typ=r.headers.get_content_type();b=r.read();return {'status':r.status,'body':json.loads(b) if typ=='application/json' else None,'binary':base64.b64encode(b).decode(),'type':typ}
   except urllib.error.HTTPError as ex:return {'status':ex.code,'body':json.loads(ex.read())}
  css=(base/'web/style.css').read_text();js=(base/'web/app.js').read_text()
  with sync_playwright() as pw:
   br=pw.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox']);page=br.new_page(viewport={'width':1440,'height':920},accept_downloads=True);errs=[];page.on('pageerror',lambda e:errs.append(str(e)));page.on('dialog',lambda d:d.accept());page.expose_binding('cdxRequest',request_bridge)
   page.set_content('<html><head><style>'+css+'</style></head><body><main class="shell dark mode-3" id="shell"></main></body></html>');page.add_script_tag(content="window.EventSource=class{addEventListener(){} close(){}};window.fetch=async(u,o={})=>{let r=await window.cdxRequest(u,o.method||'GET',o.body||null);return {ok:r.status>=200&&r.status<300,status:r.status,json:async()=>r.body,blob:async()=>new Blob([Uint8Array.from(atob(r.binary),x=>x.charCodeAt(0))],{type:r.type})}};");page.add_script_tag(content=js);page.locator('.topbar').wait_for(timeout=10000)
   def click(s):page.locator(s).first.click(timeout=10000)
   def act(s):click('[data-a='+json.dumps(s)+']');page.wait_for_timeout(350)
   def dl(s,name):
    with page.expect_download(timeout=15000) as info:click(s)
    f=root/name;info.value.save_as(str(f));return f
   act('module:companies');act('open:company:'+co['id']);act('record-export:company:'+co['id']);f=dl('#lab-dialog button[type=submit]','fiche.zip');assert zipfile.is_zipfile(f);ok('UI archive fiche reliee au backend')
   page.locator('#lab-dialog').wait_for(state='detached');act('open:timeline:'+co['id']);w=page.locator('.window[data-kind=timeline]').first;w.locator('input[data-chrono-field$=chronoFrom]').fill('2026-01-01');w.locator('input[data-chrono-field$=chronoFrom]').dispatch_event('change');page.wait_for_timeout(300);f=dl('.window[data-kind=timeline] [data-a$=":pdf"]','chronos.pdf');t=subprocess.check_output(['pdftotext',str(f),'-']).decode();assert 'Échange sélectionné' in t and 'Autre date' not in t;ok('UI export Chronos : filtre reel respecte')
   click('.window[data-kind=timeline] [data-a^="close:"]');page.wait_for_timeout(450);act('open:relations:'+co['id']);page.wait_for_timeout(1200);page.locator('.window[data-kind=relations] .graphbox').first.wait_for();f=dl('.window[data-kind=relations] [data-a$=":svg"]','graph.svg');svg=ET.parse(f);assert any('Contact test' in (x.text or '') for x in svg.getroot().iter()) and 'var(--' not in f.read_text();ok('SVG autonome : couleurs resolues et contenu reel')
   png=dl('.window[data-kind=relations] [data-a$=":png"]','graph.png');assert png.read_bytes()[:8]==b'\x89PNG\r\n\x1a\n';pdf=dl('.window[data-kind=relations] [data-a$=":pdf"]','graph.pdf');subprocess.run(['pdfinfo',str(pdf)],check=True,stdout=subprocess.DEVNULL);ok('Constellation PNG et PDF generes et lisibles')
   assert not errs,errs;br.close()
 finally:stop(p)
