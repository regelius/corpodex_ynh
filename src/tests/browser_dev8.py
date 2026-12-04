"""Chromium with a test-only API bridge, not native browser transport."""
from pathlib import Path
from playwright.sync_api import sync_playwright
import json,tempfile,urllib.request,urllib.error,time
from dev2_api import Client,start,stop,ok
base=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory(prefix='corpodex-ui-dev8-') as td:
 root=Path(td);p=start(root,18812)
 try:
  c=Client(18812);c.login();co=c.req('companies','POST',{'name':'Étoile ingénierie','country':'France','notes':'Projet solaire'});ct=c.req('contacts','POST',{'last':'Dupont','companies':[co['id']],'notes':'ancienne information'});c.req('contacts/'+ct['id'],'PATCH',{'rev':ct['rev'],'notes':'nouvelle information'})
  c.req('events','POST',{'company':co['id'],'title':'Premier échange','type':'Appel','date':'2025-01-01'});c.req('events','POST',{'company':co['id'],'title':'Second échange','type':'Courriel','date':'2025-12-01'});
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
   def load():
    page.set_content('<html><head><style>'+css+'</style></head><body><main class="shell dark mode-3" id="shell"></main></body></html>');page.add_script_tag(content="window.EventSource=class{addEventListener(){} close(){}};window.fetch=async(u,o={})=>{let r=await window.cdxRequest(u,o.method||'GET',o.body||null);return {ok:r.status>=200&&r.status<300,status:r.status,json:async()=>r.body}};");page.add_script_tag(content=js);page.locator('.topbar').wait_for(timeout=10000)
   load();page.keyboard.press('Control+k');page.locator('#global-search').fill('Dupont');page.locator('#search-results [data-a="open:person:'+ct['id']+'"]').first.click();page.locator('[data-a="form:person:'+ct['id']+'"]').first.click();f=page.locator('#edit-form');f.locator('[data-draft-message]').get_by_text('Brouillon enregistré automatiquement',exact=False).wait_for();f.locator('input[name=phones]').first.fill('+33 1 12 34 56 78');f.locator('[data-repeat=phones] [data-coordinate-label]').first.fill('Bureau');page.wait_for_timeout(1200);assert c.req('draft?key=contacts:'+ct['id'])['fields']['phoneLabels']==['+33 1 12 34 56 78\tBureau'];f.locator('button[type=submit]').click();f.wait_for(state='detached');assert c.req('contacts/'+ct['id'])['phoneLabels']==['+33 1 12 34 56 78\tBureau'];ok('Libelle de coordonnee edite puis stocke par API et brouillon reel')
   page.keyboard.press('Control+k');page.locator('#global-search').fill('>chrono');page.locator('#search-results [data-a="module:timeline"]').click();w=page.locator('.window[data-kind=timeline]').last
   w.locator('select[data-chrono-field$=chronoIdle]').select_option('yes');assert '1 intervalles' in w.locator('details:has(summary:has-text("intervalles")) summary').text_content();w.locator('details:has(summary:has-text("intervalles")) summary').click();assert w.get_by_text('334 jours',exact=True).count()==1;ok('Duree historique reelle calculee, aucune recommandation ni action creee')
   w.locator('select[data-chrono-field$=chronoScale]').select_option('month');page.wait_for_timeout(650);w.locator('.named-views summary').first.click();w.locator('[data-a^=named-save]').click();d=page.locator('#lab-dialog');d.locator('input[name=name]').fill('Vue mensuelle');d.locator('button[type=submit]').click();d.wait_for(state='detached');page.wait_for_timeout(900)
   saved=c.req('preferences')['savedViews'][0];assert saved['name']=='Vue mensuelle' and saved['options']['chronoScale']=='month';w=page.locator('.window[data-kind=timeline]').last;assert w.locator('select[data-chrono-field$=chronoScale]').input_value()=='month';assert page.locator('.window[data-kind=timeline]').count()==2;ok('Chronos nomme : fenetre independante et criteres persistants')
   page.keyboard.press('Control+k');page.locator('#global-search').fill('>constellation');page.locator('#search-results [data-a="module:relations"]').click();g=page.locator('.window[data-kind=relations]').last;g.locator('[data-a$=":graphLayout:structured"]').click();page.wait_for_timeout(650);g.locator('.named-views summary').first.click();g.locator('[data-a^=named-save]').click();d=page.locator('#lab-dialog');d.locator('input[name=name]').fill('Reseau structure');d.locator('button[type=submit]').click();d.wait_for(state='detached');page.wait_for_timeout(1000)
   graph=c.req('preferences')['savedViews'][1];assert graph['options']['graphLayout']=='structured';g=page.locator('.window[data-kind=relations]').last;assert 'selected-option' in g.locator('[data-a$=":graphLayout:structured"]').get_attribute('class');ok('Constellation nommee : disposition structuree restauree dans une fenetre distincte')
   g.locator('.named-views summary').first.click();g.locator('[data-a="pin:relations:'+graph['id']+'"]').click();page.wait_for_timeout(800);assert any(x['id']==graph['id'] for x in c.req('preferences')['desktop']['pins']);ok('Favori de vue enregistre dans le Bureau serveur')
   page.screenshot(path=str(base/'docs/evidence/dev8/views-bridge.png'));assert not errs,errs;br.close()
 finally:stop(p)
