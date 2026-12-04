"""Chromium with a controlled HTTP bridge to actual backend; no real user data."""
import json, tempfile,pathlib,urllib.request,urllib.error,ast,os
from playwright.sync_api import sync_playwright
from dev2_api import Client,start,stop,ok
from dev4_documents import upload
base=pathlib.Path(__file__).resolve().parents[1]
# Non-root service fixture with PDF namespaces. Use only its declared functions.
f=pathlib.Path(__file__).with_name('dev8_pdf.py');mod=ast.parse(f.read_text());mod.body=[x for x in mod.body if not isinstance(x,ast.With)];ns={'__file__':str(f)};exec(compile(mod,str(f),'exec'),ns)
with tempfile.TemporaryDirectory(prefix='cdx-dev11-ui-') as td:
 root=pathlib.Path(td);root.chmod(0o755);data=root/'data';data.mkdir();p=ns['serve'](data,18915,True)
 try:
  c=Client(18915);c.login();co=c.req('companies','POST',{'name':'Documents','country':'France'});app=c.req('apps','POST',{'title':'Candidature test','company':co['id'],'type':'Spontanée','status':'Brouillon'});docs=[]
  for i in range(26):docs.append(c.req('docs','POST',{'name':f'A {i:02}','kind':'Alpha'}))
  d=c.req('docs','POST',{'name':'Z PDF test','kind':'Zeta'});upload(c,d,'test.pdf',ns['fixture_pdf']());c.req('preferences','PATCH',{**c.req('preferences'),'language':'en','moduleDefaults':{'docs':{'view':'tree'}}})
  def bridge(source,path,method,body):
   assert path.startswith('api/v1/') and method in ('GET','POST','PATCH','DELETE');data=body.encode() if isinstance(body,str) else None;h={'Origin':c.base,'X-CSRF-Token':c.csrf}
   if data is not None:h['Content-Type']='application/json'
   req=urllib.request.Request(c.base+'/'+path,data=data,headers=h,method=method)
   try:
    with c.op.open(req,timeout=30) as r:return {'status':r.status,'body':json.loads(r.read())}
   except urllib.error.HTTPError as ex:return {'status':ex.code,'body':json.loads(ex.read())}
  css=(base/'web/style.css').read_text();js=(base/'web/app.js').read_text()
  with sync_playwright() as pw:
   br=pw.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox']);page=br.new_page(viewport={'width':1440,'height':920});errs=[];page.set_default_timeout(12000);page.on('pageerror',lambda e:errs.append(str(e)));page.on('dialog',lambda d:d.accept());page.expose_binding('cdxRequest',bridge)
   # Route only fixture PDF image paths to bytes from the same real API.
   def route_image(route):
    url=route.request.url;prefix='https://corpodex.invalid/api/v1/'
    if not url.startswith(prefix) or '/pdf-page?' not in url:route.abort();return
    try:route.fulfill(status=200,content_type='image/png',body=c.req(url[len(prefix):],raw=True))
    except AssertionError:route.fulfill(status=422,body='unavailable')
   page.route('https://corpodex.invalid/**',route_image)
   page.set_content('<html><head><base href="https://corpodex.invalid/"><style>'+css+'</style></head><body><main class="shell dark mode-3" id="shell"></main></body></html>');page.add_script_tag(content="""window.EventSource=class{addEventListener(){} close(){}};window.fetch=async(u,o={})=>{if(u==='api/v1/preferences'&&o.method==='PATCH'&&window.delayPrefs){await new Promise(r=>setTimeout(r,700))};let r=await window.cdxRequest(u,o.method||'GET',o.body||null);return {ok:r.status>=200&&r.status<300,status:r.status,json:async()=>r.body}};""");page.add_script_tag(content=js);page.locator('.topbar').wait_for(timeout=10000)
   assert page.locator('html').get_attribute('lang')=='en';page.locator('.topbar [data-a="module:companies"]').click();w=page.locator('.window[data-kind=companies]').last;assert w.locator('.section-head h2').inner_text()=='Companies';assert w.get_by_text('Documents',exact=True).count()>0;ok('English navigation; personal company name is unchanged')
   page.keyboard.press('Control+k');page.locator('#global-search').fill('>documents');page.locator('#search-results [data-a="module:docs"]').click();w=page.locator('.window[data-kind=docs]').last
   assert w.locator('.doc-category summary').count()==2;assert any('Zeta · 1' in x for x in w.locator('.doc-category summary').all_inner_texts());w.locator('.doc-category').filter(has_text='Zeta').locator('summary').click();w.locator('.doc-category').filter(has_text='Zeta').locator('[data-a^="directory-category:"]').click();page.wait_for_timeout(300);assert w.locator('.doc-category summary').count()==1 and w.get_by_text('Z PDF test',exact=True).count()>0;ok('Categories beyond first page visible and selectable without rendering all documents')
   w.locator('[data-a="open:doc:'+d['id']+'"]').first.click();dw=page.locator('.window[data-kind=doc]').last;dw.locator('[data-a^="preview-file:"]').first.click();dialog=page.locator('#lab-dialog');img=dialog.locator('.pdf-sheet');img.wait_for(state='visible',timeout=20000);assert img.evaluate('(x)=>x.naturalWidth')>0;dialog.locator('[data-pdf-zoom]').select_option('150');assert img.evaluate('(x)=>x.style.width')=='150%';page.screenshot(path=str(base/'docs/evidence/dev11/pdf-viewer.png'));dialog.locator('[data-pdf-next]').click();dialog.locator('[data-pdf-status]').get_by_text('Page unavailable',exact=False).wait_for(timeout=20000);dialog.locator('[data-pdf-prev]').click();img.wait_for(state='visible',timeout=20000);dialog.locator('.lab-close').click();ok('PDF viewer real page bytes, zoom, invalid page fallback and previous page')
   page.locator('.topbar [data-a="module:settings"]').click();w=page.locator('.window[data-kind=settings]').last;w.locator('[data-a="workspace-tab:appearance"]').click();page.evaluate('window.delayPrefs=true');w.locator('select[data-pref=themeMode]').select_option('light');page.wait_for_timeout(530);w.locator('select[data-pref=density]').select_option('compact');page.wait_for_timeout(2200);pref=c.req('preferences');assert pref['themeMode']=='light' and pref['density']=='compact',pref;ok('Two rapid edits survive a delayed in-flight profile save')
   assert not errs,errs;br.close()
 finally:stop(p)
