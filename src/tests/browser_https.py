"""Real browser through packaged Nginx config, TLS and inherited Unix socket.
No API bridge, no mocked EventSource, no injected application scripts. The
self-signed certificate is pinned for this isolated browser process only.
"""
import base64,hashlib,subprocess,pathlib,time,json
from playwright.sync_api import sync_playwright,expect
from target_nginx import check
from dev2_api import PASS,ok
from office_fixtures import word,workbook,slides
base=pathlib.Path(__file__).resolve().parents[1]

def exercise(origin,prefix,root):
 key=subprocess.check_output(['openssl','x509','-in',str(root/'cert.pem'),'-pubkey','-noout']);der=subprocess.check_output(['openssl','pkey','-pubin','-outform','DER'],input=key);pin=base64.b64encode(hashlib.sha256(der).digest()).decode()
 start=origin+prefix+'/';api=start+'api/v1/'
 with sync_playwright() as pw:
  browser=pw.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox','--ignore-certificate-errors-spki-list='+pin]);contexts=[];errors=[];violations=[];external=[]
  def session(width=1440,height=920):
   ctx=browser.new_context(viewport={'width':width,'height':height},accept_downloads=True);contexts.append(ctx)
   ctx.add_init_script("window.cdxCsp=[];document.addEventListener('securitypolicyviolation',e=>window.cdxCsp.push(e.violatedDirective+': '+e.blockedURI))")
   page=ctx.new_page();page.set_default_timeout(16000);page.on('pageerror',lambda e:errors.append(str(e)));page.on('dialog',lambda d:d.accept());page.on('request',lambda r:external.append(r.url) if not r.url.startswith(start) and not r.url.startswith('data:') else None)
   page.goto(start,wait_until='domcontentloaded');page.locator('input[name=username]').fill('owner');page.locator('input[name=password]').fill(PASS);page.locator('#login button').click();page.locator('.topbar').wait_for(timeout=20000);return ctx,page
  def req(ctx,path,method='GET',data=None,expected=200):
   h={'Origin':origin};r=ctx.request.get(api+'session');assert r.ok,r.text();h['X-CSRF-Token']=r.json()['csrf'];r=ctx.request.fetch(api+path,method=method,headers=h,data=data);assert r.status==expected,(path,r.status,r.text()[:400]);return r.json()
  def module(page,name,query):
   page.keyboard.press('Control+k');page.locator('#global-search').fill('>'+query);page.locator('#search-results [data-a="module:'+name+'"]').click();return page.locator('.window[data-kind='+name+']').last
  def open_doc(page,name,id):
   page.keyboard.press('Control+k');page.locator('#global-search').fill(name);page.locator('#search-results [data-a="open:doc:'+id+'"]').first.click();w=page.locator('.window[data-kind=doc]').last;w.locator('[data-a^="preview-file:"]').first.click();d=page.locator('#lab-dialog');d.locator('[data-office-content]').wait_for(timeout=20000);return d
  try:
   ctx,page=session();cookies=ctx.cookies();cookie=next(x for x in cookies if x['name']=='corpodex_session');assert cookie['httpOnly'] and cookie['secure'] and cookie['sameSite']=='Strict' and cookie['path']==prefix+'/';assert page.evaluate("document.cookie.includes('corpodex_session')") is False;ok('Real Chromium '+(prefix or '/')+': login and secure HttpOnly cookie through actual TLS proxy')
   if not prefix:
    # Root route: basic real API and UI persistence (the subpath case below
    # exercises the full work flow). No synthetic page or mocked transport.
    w=module(page,'companies','entreprises');w.locator('[data-a="form:company"]').click();f=page.locator('#edit-form');f.locator('input[name=name]').fill('Racine Chromium');f.locator('button[type=submit]').click();f.wait_for(state='detached');assert any(x['name']=='Racine Chromium' for x in req(ctx,'snapshot')['companies']);page.reload();page.locator('.topbar').wait_for();assert any(x['name']=='Racine Chromium' for x in req(ctx,'snapshot')['companies']);ok('Real Chromium /: record creation and authenticated reload')
   else:
    w=module(page,'companies','entreprises');w.locator('[data-a="form:company"]').click();f=page.locator('#edit-form');f.locator('input[name=name]').fill('Société Recette native');r=f.locator('.rich-editor:has(textarea[name=notes])');t=r.locator('textarea');t.fill('Texte');t.press('Control+a');r.locator('[data-rich=bold]').click();expect(t).to_have_value('**Texte**');r.locator('[data-rich=undo]').click();expect(t).to_have_value('Texte');r.locator('[data-rich=redo]').click();expect(t).to_have_value('**Texte**');t.press('End');t.press_sequentially(' plus');r.locator('[data-rich=undo]').click();assert t.input_value()!='Texte';r.locator('[data-rich=redo]').click();assert t.input_value().endswith(' plus');ok('Rich editor: formatting undo/redo and normal typing retained')
    note='**Gras *italique* et __souligné__**\n\n| A | B |\n| --- | --- |\n| x\\|y | ligne\\nsuite |\n\n<img src=x onerror=alert(1)>'
    t.fill(note);r.locator('[data-rich=preview]').click();preview=r.locator('.rich-preview');assert preview.locator('b em').text_content()=='italique' and preview.locator('b u').text_content()=='souligné';assert preview.locator('td').first.text_content()=='x|y';assert preview.locator('td').last.locator('br').count()==1;assert preview.locator('img').count()==0
    r.locator('[data-rich=visual]').click();v=r.locator('.rich-visual');assert v.locator('b em').text_content()=='italique';r.locator('[data-rich=visual]').click();expect(t).to_have_value(note);f.locator('button[type=submit]').click();f.wait_for(state='detached');company=next(x for x in req(ctx,'snapshot')['companies'] if x['name']=='Société Recette native');assert company['notes']==note;ok('Nested formatting, escaped table cell, inert markup, visual round trip and saved record')
    # Create related entities by real authenticated HTTP. Then exercise the
    # actual search and contextual views through the browser.
    person=req(ctx,'contacts','POST',{'first':'Alice','last':'Recette','companies':[company['id']]});offer=req(ctx,'offers','POST',{'title':'Annonce Recette','company':company['id'],'text':'Description complète'});app=req(ctx,'apps','POST',{'title':'Candidature Recette','type':'Réponse à une annonce','status':'Envoyée','company':company['id'],'offer':offer['id'],'date':'2026-12-01'});event=req(ctx,'events','POST',{'title':'Entretien Recette','company':company['id'],'contacts':[person['id']],'offer':offer['id'],'app':app['id'],'type':'Entretien','date':'2026-12-01'});page.keyboard.press('Control+k');page.locator('#global-search').fill('Société Recette native');page.locator('#search-results [data-a="open:company:'+company['id']+'"]').first.click();w=page.locator('.window[data-kind=company]').last;assert w.get_by_text('Alice Recette',exact=False).count()>0 or w.get_by_text('Recette Alice',exact=False).count()>0;ok('Company, contact, posting, application and interaction linked through real HTTPS API and record UI')
    # Real browser multipart upload, no JS request adapter.
    w=module(page,'docs','documents');w.locator('[data-a^="batch-import:"]').click();d=page.locator('#lab-dialog');files=[('CV-Test.docx',word()),('Budget-Test.xlsx',workbook()),('Slides-Test.pptx',slides())];d.locator('input[name=files]').set_input_files([{'name':n,'mimeType':'application/octet-stream','buffer':b} for n,b in files]);d.locator('input[name=kind]').fill('CV');d.locator('select[name=company]').select_option(company['id']);d.locator('button[type=submit]').click();expect(d.locator('[data-batch-status="2"]')).to_have_text('OK',timeout=20000);assert all(d.locator('[data-batch-status="'+str(i)+'"]').inner_text()=='OK' for i in range(3));docs={x['filename']:x for x in req(ctx,'snapshot')['docs']};assert all(docs[n]['company']==company['id'] for n,b in files);d.locator('.lab-close').click();ok('Real browser multipart batch import with all three originals and company linkage')
    d=open_doc(page,docs['CV-Test.docx']['name'],docs['CV-Test.docx']['id']);assert d.locator('.office-page h1 b em').text_content()=='Résumé professionnel';assert d.locator('.office-table td').nth(1).text_content()=='7 ans';assert d.locator('.office-page img').count()==0;page.screenshot(path=str(base/'docs/evidence/dev13/office-word-https.png'));d.locator('.lab-close').click()
    d=open_doc(page,docs['Budget-Test.xlsx']['name'],docs['Budget-Test.xlsx']['id']);assert d.locator('[data-office-section] option').all_inner_texts()==['Synthèse','Détail'];assert d.locator('.office-table td').nth(1).text_content()=='';assert d.locator('.office-table td').nth(2).text_content().startswith('42');assert d.locator('.office-formula').count()==1;page.screenshot(path=str(base/'docs/evidence/dev13/office-excel-https.png'));d.locator('[data-office-section]').select_option('1');assert d.locator('.office-table td').nth(1).text_content()=='Détail local';d.locator('.lab-close').click()
    d=open_doc(page,docs['Slides-Test.pptx']['name'],docs['Slides-Test.pptx']['id']);assert d.locator('.office-page').text_content()=='Première';d.locator('[data-office-section]').select_option('1');assert d.locator('.office-page').text_content()=='Deuxième';
    with page.expect_download() as downloaded:d.locator('a.file-link').click()
    assert pathlib.Path(downloaded.value.path()).read_bytes()==files[2][1];d.locator('.lab-close').click();ok('All Office previews rendered by real browser; original download byte-identical')
    # A second browser has its own authentication cookie. Verify a visible
    # change arrives via real EventSource, without refresh or polling injection.
    ctx2,page2=session();w=module(page,'companies','entreprises');name='Société SSE reçue';req(ctx2,'companies','POST',{'name':name,'country':'France'});w.get_by_text(name,exact=True).first.wait_for(timeout=20000);ok('Real cross-session SSE: new company appears in open directory without page reload')
    # Profile state and layout sync: use second session only for read here;
    # viewport layout is tested separately without claiming mobile Safari.
    page.set_viewport_size({'width':390,'height':844});page.wait_for_timeout(500);page.locator('.topbar [data-a="module:settings"]').click();w=page.locator('.window[data-kind=settings]').last;w.locator('[data-a="workspace-tab:appearance"]').click();w.locator('select[data-pref=themeMode]').wait_for();page.screenshot(path=str(base/'docs/evidence/dev13/mobile-https.png'));assert page.evaluate('document.documentElement.scrollWidth <= window.innerWidth+2');ok('Responsive Chromium viewport, settings reachable through actual proxy');page.set_viewport_size({'width':1440,'height':920});page.wait_for_timeout(400)
    violations.extend(page2.evaluate('window.cdxCsp||[]'));ctx2.close()
   violations.extend(page.evaluate('window.cdxCsp||[]'));page.locator('.topbar [data-a="logout"]').click();page.locator('#login').wait_for();assert ctx.request.get(api+'snapshot').status==401;ok('Actual logout invalidates API session and returns login screen')
   assert not errors,errors;assert not violations,violations;assert not external,external;ok('No JavaScript error, CSP violation or external request in this browser scenario')
  except Exception:
   try:page.screenshot(path=str(base/'docs/evidence/dev13/browser-failure.png'));print('CSP',page.evaluate('window.cdxCsp||[]'),'page errors',errors,'external',external,flush=True)
   except Exception:pass
   raise
  finally:
   for ctx in contexts:
    try:ctx.close()
    except Exception:pass
   browser.close()

if __name__=='__main__':
 for prefix in ['', '/corpodex']:check(prefix,exercise)
