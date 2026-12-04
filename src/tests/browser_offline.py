from pathlib import Path
from playwright.sync_api import sync_playwright
import json
from datetime import datetime
base=Path(__file__).resolve().parents[1]
# In-browser UI-only fixture. Does not exercise actual login/HTTP/SQLite.
fixture={'companies':[{'id':'c-fixture','name':'Entreprise fictive','city':'Marseille','country':'France','sector':'Recherche','state':'active','rev':1,'notes':'Test interface','logo':'EF','colors':['#dcebe3','#32654e'],'tag':'','site':'','siren':''}],'contacts':[],'offers':[],'apps':[],'events':[],'tasks':[],'docs':[],'campaigns':[]}
mock='''window.__mockDB=FIXTURE;window.__mockPrefs={rev:1};window.EventSource=class{addEventListener(){} close(){}};window.fetch=async (u,o={})=>{let p=u.replace('api/v1/','');let d={};if(p==='session')d={csrf:'fixture',version:'test'};else if(p==='snapshot')d=window.__mockDB;else if(p==='preferences'){if(o.method==='PATCH'){d=JSON.parse(o.body);d.rev++;window.__mockPrefs=d}else d=window.__mockPrefs}else if(p==='companies'&&o.method==='POST'){d={...JSON.parse(o.body),id:'created-fixture',state:'active',rev:1,logo:'CF',colors:['#dcebe3','#32654e']};window.__mockDB.companies.push(d)}return {ok:true,status:200,json:async()=>structuredClone(d)}}'''.replace('FIXTURE',json.dumps(fixture))
css=(base/'web/style.css').read_text();app=(base/'web/app.js').read_text()
with sync_playwright() as p:
 b=p.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox']);page=b.new_page(viewport={'width':1440,'height':920});errs=[];page.on('pageerror',lambda e:errs.append(str(e)));page.set_content('<html><head><style>'+css+'</style></head><body><main class="shell dark mode-3" id="shell"></main></body></html>');page.add_script_tag(content=mock);page.add_script_tag(content=app);page.locator('.topbar').wait_for(timeout=5000)
 page.locator('.topbar [data-a="module:companies"]').click();page.locator('.window[data-win][data-kind=companies]').wait_for();page.wait_for_timeout(500)
 page.locator('.window[data-win][data-kind=companies] [data-a="open:company:c-fixture"]').click();page.locator('.window[data-win][data-kind=company] h1').filter(has_text='Entreprise fictive').wait_for();page.wait_for_timeout(550);print('OK V5 ouverture fiche / fenêtre indépendante')
 page.locator('.window[data-win][data-kind=company] [data-a^="max:"]').click();page.wait_for_timeout(400);assert page.locator('.window[data-win][data-kind=company]').evaluate("e=>e.classList.contains('maxed')");page.locator('.window[data-win][data-kind=company] [data-a^="max:"]').click();page.wait_for_timeout(500);print('OK maximisation / restauration')
 page.locator('.window[data-win][data-kind=company] [data-a^="min:"]').click();page.wait_for_timeout(500);assert page.locator('.window[data-win][data-kind=company]').count()==0;page.locator('.topbar [data-a="overview"]').click();page.locator('.overview .preview').filter(has_text='Entreprise fictive').click();page.wait_for_timeout(500);assert page.locator('.window[data-win][data-kind=company]').count()==1;print('OK réduction / restauration')
 page.locator('.topbar [data-a="orbit"]').click();page.locator('.orbital-disc').wait_for();page.screenshot(path=str(base.parent/'ui-orbital.png'));page.keyboard.press("Escape");page.wait_for_timeout(100)
 print('OK Orbital')
 page.locator('.topbar [data-a="create"]').click();page.locator('.modal [data-a="form:company"]').click();page.locator('input[name=name]').fill('Création simulée');page.locator('#edit-form button[type=submit]').click();page.locator('.window[data-win][data-kind=company] h1').filter(has_text='Création simulée').wait_for(timeout=5000);page.wait_for_timeout(800);assert page.evaluate('window.__mockDB.companies.length')==2;print('OK formulaire raccordé au contrat API simulé')
 page.screenshot(path=str(base.parent/'ui-desktop.png'));assert page.evaluate('window.__mockPrefs.desktop.spaces[0].windows.length')>=2;print('OK sauvegarde de composition envoyée à API simulée')
 page.set_viewport_size({'width':390,'height':844});page.wait_for_timeout(500);page.screenshot(path=str(base.parent/'ui-mobile.png'));print('OK rendu mobile (inspection visuelle distincte)')
 assert not errs,errs
 b.close()
