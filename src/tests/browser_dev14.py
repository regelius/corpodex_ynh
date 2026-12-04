"""Chronos complete interaction paths against real API through controlled bridge."""
from pathlib import Path
from playwright.sync_api import sync_playwright,expect
import json,tempfile,urllib.request,urllib.error,datetime,io,zipfile,xml.etree.ElementTree as ET
from dev2_api import Client,start,stop,ok
base=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory(prefix='cdx-chronos-dev14-') as td:
 p=start(Path(td),18960)
 try:
  c=Client(18960);c.login();co=c.req('companies','POST',{'name':'Société Alpha','country':'France'});other=c.req('companies','POST',{'name':'Société Beta','country':'France'});ct=c.req('contacts','POST',{'last':'Contact Alpha','companies':[co['id']]});dates=['2025-01-01','2025-04-01','2025-12-01'];rows=[]
  for i,t in enumerate(dates):rows.append(c.req('events','POST',{'title':f'Entretien Alpha {i}','type':'Entretien','company':co['id'],'contacts':[ct['id']],'date':t,'notes':'**Compte rendu**'}))
  beta=c.req('events','POST',{'title':'Exclu Beta','type':'Appel','company':other['id'],'date':'2025-04-10'})
  dense=[c.req('events','POST',{'title':f'Groupe {i:02}','type':'Appel','company':co['id'],'contacts':[ct['id']],'date':'2025-06-15','time':'12:00'}) for i in range(45)]
  c.req('preferences','PATCH',{**c.req('preferences'),'animations':False,'weekStart':'0'})
  exports=[]
  def bridge(source,path,method,body):
   assert path.startswith('api/v1/') and method in ('GET','POST','PATCH','DELETE');data=body.encode() if isinstance(body,str) else None;h={'Origin':c.base,'X-CSRF-Token':c.csrf}
   if data is not None:h['Content-Type']='application/json'
   req=urllib.request.Request(c.base+'/'+path,data=data,headers=h,method=method)
   try:
    with c.op.open(req,timeout=20) as r:
     raw=r.read()
     if path=='api/v1/reports/chronos':exports.append((json.loads(body),raw));return {'status':r.status,'body':None,'binary':list(raw)}
     return {'status':r.status,'body':json.loads(raw)}
   except urllib.error.HTTPError as ex:return {'status':ex.code,'body':json.loads(ex.read())}
  with sync_playwright() as pw:
   br=pw.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox']);page=br.new_page(viewport={'width':1440,'height':920});errs=[];page.set_default_timeout(12000);page.on('pageerror',lambda e:errs.append(str(e)));page.on('dialog',lambda d:d.accept());page.expose_binding('cdxRequest',bridge)
   page.set_content('<html><head><style>'+(base/'web/style.css').read_text()+'</style></head><body><main class="shell dark mode-3" id="shell"></main></body></html>');page.add_script_tag(content="""window.EventSource=class{addEventListener(){} close(){}};window.fetch=async(u,o={})=>{let r=await window.cdxRequest(u,o.method||'GET',o.body||null);return {ok:r.status>=200&&r.status<300,status:r.status,json:async()=>r.body,blob:async()=>new Blob([new Uint8Array(r.binary||[])])}};""");page.add_script_tag(content=(base/'web/app.js').read_text());page.locator('.topbar').wait_for(timeout=10000)
   page.keyboard.press('Control+k');page.locator('#global-search').fill('>chrono');page.locator('#search-results [data-a="module:timeline"]').click();w=page.locator('.window[data-kind=timeline]').last;wid=w.get_attribute('data-win');assert w.locator('.time-card').count()==49
   # D47/D51: custom criteria, exact membership and independent contexts.
   w.locator('[data-a^="chrono-selection:"]').click();d=page.locator('#lab-dialog');d.locator('select[name=chronoCompanies]').select_option([co['id']]);d.locator('select[name=chronoContacts]').select_option([ct['id']]);d.locator('button[type=submit]').click();d.wait_for(state='detached');assert w.locator('.time-card').count()==48 and w.get_by_text('Exclu Beta',exact=True).count()==0;ok('Custom selection combines entity families, independent of global records')
   # D52 single click preview, double click opens record, context-specific orbital menu.
   card=w.locator('[data-chrono-event="'+rows[0]['id']+'"]');card.click();expect(w.locator('.chrono-preview')).to_be_visible();expect(w.locator('.chrono-preview')).to_contain_text('Compte rendu');w.locator('[data-chrono-close]').click();expect(w.locator('.chrono-preview')).to_be_hidden();card.dblclick();ew=page.locator('.window[data-kind=event]').last;expect(ew.locator('h1')).to_have_text(rows[0]['title']);ew.locator('[data-a^="close:"]').click();card.click(button='right');expect(page.locator('.orbital')).to_be_visible();assert page.locator('.orbital [data-a="form:event:'+rows[0]['id']+'"]').count()==1;page.locator('.orbital [data-a="orbit-back"]').click();page.locator('[data-a="orbit-close"]').last.click();ok('Click preview, double-click record and event-specific orbital context')
   # D48 same result set in all modes; dense grouping preserves all counts.
   w.locator('[data-a$=":chrono:horizontal"]').click();rail=w.locator('.chronoscroll');assert sum(map(int,rail.locator('[data-chrono-count]').evaluate_all('(xs)=>xs.map(x=>x.dataset.chronoCount)')))==48
   w.locator('[data-a$=":chrono:lanes"]').click();assert w.locator('.chronolane').count()==1;assert sum(map(int,w.locator('[data-chrono-count]').evaluate_all('(xs)=>xs.map(x=>x.dataset.chronoCount)')))==48
   w.locator('[data-a$=":chrono:horizontal"]').click();group=w.locator('[data-chrono-count="45"]');group.click();d=page.locator('#lab-dialog');assert d.locator('[data-group-event]').count()==40;d.locator('[data-group-next]').click();assert d.locator('[data-group-event]').count()==5;d.locator('[data-group-zoom]').click();expect(w.locator('input[data-chrono-field$=chronoFrom]')).to_have_value('2025-06-15');expect(w.locator('input[data-chrono-field$=chronoTo]')).to_have_value('2025-06-15');ok('Vertical/horizontal/comparison retain exact membership, 45-event group paginated and fitted')
   # D49 zoom cursor uses the actual content rail rather than clipped viewport.
   w.locator('select[data-chrono-field$=chronoScale]').select_option('all');r=w.locator('.chronoscale');r.scroll_into_view_if_needed();rect=r.bounding_box();oldlo=int(rail.get_attribute('data-chrono-min'));oldhi=int(rail.get_attribute('data-chrono-max'));f=.68;x=rect['x']+rect['width']*(.04+.92*f);y=rect['y']+rect['height']/2
   page.mouse.move(x,y);page.mouse.wheel(0,-400);page.wait_for_timeout(250);lo=int(rail.get_attribute('data-chrono-min'));hi=int(rail.get_attribute('data-chrono-max'));assert hi-lo<oldhi-oldlo and abs((lo+(hi-lo)*f)-(oldlo+(oldhi-oldlo)*f))<=86400000,(lo,hi,oldlo,oldhi);ok('Cursor-centred zoom preserves anchor within one date unit')
   # Drag actual background shifts period, not event dates; choose a wide-enough interval.
   r=w.locator('.chronoscale');r.scroll_into_view_if_needed();rect=r.bounding_box();x=rect['x']+rect['width']*.45;y=rect['y']+rect['height']/2;page.mouse.move(x,y);page.mouse.down();page.mouse.move(x+90,y,steps=8);page.mouse.up();page.wait_for_timeout(350);newlo=int(rail.get_attribute('data-chrono-min'));newhi=int(rail.get_attribute('data-chrono-max'));assert newlo<lo and newhi-newlo==hi-lo;assert c.req('events/'+rows[0]['id'])==rows[0];ok('Background panning keeps interval length and never edits events')
   # D53 click and drag density navigator; selected interval remains synchronized.
   mini=w.locator('[data-chrono-mini]');mini.scroll_into_view_if_needed();first=mini.locator('button').nth(1);last=mini.locator('button').nth(3);from_=first.get_attribute('data-mini-from');to_=last.get_attribute('data-mini-to');r1=first.bounding_box();r2=last.bounding_box();page.mouse.move(r1['x']+r1['width']/2,r1['y']+r1['height']/2);page.mouse.down();page.mouse.move(r2['x']+r2['width']/2,r2['y']+r2['height']/2,steps=10);page.mouse.up();page.wait_for_timeout(400);expect(w.locator('input[data-chrono-field$=chronoFrom]')).to_have_value(from_);expect(w.locator('input[data-chrono-field$=chronoTo]')).to_have_value(to_);assert mini.locator('button[aria-pressed=true]').count()==3
   w.locator('select[data-chrono-field$=chronoMini]').select_option('no');expect(mini).to_have_count(0);page.wait_for_timeout(900);serverwin=next(x for x in c.req('preferences')['desktop']['spaces'][0]['windows'] if x['id']==wid);assert serverwin['chronoMini']=='no' and serverwin['chronoFrom']==from_;ok('Mini-frise drag, synchronization, hide and server persistence')
   # D49 vertical scroll never modifies scale; week starts on Sunday.
   w.locator('[data-a$=":chrono:vertical"]').click();w.locator('select[data-chrono-field$=chronoScale]').select_option('all');w.locator('.time-card').first.scroll_into_view_if_needed();rect=w.locator('.time-card').first.bounding_box();page.mouse.move(rect['x']+30,rect['y']+20);page.mouse.wheel(0,800);page.wait_for_timeout(250);assert w.locator('input[data-chrono-field$=chronoFrom]').input_value()=='';w.locator('select[data-chrono-field$=chronoScale]').select_option('week');w.locator('input[data-chrono-field$=chronoAnchor]').fill('2025-06-18');w.locator('input[data-chrono-field$=chronoAnchor]').dispatch_event('change');expect(w.locator('input[data-chrono-field$=chronoFrom]')).to_have_value('2025-06-15');ok('Vertical scroll is native; weekly navigation follows first day of week')
   # D55 export selection via real API, includes custom filter metadata and exact revisions.
   w.locator('[data-a$=":chrono-export:'+wid+':xlsx"]').count() # selector checked below
   w.locator('[data-a^="chrono-export:"][data-a$=":xlsx"]').click();page.wait_for_timeout(1000);assert exports;req,data=exports[-1];assert len(req['events'])==45 and {x['id'] for x in req['events']}=={e['id'] for e in dense};ctx=json.loads(req['context']);assert ctx['chronoCompanies']==[co['id']] and ctx['chronoContacts']==[ct['id']];assert zipfile.is_zipfile(io.BytesIO(data));ok('Export uses exact filtered revisions and records every criterion')
   page.screenshot(path=str(base/'docs/evidence/dev14/chronos.png'));assert not errs,errs;br.close()
 finally:stop(p)
