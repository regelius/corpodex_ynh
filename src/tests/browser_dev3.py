"""Chromium with a test-only request bridge to the real loopback backend.
The browser transport is replaced, not API responses or business persistence.
No claim of native browser cookie, CSP, SSE, or proxy qualification.
"""
from pathlib import Path
from playwright.sync_api import sync_playwright
import json, tempfile, urllib.request, urllib.error
from dev2_api import Client,start,stop,ok
base=Path(__file__).resolve().parents[1]; evidence=base/'docs/evidence/dev3';evidence.mkdir(parents=True,exist_ok=True)
with tempfile.TemporaryDirectory(prefix='corpodex-ui-dev3-') as td:
 p=start(Path(td),18772)
 try:
  c=Client(18772);c.login();a=c.req('companies','POST',{'name':'Asteria','siren':'123456789','city':'Paris'});b=c.req('companies','POST',{'name':'ASTERIA','siren':'123456789','city':'Lyon'});d=c.req('companies','POST',{'name':'Novaxis'});contact=c.req('contacts','POST',{'first':'Jean','last':'Dupont','companies':[d['id']]});e=c.req('events','POST',{'title':'Ancien contact','type':'Courriel','date':'2024-01-01','company':a['id'],'contacts':[contact['id']]});c.req('events','POST',{'title':'Entretien ultérieur','type':'Entretien','date':'2024-04-01','company':d['id'],'contacts':[contact['id']]});app=c.req('apps','POST',{'title':'Candidature test','company':a['id'],'type':'Spontanée','status':'Envoyée','date':'2024-02-01'});doc=c.req('docs','POST',{'name':'CV','kind':'CV'});c.req('docs/'+doc['id']+'/file','POST',b'CV historique',{'X-Filename':'cv.txt','X-Revision':str(doc['rev'])});doc2=c.req('docs/'+doc['id']);c.req('docs/'+doc['id']+'/file','POST',b'CV courant',{'X-Filename':'cv.txt','X-Revision':str(doc2['rev'])})
  # Browser JS calls the actual API through urllib using an authenticated test client.
  def request_bridge(source,path,method,body):
   assert path.startswith('api/v1/') and method in ('GET','POST','PATCH');data=body.encode() if isinstance(body,str) else None
   headers={'Origin':c.base,'X-CSRF-Token':c.csrf};
   if data is not None:headers['Content-Type']='application/json'
   req=urllib.request.Request(c.base+'/'+path,data=data,headers=headers,method=method)
   try:
    with c.op.open(req,timeout=10) as r:return {'status':r.status,'body':json.loads(r.read())}
   except urllib.error.HTTPError as ex:return {'status':ex.code,'body':json.loads(ex.read())}
  css=(base/'web/style.css').read_text();js=(base/'web/app.js').read_text()
  with sync_playwright() as pw:
   br=pw.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox']);page=br.new_page(viewport={'width':1440,'height':920});errs=[];page.on('pageerror',lambda e:errs.append(str(e)));page.on('dialog',lambda d:d.accept());page.expose_binding('cdxRequest',request_bridge)
   page.set_content('<html><head><style>'+css+'</style></head><body><main class="shell dark mode-3" id="shell"></main></body></html>');page.add_script_tag(content="window.EventSource=class{addEventListener(){} close(){}};window.fetch=async(u,o={})=>{let r=await window.cdxRequest(u,o.method||'GET',o.body||null);return {ok:r.status>=200&&r.status<300,status:r.status,json:async()=>r.body}};");page.add_script_tag(content=js);page.locator('.topbar').wait_for(timeout=10000)
   def click(s):page.locator(s).first.click(timeout=10000)
   def act(s):click('[data-a='+json.dumps(s)+']');page.wait_for_timeout(1000)
   def close_window(kind):click('.window[data-kind='+kind+'] [data-a^="close:"]');page.wait_for_timeout(1000)
   act('module:companies');act('open:company:'+a['id']);act('relation-company:'+a['id']);page.locator('#lab-dialog select[name=to]').select_option(d['id']);page.locator('#lab-dialog input[name=type]').fill('Partenaire');click('#lab-dialog button[type=submit]');page.locator('#lab-dialog').wait_for(state='detached');assert len(c.req('relations')['companies'])==1;page.locator('.window[data-kind=company]').get_by_text('Partenaire',exact=True).wait_for();ok('UI → API réelle : création d’une relation interentreprises')
   act('module:relations');page.locator('.window[data-kind=relations] .relation-edge[data-edge-type=history]').first.wait_for();assert page.locator('.window[data-kind=relations] .relation-edge[data-edge-type=current]').count()==1;assert page.locator('.window[data-kind=relations] .relation-edge[data-edge-type=companies]').count()==1;page.screenshot(path=str(evidence/'constellation-bridge.png'));click('.window[data-kind=relations] [data-a$=":graphLayer:history"]');assert page.locator('.window[data-kind=relations] .relation-edge[data-edge-type=current]').count()==0;ok('Constellation : liens actuels, historiques et déclarés, filtre de couche')
   close_window('relations');act('module:timeline');page.locator('.window[data-kind=timeline] select[data-chrono-field$=chronoOrigin]').select_option('manual');click('.window[data-kind=timeline] [data-a$=":chrono:horizontal"]');page.locator('.chronoscroll').wait_for();assert page.locator('.chronopoint').count()==2;click('.window[data-kind=timeline] [data-a$=":chrono:lanes"]');assert page.locator('.chronolane').count()==2;page.screenshot(path=str(evidence/'chronos-bridge.png'));page.locator('.window[data-kind=timeline] input[data-chrono-field$=chronoFrom]').fill('2024-03-01');page.locator('.window[data-kind=timeline] input[data-chrono-field$=chronoFrom]').dispatch_event('change');assert page.locator('.chronopoint').count()==1;ok('Chronos : frise proportionnelle, pistes par entreprise et filtre de dates')
   close_window('timeline');act('relation-merge:company:'+a['id']);page.locator('#lab-dialog select[name=absorb]').select_option(b['id']);page.locator('#lab-dialog select[name=choice_name]').select_option('keep');page.locator('#lab-dialog select[name=choice_city]').select_option('absorb');page.screenshot(path=str(evidence/'fusion-bridge.png'));click('#lab-dialog button[type=submit]');page.locator('#lab-dialog').wait_for(state='detached');assert c.req('companies/'+a['id'])['city']=='Lyon';assert c.req('companies/'+b['id'])['state']=='archived';ok('UI → API réelle : choix des champs et fusion')
   m=next(x for x in c.req('relations')['merges'] if not x['undone']);act('relation-undo:'+m['id']);assert c.req('companies/'+b['id'])['state']=='active' and c.req('companies/'+a['id'])['city']=='Paris';ok('UI → API réelle : annulation ciblée')
   click('.window[data-kind=company] [data-a$=":apps"]');act('open:app:'+app['id']);act('relation-transmit:'+app['id']);page.locator('#lab-dialog select[name=doc]').select_option(doc['id']);page.locator('#lab-dialog select[name=fileRev] option[value="1"]').wait_for(state='attached');page.locator('#lab-dialog select[name=fileRev]').select_option('1');page.locator('#lab-dialog input[name=date]').fill('2024-02-02');page.screenshot(path=str(evidence/'transmission-bridge.png'));click('#lab-dialog button[type=submit]');page.locator('#lab-dialog').wait_for(state='detached');assert c.req('relations')['transmissions'][0]['fileRev']==1;page.locator('.window[data-kind=app] a[href$="?version=1"]').wait_for();ok('UI → API réelle : sélection et conservation de la version transmise')
   assert not errs,errs;br.close()
 finally:stop(p)
