"""Chromium with a test-only API bridge. New profile and editor tests."""
from pathlib import Path
from playwright.sync_api import sync_playwright
import json,tempfile,urllib.request,urllib.error,time
from dev2_api import Client,start,stop,ok
base=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory(prefix='corpodex-ui-dev9-') as td:
 root=Path(td);p=start(root,18824)
 try:
  c=Client(18824);c.login();co=c.req('companies','POST',{'name':'Documents','country':'France','notes':'**Ancien**\n\n- Note'});ct=c.req('contacts','POST',{'last':'Dupont','companies':[co['id']]});ct2=c.req('contacts','POST',{'last':'Martin','companies':[co['id']]});co2=c.req('companies','POST',{'name':'Beta','country':'France'});doc=c.req('docs','POST',{'name':'CV','kind':'CV','companies':[co['id'],co2['id']]})
  c.req('preferences','PATCH',{**c.req('preferences'),'historyRecords':True,'historySearch':True})
  def bridge(source,path,method,body):
   assert path.startswith('api/v1/') and method in ('GET','POST','PATCH','DELETE');data=body.encode() if isinstance(body,str) else None;headers={'Origin':c.base,'X-CSRF-Token':c.csrf};
   if data is not None:headers['Content-Type']='application/json'
   req=urllib.request.Request(c.base+'/'+path,data=data,headers=headers,method=method)
   try:
    with c.op.open(req,timeout=10) as r:return {'status':r.status,'body':json.loads(r.read())}
   except urllib.error.HTTPError as ex:return {'status':ex.code,'body':json.loads(ex.read())}
  css=(base/'web/style.css').read_text();js=(base/'web/app.js').read_text()
  with sync_playwright() as pw:
   br=pw.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox']);page=br.new_page(viewport={'width':1440,'height':920});errs=[];page.set_default_timeout(10000);page.on('pageerror',lambda e:errs.append(str(e)));page.on('dialog',lambda d:d.accept());page.expose_binding('cdxRequest',bridge)
   page.set_content('<html><head><style>'+css+'</style></head><body><main class="shell dark mode-3" id="shell"></main></body></html>');page.add_script_tag(content="window.EventSource=class{addEventListener(){} close(){}};window.fetch=async(u,o={})=>{let r=await window.cdxRequest(u,o.method||'GET',o.body||null);return {ok:r.status>=200&&r.status<300,status:r.status,json:async()=>r.body}};");page.add_script_tag(content=js);page.locator('.topbar').wait_for(timeout=10000)
   page.keyboard.press('Control+k');page.locator('#global-search').fill('Documents');page.locator('#search-results [data-a="open:company:'+co['id']+'"]').first.click();page.wait_for_timeout(450)
   assert c.req('activity-history')['search'][0]['query']=='Documents' and c.req('activity-history')['records'][0]['id']==co['id'];ok('Recherche utilisee et fiche reellement ouverte enregistrees')
   page.locator('[data-a="form:company:'+co['id']+'"]').first.click();f=page.locator('#edit-form');f.locator('[data-draft-message]').wait_for();r=f.locator('.rich-editor:has(textarea[name=notes])');r.locator('[data-rich=visual]').click();v=r.locator('.rich-visual');v.wait_for(state='visible');assert v.locator('b').text_content()=='Ancien';r.locator('[data-rich=visual]').click();assert r.locator('textarea').input_value()==co['notes'];r.locator('[data-rich=visual]').click();v.fill('Nouveau texte');v.press('Control+a');r.locator('[data-rich=bold]').click()
   if '**Nouveau texte**' not in r.locator('textarea').input_value():
    v.press('Control+a');r.locator('[data-rich=bold]').click()
   assert '**Nouveau texte**' in r.locator('textarea').input_value()
   # Dispatch a hostile HTML clipboard payload; the editor accepts text only.
   v.press('End');v.evaluate("v=>{const d=new DataTransfer();d.setData('text/plain',' <img src=x onerror=alert(1)>');d.setData('text/html','<img src=x onerror=alert(1)>');v.dispatchEvent(new ClipboardEvent('paste',{clipboardData:d,bubbles:true,cancelable:true}))}")
   assert v.locator('img').count()==0;page.wait_for_timeout(1200);draft=c.req('draft?key=companies:'+co['id']);assert 'Nouveau texte' in draft['fields']['notes'];assert '<img src=x' in draft['fields']['notes'];ok('Edition visuelle, bascule sans alteration, gras et collage texte neutralise avec brouillon reel')
   f.locator('button[type=submit]').click();f.wait_for(state='detached');assert 'Nouveau texte' in c.req('companies/'+co['id'])['notes'];assert page.locator('.rich-note img').count()==0;ok('Enregistrement des notes visuelles sans HTML actif')
   page.keyboard.press('Control+k');page.locator('#global-search').fill('>constellation');page.locator('#search-results [data-a="module:relations"]').click();g=page.locator('.window[data-kind=relations]').last;g.locator('[data-graph-field$=graphCollapse]').check();assert g.locator('.graphbox').get_attribute('data-hidden')=='2';assert g.locator('[data-node="'+ct['id']+'"]').count()==0;g.locator('select[data-graph-field$=graphExpanded]').select_option(co['id']);assert g.locator('.graphbox').get_attribute('data-hidden')=='0';assert g.locator('[data-node="'+ct['id']+'"]').count()==1;ok('Repli et deploiement des contacts sans modifier les liens')
   page.locator('.topbar [data-a="module:settings"]').click();w=page.locator('.window[data-kind=settings]').last;w.locator('select[data-pref=language]').select_option('en');page.wait_for_timeout(1100);assert c.req('preferences')['language']=='en';assert page.locator('html').get_attribute('lang')=='en';assert page.locator('.topbar [data-a="module:companies"]').inner_text().strip()=='Companies';assert w.locator('.section-head h2').inner_text()=='Settings';ok('Langue anglaise active dans le bureau, persistante cote serveur')
   page.locator('.topbar [data-a="module:companies"]').click();cw=page.locator('.window[data-kind=companies]').last;assert cw.locator('.section-head h2').inner_text()=='Companies';assert cw.get_by_text('Documents',exact=True).count()>0;assert c.req('companies/'+co['id'])['name']=='Documents';ok('Nom de fiche utilisateur conserve, libelles applicatifs localises seulement')
   page.wait_for_timeout(800);page.screenshot(path=str(base/'docs/evidence/dev9/desktop-en.png'));assert not errs,errs;br.close()
 finally:stop(p)
