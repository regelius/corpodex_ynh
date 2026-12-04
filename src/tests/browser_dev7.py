"""Chromium with a test-only API bridge, not native browser transport."""
from pathlib import Path
from playwright.sync_api import sync_playwright
import json,tempfile,urllib.request,urllib.error,time
from dev2_api import Client,start,stop,ok
base=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory(prefix='corpodex-ui-dev7-') as td:
 root=Path(td);p=start(root,18794)
 try:
  c=Client(18794);c.login();co=c.req('companies','POST',{'name':'Étoile ingénierie','country':'France','notes':'Projet solaire'});ct=c.req('contacts','POST',{'last':'Dupont','companies':[co['id']],'notes':'ancienne information'});c.req('contacts/'+ct['id'],'PATCH',{'rev':ct['rev'],'notes':'nouvelle information'})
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
   load();page.keyboard.press('Control+k');page.locator('#global-search').fill('Étoile');page.locator('#search-results [data-a="open:company:'+co['id']+'"]').first.click();page.locator('[data-a="form:company:'+co['id']+'"]').first.click()
   f=page.locator('#edit-form');f.locator('[data-draft-message]').get_by_text('Brouillon enregistré automatiquement',exact=False).wait_for();f.locator('textarea[name=notes]').fill('**Texte riche**\n<script>alert(1)</script>\n- [ ] Action');f.locator('.rich-editor:has(textarea[name=notes]) button[data-rich=preview]').click();assert f.locator('.rich-preview b').text_content()=='Texte riche';assert f.locator('.rich-preview script').count()==0;page.wait_for_timeout(1200);assert c.req('draft?key=companies:'+co['id'])['fields']['notes'].startswith('**Texte');ok('Apercu riche echappe et brouillon serveur reel')
   page.locator('[data-a=modal-close]').first.click();page.locator('[data-a="form:company:'+co['id']+'"]').first.click();f=page.locator('#edit-form');f.locator('[data-draft-restore]').click();assert f.locator('textarea[name=notes]').input_value().startswith('**Texte');f.locator('button[type=submit]').click();page.locator('#edit-form').wait_for(state='detached');assert c.req('companies/'+co['id'])['notes'].startswith('**Texte');assert c.req('draft?key=companies:'+co['id'])['rev']==0;ok('Reprise brouillon puis validation et nettoyage CAS')
   page.keyboard.press('Control+k');page.locator('#global-search').fill('>chrono');page.locator('#search-results [data-a="module:timeline"]').click();w=page.locator('.window[data-kind=timeline]').last;w.locator('select[data-chrono-field$=chronoScale]').select_option('month');assert w.locator('input[data-chrono-field$=chronoFrom]').input_value().endswith('-01');w.locator('[data-a$=":next"][data-a^=chrono-nav]').click();assert w.locator('input[data-chrono-field$=chronoFrom]').input_value().endswith('-01');ok('Chronos : echelle et navigation par mois')
   page.keyboard.press('Control+k');page.locator('#global-search').fill('>constellation');page.locator('#search-results [data-a="module:relations"]').click();g=page.locator('.window[data-kind=relations]').last;g.locator('[data-a$=":graphLayout:structured"]').click();node=g.locator('[data-node="'+co['id']+'"]').first;box=node.bounding_box();page.mouse.move(box['x']+box['width']/2,box['y']+box['height']/2);page.mouse.down();page.mouse.move(box['x']+box['width']/2+40,box['y']+box['height']/2+20,steps=6);page.mouse.up();page.wait_for_timeout(1100);prefs=c.req('preferences');assert any(co['id'] in x.get('graphNodes',{}) for x in prefs['desktop']['spaces'][0]['windows']);ok('Constellation : disposition structuree et deplacement graphique persistant')
   page.screenshot(path=str(base/'docs/evidence/dev7/graph-bridge.png'));assert not errs,errs;br.close()
 finally:stop(p)
