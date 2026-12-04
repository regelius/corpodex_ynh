from playwright.sync_api import sync_playwright
from pathlib import Path
import time
base='http://127.0.0.1:8765/'
with sync_playwright() as p:
 b=p.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox'])
 c=b.new_context(viewport={'width':1440,'height':920});page=c.new_page();err=[];page.on('pageerror',lambda e:err.append(str(e)));page.goto(base);page.locator('input[name=username]').fill('recette');page.locator('input[name=password]').fill('Recette-Test-2026-Only!');page.get_by_role('button',name='Se connecter').click();page.locator('.topbar').wait_for(timeout=10000);page.wait_for_timeout(800)
 page.locator('.topbar [data-a="module:companies"]').click();page.locator('.window[data-win][data-kind=companies]').wait_for();page.wait_for_timeout(500)
 page.locator('.window[data-win][data-kind=companies] [data-a="form:company"]').click();page.locator('input[name=name]').fill('Entreprise navigateur');page.locator('input[name=city]').fill('Marseille');page.locator('#edit-form button[type=submit]').click();page.locator('.window[data-win][data-kind=company] h1').filter(has_text='Entreprise navigateur').wait_for();page.wait_for_timeout(1200)
 page.screenshot(path='../browser-desktop.png');print('OK login, entreprise créée depuis V5',flush=True)
 page.reload();page.locator('.window[data-win][data-kind=company] h1').filter(has_text='Entreprise navigateur').wait_for();print('OK restauration de la fenêtre après rechargement',flush=True)
 # desktop composition survives mobile visit
 page.wait_for_timeout(600);before=page.evaluate("fetch('api/v1/preferences').then(r=>r.json()).then(o=>o.desktop)");assert before and before['spaces'][0]['windows']
 mobile=b.new_context(viewport={'width':390,'height':844},is_mobile=True,has_touch=True);mp=mobile.new_page();mp.on('pageerror',lambda e:err.append(str(e)));mp.goto(base);mp.locator('input[name=username]').fill('recette');mp.locator('input[name=password]').fill('Recette-Test-2026-Only!');mp.get_by_role('button',name='Se connecter').click();mp.locator('.topbar').wait_for();mp.locator('.topbar [data-a="search"]').click();mp.locator('#global-search').fill('>');mp.locator('#search-results [data-a="module:timeline"]').click();mp.wait_for_timeout(1000);mp.screenshot(path='../browser-mobile.png');after=page.evaluate("fetch('api/v1/preferences').then(r=>r.json()).then(o=>o.desktop)");assert before==after, 'mobile overwrote desktop'
 print('OK composition desktop préservée lors de la consultation mobile',flush=True)
 assert not err,err
 b.close()
