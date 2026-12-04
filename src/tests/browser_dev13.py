"""Component/browser integration with actual API via the preexisting local test
bridge. Not an end-to-end TLS browser test; browser_https.py is separate.
"""
from pathlib import Path
from playwright.sync_api import sync_playwright,expect
import json,tempfile,urllib.request,urllib.error,base64
from dev2_api import Client,start,stop,ok
from office_fixtures import word,workbook,slides
base=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory(prefix='cdx-ui13-') as td:
 root=Path(td);p=start(root,18953)
 try:
  c=Client(18953);c.login();co=c.req('companies','POST',{'name':'Dense Company','country':'France','notes':'Ancien'});people=[]
  for i in range(172):people.append(c.req('contacts','POST',{'last':f'Contact {i:03d}','companies':[co['id']]}))
  # Authenticated original upload fixture; the browser renders actual server previews.
  docs=[]
  for n,b in [('CV-Test.docx',word()),('Budget-Test.xlsx',workbook()),('Slides-Test.pptx',slides())]:
   d=c.req('docs','POST',{'name':n,'kind':'CV','company':co['id']});c.req('docs/'+d['id']+'/file','POST',b,{'X-Filename':n,'X-Revision':str(d['rev'])});docs.append(c.req('docs/'+d['id']))
  def bridge(source,path,method,body):
   assert path.startswith('api/v1/') and method in ('GET','POST','PATCH','DELETE');data=body.encode() if isinstance(body,str) else None;h={'Origin':c.base,'X-CSRF-Token':c.csrf}
   if data is not None:h['Content-Type']='application/json'
   req=urllib.request.Request(c.base+'/'+path,data=data,headers=h,method=method)
   try:
    with c.op.open(req,timeout=20) as r:return {'status':r.status,'body':json.loads(r.read())}
   except urllib.error.HTTPError as ex:return {'status':ex.code,'body':json.loads(ex.read())}
  with sync_playwright() as pw:
   br=pw.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox']);page=br.new_page(viewport={'width':1440,'height':920});errs=[];page.set_default_timeout(12000);page.on('pageerror',lambda e:errs.append(str(e)));page.on('dialog',lambda d:d.accept());page.expose_binding('cdxRequest',bridge)
   page.set_content('<html><head><style>'+(base/'web/style.css').read_text()+'</style></head><body><main class="shell dark mode-3" id="shell"></main></body></html>');page.add_script_tag(content="""window.EventSource=class{addEventListener(){} close(){}};window.fetch=async(u,o={})=>{let r=await window.cdxRequest(u,o.method||'GET',o.body||null);return {ok:r.status>=200&&r.status<300,status:r.status,json:async()=>r.body}};""");page.add_script_tag(content=(base/'web/app.js').read_text());page.locator('.topbar').wait_for(timeout=10000)
   def module(name,query):
    page.keyboard.press('Control+k');page.locator('#global-search').fill('>'+query);page.locator('#search-results [data-a="module:'+name+'"]').click();return page.locator('.window[data-kind='+name+']').last
   def opensearch(kind,query,id):
    page.keyboard.press('Control+k');page.locator('#global-search').fill(query);page.locator('#search-results [data-a="open:'+kind+':'+id+'"]').first.click();return page.locator('.window[data-kind='+kind+']').last
   w=opensearch('company',co['name'],co['id']);w.locator('[data-a="form:company:'+co['id']+'"]').first.click();f=page.locator('#edit-form');f.locator('[data-draft-message]').wait_for();r=f.locator('.rich-editor:has(textarea[name=notes])');t=r.locator('textarea');t.fill('Texte');t.press('Control+a');r.locator('[data-rich=bold]').click();expect(t).to_have_value('**Texte**');r.locator('[data-rich=undo]').click();expect(t).to_have_value('Texte');r.locator('[data-rich=redo]').click();expect(t).to_have_value('**Texte**');t.press('End');t.press_sequentially(' plus');r.locator('[data-rich=undo]').click();assert t.input_value()!='Texte';r.locator('[data-rich=redo]').click();assert t.input_value().endswith(' plus');ok('Undo/redo includes toolbar formatting and ordinary typing')
   note='**Gras *italique* et __souligné__**\n\n*Italique **gras imbriqué** fin*\n\n| A | B |\n| --- | --- |\n| x\\|y | ligne\\nsuite |\n\n<img src=x onerror=alert(1)>'
   t.fill(note);r.locator('[data-rich=preview]').click();preview=r.locator('.rich-preview');assert preview.locator('b em').text_content()=='italique' and preview.locator('b u').text_content()=='souligné';assert preview.locator('em b').text_content()=='gras imbriqué';assert preview.locator('td').first.text_content()=='x|y';assert preview.locator('td').last.locator('br').count()==1;assert preview.locator('img').count()==0
   r.locator('[data-rich=visual]').click();v=r.locator('.rich-visual');assert v.locator('b em').text_content()=='italique';r.locator('[data-rich=visual]').click();expect(t).to_have_value(note);r.locator('[data-rich=visual]').click();v.locator('p').last.click();page.keyboard.press('End');page.keyboard.type(' | fin');r.locator('[data-rich=visual]').click();after=t.input_value();assert 'x\\|y' in after and '**Gras *italique* et __souligné__**' in after and 'fin' in after, repr(after);f.locator('button[type=submit]').click();f.wait_for(state='detached');assert c.req('companies/'+co['id'])['notes']==after;ok('Nested formatting and table literal survive visual edit and persisted source; HTML inert')
   for idx,doc in enumerate(docs):
    w=opensearch('doc',doc['name'],doc['id']);w.locator('[data-a^="preview-file:"]').first.click();d=page.locator('#lab-dialog');d.locator('[data-office-content]').wait_for(timeout=20000)
    if idx==0:assert d.locator('.office-page h1 em b,.office-page h1 b em').text_content()=='Résumé professionnel';assert d.locator('.office-table td').nth(1).text_content()=='7 ans';assert d.locator('.office-page img').count()==0
    if idx==1:assert d.locator('[data-office-section] option').all_inner_texts()==['Synthèse','Détail'];assert d.locator('.office-table td').nth(1).text_content()=='';assert d.locator('.office-formula').count()==1;d.locator('[data-office-section]').select_option('1');assert d.locator('.office-table td').nth(1).text_content()=='Détail local'
    if idx==2:assert d.locator('.office-page').text_content()=='Première';d.locator('[data-office-section]').select_option('1');assert d.locator('.office-page').text_content()=='Deuxième'
    page.screenshot(path=str(base/'docs/evidence/dev13'/('office-'+str(idx)+'.png')));d.locator('.lab-close').click()
   ok('Three structured Office previews in Chromium, named sheets and slide ordering; no active markup')
   w=opensearch('company',co['name'],co['id']);w.locator('[data-a="open:relations:'+co['id']+'"]').first.click();g=page.locator('.window[data-kind=relations]').last;box=g.locator('.graphbox');assert box.get_attribute('data-total')=='173' and box.get_attribute('data-shown')=='160' and box.get_attribute('data-pages')=='2';assert box.locator('[data-node="'+co['id']+'"]').count()==1;g.locator('[data-a^="graph-page:"]').last.click();assert box.get_attribute('data-page')=='2' and box.get_attribute('data-shown')=='14';assert box.locator('[data-node="'+co['id']+'"]').count()==1 and box.locator('[data-node="'+people[-1]['id']+'"]').count()==1;ok('Dense graph: 173 nodes accessible over two bounded pages with retained anchor')
   # Select anchor, inspect links to previous page and jump directly to a node.
   box.locator('[data-node="'+co['id']+'"]').click();g.locator('.graph-link-list').wait_for();assert g.locator('.graph-link-list').get_by_text('Hors page',exact=False).count()>0;jump=g.locator('.graph-link-list .row').filter(has_text='Hors page').locator('[data-a^="graph-jump:"]').first;target=jump.get_attribute('data-a').split(':')[-1];jump.click();expect(box).to_have_attribute('data-page','1');assert box.locator('[data-node="'+target+'"]').count()==1;ok('All incident links remain inspectable and navigable across pages')
   w=module('statistics','statistiques');w.locator('[data-stat-trend]').wait_for();w.locator('select[data-change^="statTrendKind:"]').select_option('contacts');trend=w.locator('[data-stat-trend]');expect(trend).to_contain_text('+172 · 172');trend.get_by_role('button',name='Cumul',exact=True).click();d=page.locator('#lab-dialog');assert d.locator('[data-open-id]').count()==50;assert '172' in d.locator('[data-stat-sources] p').text_content();d.locator('[data-stat-next]').click();assert d.locator('[data-open-id]').count()==50;d.locator('.lab-close').click();ok('Cumulative statistics and paginated exact source drilldown for 172 contacts')
   page.wait_for_timeout(900);assert not errs,errs;br.close()
 finally:stop(p)
