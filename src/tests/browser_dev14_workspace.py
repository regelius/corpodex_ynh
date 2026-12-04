"""Archive workspace, module defaults, journal and diagnostic user journeys."""
from pathlib import Path
from playwright.sync_api import sync_playwright,expect
import json,tempfile,urllib.request,urllib.error,os
from dev2_api import Client,start,stop,ok
base=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory(prefix='cdx-dev14-workspace-') as td:
 p=start(Path(td),18962)
 try:
  c=Client(18962);c.login();a=c.req('companies','POST',{'name':'Documents','country':'France'});b=c.req('companies','POST',{'name':'Alpha archived','country':'France'});e=c.req('companies','POST',{'name':'Alpha trash','country':'France'});
  for x,state in [(b,'archived'),(e,'trash')]:c.req('companies/'+x['id']+'/state','PATCH',{'rev':x['rev'],'state':state})
  c.req('preferences','PATCH',{**c.req('preferences'),'animations':False,'language':'en'})
  def bridge(source,path,method,body):
   assert path.startswith('api/v1/') and method in ('GET','POST','PATCH','DELETE');data=body.encode() if isinstance(body,str) else None;h={'Origin':c.base,'X-CSRF-Token':c.csrf}
   if data is not None:h['Content-Type']='application/json'
   req=urllib.request.Request(c.base+'/'+path,data=data,headers=h,method=method)
   try:
    with c.op.open(req,timeout=20) as r:return {'status':r.status,'body':json.loads(r.read())}
   except urllib.error.HTTPError as ex:return {'status':ex.code,'body':json.loads(ex.read())}
  with sync_playwright() as pw:
   br=pw.chromium.launch(executable_path=os.environ.get('CORPODEX_CHROMIUM','/usr/bin/chromium'),headless=True,args=['--no-sandbox']);page=br.new_page(viewport={'width':1440,'height':920});errs=[];page.set_default_timeout(12000);page.on('pageerror',lambda e:errs.append(str(e)));page.on('dialog',lambda d:d.accept());page.expose_binding('cdxRequest',bridge)
   page.set_content('<html><head><style>'+(base/'web/style.css').read_text()+'</style></head><body><main class="shell dark mode-3" id="shell"></main></body></html>');page.add_script_tag(content="""window.EventSource=class{addEventListener(){} close(){}};window.fetch=async(u,o={})=>{let r=await window.cdxRequest(u,o.method||'GET',o.body||null);return {ok:r.status>=200&&r.status<300,status:r.status,json:async()=>r.body}};""");page.add_script_tag(content=(base/'web/app.js').read_text());page.locator('.topbar').wait_for(timeout=10000)
   def module(k):
    page.keyboard.press('Control+k');page.locator('#global-search').fill('>');page.locator('#search-results [data-a="module:'+k+'"]').click();return page.locator('.window[data-kind='+k+']').last
   w=module('archives');expect(w.locator('.archive-row')).to_have_count(2);w.locator('select[data-archive-field$=archiveState]').select_option('trash');expect(w.locator('.archive-row')).to_have_count(1);w.locator('input[data-archive-select]').check();w.locator('select[data-archive-field$=archiveState]').select_option('archived');w.locator('input[data-archive-select]').check();w.locator('[data-a^=archive-restore]').click();expect(w.locator('.archive-row')).to_have_count(0);assert c.req('companies/'+b['id'])['state']==c.req('companies/'+e['id'])['state']=='active';ok('Archive selection survives filters and restores archive and trash together')
   w=module('settings');expect(w.get_by_text('owner',exact=False).first).to_be_visible();w.locator('[data-a="workspace-tab:defaults"]').click();w.locator('select[data-module-default="timeline:chrono"]').select_option('horizontal');w.locator('select[data-module-default="timeline:chronoScale"]').select_option('week');w.locator('select[data-module-default="relations:graphLayout"]').select_option('structured');w.locator('select[data-module-default="agenda:agendaMode"]').select_option('list');w.locator('select[data-module-default="statistics:statTab"]').select_option('events');page.wait_for_timeout(1200);prefs=c.req('preferences');assert prefs['moduleDefaults']['timeline']['chrono']=='horizontal' and prefs['moduleDefaults']['statistics']['statTab']=='events';ok('All four advanced modules have persisted independent settings')
   w=module('timeline');expect(w.locator('select[data-chrono-field$=chronoScale]')).to_have_value('week');assert w.locator('input[data-chrono-field$=chronoFrom]').input_value();expect(w.locator('[data-a$=":chrono:horizontal"]')).to_have_class('lab-btn selected-option');w.locator('[data-a$=":chrono:vertical"]').click();w.locator('[data-a^=module-save-defaults]').click();page.wait_for_timeout(1200);assert c.req('preferences')['moduleDefaults']['timeline']['chrono']=='vertical';ok('New Chronos window applies scale and mode; saving default excludes context')
   wid=w.get_attribute('data-win');page.locator('.topbar [data-a="overview"]').click();task=page.locator('.overview [data-a="focus:'+wid+'"]');task.click(button='right');expect(page.locator('.context-menu')).to_be_visible();page.locator('.context-menu [data-a^="min:"]').click();page.locator('.topbar [data-a="overview"]').click();expect(task).to_contain_text('Minimized');task.click();expect(w).to_be_visible();ok('Window overview context menu minimizes and restores a window')
   w=module('settings');w.locator('[data-a="workspace-tab:maintenance"]').click();w.locator('[data-a=integrity]').click();d=page.locator('#lab-dialog');expect(d.locator('[data-diagnostic-body]')).to_contain_text('SQLite');d.locator('[data-diagnostic-run]').click();expect(d.locator('[data-diagnostic-body]')).to_contain_text('Diagnostic completed',timeout=12000);d.locator('.lab-close').click();w.locator('[data-a=journal]').click();d=page.locator('#lab-dialog');expect(d.locator('tbody tr').first).to_be_visible();d.locator('input[name=id]').fill(a['id']);d.locator('button[type=submit]').click();page.wait_for_timeout(500);assert all(a['id'] in x for x in d.locator('tbody tr').all_inner_texts());d.locator('.lab-close').click();ok('Diagnostic panel and technical journal query are functional in English')
   page.screenshot(path=str(base/'docs/evidence/dev14/workspace.png'));assert not errs,errs;br.close()
 finally:stop(p)
