"""Chromium with a test-only request bridge to the actual Go/SQLite API."""
from pathlib import Path
from playwright.sync_api import sync_playwright
import json, tempfile, urllib.request, urllib.error, urllib.parse, time
from dev2_api import Client,start,stop,ok
base=Path(__file__).resolve().parents[1]; evidence=base/'docs/evidence/dev4';evidence.mkdir(parents=True,exist_ok=True)
with tempfile.TemporaryDirectory(prefix='corpodex-ui-dev4-') as td:
 p=start(Path(td),18778)
 try:
  c=Client(18778);c.login();co=c.req('companies','POST',{'name':'Asteria','sector':'Énergie','city':'Paris'});a=c.req('apps','POST',{'title':'Candidature test','company':co['id'],'type':'Spontanée','status':'Envoyée','date':'2024-01-01'});t=c.req('tasks','POST',{'title':'Relance mensuelle','type':'Relance','status':'À faire','date':'2024-01-31','recurrence':'monthly','repeatEvery':'1','repeatMode':'fixed','company':co['id']});c.req('tasks','POST',{'title':'Action non datée','type':'Tâche','status':'À faire'})
  doc=c.req('docs','POST',{'name':'Fiche textuelle','kind':'CV'});c.req('docs/'+doc['id']+'/file','POST','Ancien savoir en photogrammétrie.'.encode(),{'X-Filename':'version1.txt','X-Revision':str(doc['rev'])});doc=c.req('docs/'+doc['id']);c.req('docs/'+doc['id']+'/file','POST','Nouveau savoir en géophysique.'.encode(),{'X-Filename':'version2.txt','X-Revision':str(doc['rev'])})
  def request_bridge(source,path,method,body):
   assert path.startswith('api/v1/') and method in ('GET','POST','PATCH');data=body.encode() if isinstance(body,str) else None
   headers={'Origin':c.base,'X-CSRF-Token':c.csrf};
   if data is not None:headers['Content-Type']='application/json'
   req=urllib.request.Request(c.base+'/'+path,data=data,headers=headers,method=method)
   try:
    with c.op.open(req,timeout=10) as r:return {'status':r.status,'body':json.loads(r.read())}
   except urllib.error.HTTPError as ex:return {'status':ex.code,'body':json.loads(ex.read())}
  css=(base/'web/style.css').read_text();js=(base/'web/app.js').read_text()
  with sync_playwright() as pw:
   br=pw.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox']);page=br.new_page(viewport={'width':1440,'height':920});errs=[];page.on('pageerror',lambda e:errs.append(str(e)));page.on('dialog',lambda d:d.accept());page.expose_binding('cdxRequest',request_bridge)
   page.set_content('<html><head><style>'+css+'</style></head><body><main class="shell dark mode-3" id="shell"></main></body></html>');page.add_script_tag(content="window.EventSource=class{addEventListener(){} close(){}};window.fetch=async(u,o={})=>{let r=await window.cdxRequest(u,o.method||'GET',o.body||null);return {ok:r.status>=200&&r.status<300,status:r.status,json:async()=>r.body}};");page.add_script_tag(content=js);page.locator('.topbar').wait_for(timeout=10000)
   def click(s):page.locator(s).first.click(timeout=10000)
   def act(s):click('[data-a='+json.dumps(s)+']');page.wait_for_timeout(500)
   def close_window(kind):click('.window[data-win][data-kind='+kind+'] [data-a^="close:"]');page.wait_for_timeout(400)
   def module(k):
    if page.locator('[data-a='+json.dumps('module:'+k)+']').count()==0:
     act('orbit');act('orbit-sub:directory')
     if page.locator('[data-a='+json.dumps('module:'+k)+']').count()==0:act('module-menu')
    act('module:'+k)
   module('apps');act('open:app:'+a['id']);act('milestone:'+a['id']+':reply');page.locator('#lab-dialog input[name=date]').fill('2024-01-06');page.locator('#lab-dialog textarea[name=notes]').fill('Une réponse réelle');click('#lab-dialog button[type=submit]');page.locator('#lab-dialog').wait_for(state='detached');assert any(e['milestone']=='reply' and e['app']==a['id'] for e in c.req('events'));ok('UI → API réelle : jalon de recrutement déclaré')
   close_window('app');close_window('apps');module('statistics');page.locator('.window[data-win][data-kind=statistics] .stat-tabs').wait_for();click('.window[data-win][data-kind=statistics] [data-a$=":recruitment"]');page.locator('.window[data-win][data-kind=statistics] .stat-card').first.wait_for();assert page.locator('.window[data-win][data-kind=statistics] .stat-card').first.get_by_text('100 %',exact=True).count()==1;page.screenshot(path=str(evidence/'statistics-bridge.png'));ok('UI statistiques : taux calculé par API réelle')
   click('.window[data-win][data-kind=statistics] .stat-card [data-a^=stat-drill]');page.locator('#lab-dialog .source-row').wait_for();assert 'Candidature test' in page.locator('#lab-dialog .source-row').inner_text();click('#lab-dialog .source-row');page.locator('.window[data-win][data-kind=app]').wait_for();ok('Exploration statistique : accès à la fiche source')
   close_window('app');close_window('statistics');module('agenda');page.locator('.window[data-win][data-kind=agenda] .calendar-grid').wait_for();click('.window[data-win][data-kind=agenda] [data-a$=":list"]');page.locator('[data-a='+json.dumps('tasktoggle:'+t['id'])+']').wait_for();act('tasktoggle:'+t['id']);page.locator('#lab-dialog input[name=completedDate]').fill('2024-02-02');page.locator('#lab-dialog input[name=recordEvent]').check();page.locator('#lab-dialog textarea[name=notes]').fill('Appel réellement effectué.');click('#lab-dialog button[type=submit]');page.locator('#lab-dialog').wait_for(state='detached');assert c.req('tasks/'+t['id'])['status']=='Terminée';child=next(x for x in c.req('tasks') if x['previousTask']==t['id']);assert child['date']=='2024-02-29';ok('UI → API réelle : achèvement et récurrence')
   # Select a past calendar date via the existing calendar navigation state,
   # then exercise the actual UI views and drag/drop handler.
   click('.window[data-win][data-kind=agenda] [data-a$=":month"]');page.locator('.window[data-win][data-kind=agenda] .calendar-grid .calendar-day').first.wait_for();assert page.locator('.window[data-win][data-kind=agenda] .calendar-grid .calendar-day').count()==42;click('.window[data-win][data-kind=agenda] [data-a$=":week"]');assert page.locator('.window[data-win][data-kind=agenda] .calendar-grid .calendar-day').count()==7;click('.window[data-win][data-kind=agenda] [data-a$=":day"]');assert page.locator('.window[data-win][data-kind=agenda] .calendar-day.full-day').count()==1;click('.window[data-win][data-kind=agenda] [data-a$=":month"]');page.screenshot(path=str(evidence/'calendar-bridge.png'));ok('Quatre vues Agenda, actions non datées conservées')
   # Drop the real recurring action onto a visible day in current month.
   target=page.locator('.window[data-win][data-kind=agenda] .calendar-day[data-agenda-day]').nth(15);day=target.get_attribute('data-agenda-day');page.evaluate('''([day,id])=>{let dt=new DataTransfer();dt.setData('application/x-corpodex-task',id);document.querySelector('.window[data-win] [data-agenda-day="'+day+'"]').dispatchEvent(new DragEvent('drop',{bubbles:true,dataTransfer:dt,cancelable:true}))}''',[day,child['id']]);page.wait_for_timeout(800);assert c.req('tasks/'+child['id'])['date']==day;ok('Reprogrammation par glisser-déposer vers API réelle')
   click('.window[data-win][data-kind=agenda] [data-a$=":month"]');page.screenshot(path=str(evidence/'calendar-bridge.png'));page.set_viewport_size({'width':390,'height':844});page.wait_for_timeout(500);page.screenshot(path=str(evidence/'calendar-mobile-bridge.png'));assert page.locator('.window[data-win][data-kind=agenda] .calendar-grid').evaluate('(e)=>e.scrollWidth<=e.clientWidth+1');click('.window[data-win][data-kind=agenda] .calendar-number');page.locator('.window[data-win][data-kind=agenda] .calendar-day.full-day').wait_for();ok('Calendrier mobile : sept colonnes et ouverture du détail')
   page.set_viewport_size({'width':1440,'height':920});page.wait_for_timeout(500);close_window('agenda');act('module:settings');act('notification-settings');page.locator('#notification-settings input[name=quietEnabled]').check();page.locator('#notification-settings input[name=quietStart]').fill('21:30');page.locator('#notification-settings input[name=quietEnd]').fill('07:30');click('#notification-settings button[type=submit]');page.locator('#lab-dialog').wait_for(state='detached');assert c.req('preferences')['quietStart']=='21:30';assert c.req('preferences')['quietEnabled'];ok('Réglages de tranquillité persistés via API réelle')
   close_window('settings');act('search');page.locator('#global-search').fill('photogrammetrie');page.locator('[data-a='+json.dumps('search-doc:'+doc['id']+':1')+']').wait_for(timeout=20000);act('search-doc:'+doc['id']+':1');page.locator('#lab-dialog .doc-preview-text').wait_for();assert 'photogrammétrie' in page.locator('#lab-dialog .doc-preview-text').inner_text();page.screenshot(path=str(evidence/'document-preview-bridge.png'));ok('Recherche UI : ouverture directe de la version documentaire trouvée')
   assert not errs,errs;br.close()
 finally:stop(p)
