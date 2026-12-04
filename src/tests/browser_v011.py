"""0.1.1 desktop/forms regression through a bridge to the actual API.
CORPODEX_TEST_BIN selects the backend. A historical backend only establishes
front-end compatibility, not compilation of the new version. Fictional data.
"""
from pathlib import Path
import json, tempfile, urllib.request, urllib.error, os
from playwright.sync_api import sync_playwright, expect
from dev2_api import Client,start,stop,ok
base=Path(__file__).resolve().parents[1]
output=Path(os.environ.get('CORPODEX_UI_EVIDENCE',str(base/'docs/evidence/v011')))
output.mkdir(parents=True,exist_ok=True)
with tempfile.TemporaryDirectory(prefix='cdx-v011-ui-') as td:
 p=start(Path(td),18971)
 try:
  c=Client(18971);c.login();c.req('preferences','PATCH',{**c.req('preferences'),'animations':False,'language':'fr'})
  def bridge(source,path,method,body):
   assert path.startswith('api/v1/') and method in ('GET','POST','PATCH','DELETE'),(path,method)
   data=body.encode() if isinstance(body,str) else None
   h={'Origin':c.base,'X-CSRF-Token':c.csrf}
   if data is not None:h['Content-Type']='application/json'
   req=urllib.request.Request(c.base+'/'+path,data=data,headers=h,method=method)
   try:
    with c.op.open(req,timeout=20) as r:return {'status':r.status,'body':json.loads(r.read())}
   except urllib.error.HTTPError as ex:return {'status':ex.code,'body':json.loads(ex.read())}
  with sync_playwright() as pw:
   br=pw.chromium.launch(executable_path=os.environ.get('CORPODEX_CHROMIUM','/usr/bin/chromium'),headless=True,args=['--no-sandbox'])
   page=br.new_page(viewport={'width':1920,'height':1080});errs=[];page.set_default_timeout(10000);page.on('pageerror',lambda e:errs.append(str(e)));page.on('dialog',lambda d:d.accept());page.expose_binding('cdxRequest',bridge)
   css=(base/'web/style.css').read_text();app=(base/'web/app.js').read_text()
   page.set_content('<html><head><style>'+css+'</style></head><body><main class="shell dark mode-3" id="shell"></main></body></html>')
   page.add_script_tag(content="""window.EventSource=class{addEventListener(){} close(){}};window.fetch=async(u,o={})=>{let r=await window.cdxRequest(u,o.method||'GET',o.body||null);return {ok:r.status>=200&&r.status<300,status:r.status,json:async()=>r.body}};""")
   page.add_script_tag(content=app);page.locator('.topbar').wait_for()
   expect(page.locator('.taskbar,.mobile-nav')).to_have_count(0);expect(page.locator('.desktop-empty h1,.desktop-empty .eyebrow,.desktop-empty p')).to_have_count(0)
   assert page.locator('.topbar').bounding_box()['height']==44
   ws=page.locator('#workspace').bounding_box();assert abs(ws['y']+ws['height']-1080)<1
   page.screenshot(path=str(output/'bureau-1080p.png'));ok('Bureau épuré, bandeau 44 px, aucune barre inférieure')
   def open_form(kind):
    page.locator('.topbar [data-a="create"]').click();page.locator('.modal [data-a="form:'+kind+'"]').click();expect(page.locator('#edit-form')).to_be_visible();expect(page.locator('.draft-status')).to_be_visible()
    return page.locator('#edit-form')
   def close_form():
    page.locator('.modal-head [data-a=modal-close]').click();expect(page.locator('#edit-form')).to_have_count(0)
   for width,height,cols in [(390,844,1),(1024,768,2),(1280,720,3),(1920,1080,4),(2560,1440,5),(3840,2160,6)]:
    page.set_viewport_size({'width':width,'height':height});form=open_form('company');grid=form.locator('.entity-form-grid');n=grid.evaluate("e=>getComputedStyle(e).gridTemplateColumns.split(' ').length");assert n==cols,(width,n,cols)
    dialog=page.locator('.form-modal').bounding_box();assert dialog['width']>=width-32,(width,dialog)
    assert grid.evaluate('e=>e.scrollWidth<=e.clientWidth+1'),width
    assert form.locator('input[name=name]').count()==1
    assert form.locator('input[name=country]').input_value()=='France'
    if width==1920:assert grid.evaluate('e=>e.scrollHeight<=e.clientHeight+1'), '1080p should fit complete company form'
    if width in (390,1920,3840):page.screenshot(path=str(output/f'entreprise-{width}.png'))
    close_form();ok(f'Entreprise : {width} x {height}, {cols} colonne(s), sans débordement horizontal')
   for width,height,cols in [(390,844,1),(1920,1080,4),(3840,2160,6)]:
    page.set_viewport_size({'width':width,'height':height})
    for kind in ['person','offer','app','event','task','doc','campaign']:
     f=open_form(kind);assert f.locator('.entity-form-grid').evaluate("e=>getComputedStyle(e).gridTemplateColumns.split(' ').length")==cols
     assert f.locator('.entity-form-grid').evaluate('e=>e.scrollWidth<=e.clientWidth+1'),(kind,width)
     close_form();ok(f'Formulaire {kind} : {width} x {height}, {cols} colonne(s), sans débordement')
   page.set_viewport_size({'width':1920,'height':1080})
   f=open_form('company');f.locator('input[name=name]').fill('Entreprise fictive v011');f.locator('input[name=city]').fill('Marseille');f.locator('button[type=submit]').click()
   w=page.locator('.window[data-kind=company]');expect(w).to_be_visible();assert any(x['name']=='Entreprise fictive v011' for x in c.req('snapshot')['companies']);ok('Création entreprise via API réelle')
   co=next(x for x in c.req('snapshot')['companies'] if x['name']=='Entreprise fictive v011');w.locator('[data-a="form:company:'+co['id']+'"]').click();f=page.locator('#edit-form');expect(f.locator('input[name=name]')).to_have_value('Entreprise fictive v011');f.locator('input[name=city]').fill('Nice');f.locator('textarea[name=notes]').fill('Note fictive de recette');f.locator('button[type=submit]').click();expect(w).to_be_visible();assert c.req('companies/'+co['id'])['city']=='Nice';assert c.req('companies/'+co['id'])['notes']=='Note fictive de recette';ok('Édition, préremplissage, note riche et enregistrement réel')
   head=page.locator('.topbar [data-a="module:companies"]');expect(head).to_have_attribute('data-window-state','front')
   overview=page.locator('.topbar [data-a=overview]');expect(overview).to_have_attribute('data-open-count','1')
   wid=w.get_attribute('data-win');w.locator('[data-a^="min:"]').click();expect(w).to_have_count(0);expect(head).to_have_attribute('data-window-state','minimized');overview.click();card=page.locator('.overview [data-a="focus:'+wid+'"]');expect(card).to_be_visible();card.click();expect(w).to_be_visible();expect(head).to_have_attribute('data-window-state','front');ok('Indicateurs ouverture, réduction et restauration individuelle')
   def drag_to(x,y):
    bar=w.locator('.winbar');r=bar.bounding_box();x0=r['x']+min(90,r['width']/3);y0=r['y']+r['height']/2
    page.mouse.move(x0,y0);page.mouse.down();page.mouse.move(x,y,steps=12);page.mouse.up();page.wait_for_timeout(120)
   ws=page.locator('#workspace').bounding_box();layer=page.locator('#layer').bounding_box();assert all(abs(ws[k]-layer[k])<1 for k in ('x','y','width','height'))
   drag_to(1,ws['y']+1);r=w.bounding_box();assert abs(r['x']-ws['x'])<=1 and abs(r['y']-ws['y'])<=1,(r,ws)
   drag_to(1919,1079);r=w.bounding_box();assert abs(r['x']+r['width']-(ws['x']+ws['width']))<=1 and abs(r['y']+r['height']-(ws['y']+ws['height']))<=1,(r,ws)
   ok('Déplacement à zéro pixel des quatre bords')
   drag_to(1,ws['y']+1);r=w.bounding_box();handle=w.locator('.resize-handle').bounding_box();page.mouse.move(handle['x']+handle['width']/2,handle['y']+handle['height']/2);page.mouse.down();page.mouse.move(1919,1079,steps=12);page.mouse.up();page.wait_for_timeout(150)
   r=w.bounding_box();assert abs(r['x']+r['width']-(ws['x']+ws['width']))<=1 and abs(r['y']+r['height']-(ws['y']+ws['height']))<=1,(r,ws)
   w.locator('[data-a^="max:"]').click();r=w.bounding_box();assert all(abs(r[k]-ws[k])<1 for k in ('x','y','width','height'));w.locator('[data-a^="max:"]').click();ok('Redimensionnement et maximisation sur la surface utile')
   overview.click();card=page.locator('.overview [data-a="focus:'+wid+'"]');card.click(button='right');expect(page.locator('.context-menu')).to_be_visible();page.locator('.context-menu [data-a^="min:"]').click();expect(w).to_have_count(0);overview.click();card.click();expect(w).to_be_visible();ok('Menu contextuel de fenêtre conservé dans la vue d’ensemble')
   page.locator('.topbar [data-a=orbit]').click();expect(page.locator('.orbital')).to_be_visible();page.keyboard.press('Escape');ok('Orbital accessible depuis la barre supérieure')
   page.wait_for_timeout(1200);prefs=c.req('preferences');assert any(x['id']==wid for x in prefs['desktop']['spaces'][0]['windows']);ok('Composition du Bureau conservée côté serveur')
   page.screenshot(path=str(output/'fenetre-1080p.png'));assert not errs,errs;br.close()
 finally:stop(p)
