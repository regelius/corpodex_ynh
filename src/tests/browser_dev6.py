"""Chromium with a test-only API bridge, not native browser transport."""
from pathlib import Path
from playwright.sync_api import sync_playwright
import json,tempfile,urllib.request,urllib.error,time
from dev2_api import Client,start,stop,ok
base=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory(prefix='corpodex-ui-dev6-') as td:
 root=Path(td);p=start(root,18788)
 try:
  c=Client(18788);c.login();co=c.req('companies','POST',{'name':'Étoile ingénierie','country':'France','notes':'Projet solaire'});ct=c.req('contacts','POST',{'last':'Dupont','companies':[co['id']],'notes':'ancienne information'});c.req('contacts/'+ct['id'],'PATCH',{'rev':ct['rev'],'notes':'nouvelle information'})
  def bridge(source,path,method,body):
   assert path.startswith('api/v1/') and method in ('GET','POST','PATCH');data=body.encode() if isinstance(body,str) else None;headers={'Origin':c.base,'X-CSRF-Token':c.csrf};
   if data is not None:headers['Content-Type']='application/json'
   req=urllib.request.Request(c.base+'/'+path,data=data,headers=headers,method=method)
   try:
    with c.op.open(req,timeout=10) as r:return {'status':r.status,'body':json.loads(r.read())}
   except urllib.error.HTTPError as ex:return {'status':ex.code,'body':json.loads(ex.read())}
  css=(base/'web/style.css').read_text();js=(base/'web/app.js').read_text()
  with sync_playwright() as pw:
   br=pw.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox']);page=br.new_page(viewport={'width':1440,'height':920});errs=[];page.on('pageerror',lambda e:errs.append(str(e)));page.on('dialog',lambda d:d.accept());page.expose_binding('cdxRequest',bridge)
   def load():
    page.set_content('<html><head><style>'+css+'</style></head><body><main class="shell dark mode-3" id="shell"></main></body></html>');page.add_script_tag(content="window.EventSource=class{addEventListener(){} close(){}};window.fetch=async(u,o={})=>{let r=await window.cdxRequest(u,o.method||'GET',o.body||null);return {ok:r.status>=200&&r.status<300,status:r.status,json:async()=>r.body}};");page.add_script_tag(content=js);page.locator('.topbar').wait_for(timeout=10000)
   load();page.keyboard.press('Control+k');page.locator('#global-search').fill('>chrono');page.locator('#search-results [data-a="module:timeline"]').wait_for();assert not page.locator('#search-results [data-a^="open:"]').count();ok('Palette commandes : modules autorises seulement')
   page.locator('#global-search').fill('ancienne');page.locator('[data-a="open-advanced"]').click();w=page.locator('.window[data-kind=searchview]').first;w.locator('.search-results-advanced').get_by_text('Aucun résultat').wait_for();w.locator('input[name=history]').check();w.locator('button[type=submit]').click();w.locator('.search-hit').get_by_text('Dupont',exact=True).wait_for();w.locator('[data-a^="search-version:"]').first.click();page.locator('#lab-dialog').get_by_text('ancienne information',exact=False).wait_for();page.locator('#lab-dialog .lab-close').click();ok('Recherche avancee : ancienne revision accessible')
   w.locator('[data-a^="save-search:"]').click();page.locator('#lab-dialog input[name=name]').fill('Historique test');page.locator('#lab-dialog button[type=submit]').click();page.locator('#lab-dialog').wait_for(state='detached');w.locator('[data-a^="open:searchview:"]').wait_for();saved=c.req('preferences')['savedSearches'][0];assert saved['name']=='Historique test' and 'history=1' in saved['query'];w.locator('[data-a="pin:searchview:'+saved['id']+'"]').click();page.wait_for_timeout(800);assert any(x['id']==saved['id'] for x in c.req('preferences')['desktop']['pins']);ok('Criteres et favori sauvegardes dans le profil serveur')
   w.locator('[data-a="open:searchview:'+saved['id']+'"]').click();w2=page.locator('.window[data-kind=searchview]').last;w2.locator('.search-hit').get_by_text('Dupont',exact=True).wait_for();page.wait_for_timeout(1200);page.screenshot(path=str(base/'docs/evidence/dev6/search-bridge.png'));ok('Recherche enregistree reevaluee depuis les donnees reelles')
   assert not errs,errs;br.close()
 finally:stop(p)
