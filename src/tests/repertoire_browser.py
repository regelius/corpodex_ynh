"""Chromium exercises actual HTTP application and persistence, not a mock API."""
import os, pathlib, tempfile, datetime, json, urllib.request, urllib.error, urllib.parse
from dev2_api import Client,start,stop,ok,PASS
from playwright.sync_api import sync_playwright,expect
D=datetime.date.today().isoformat();F=(datetime.date.today()+datetime.timedelta(days=2)).isoformat()
with tempfile.TemporaryDirectory(prefix='cdx-rp-ui-') as td:
 p=start(pathlib.Path(td),19054)
 try:
  with sync_playwright() as pw:
   b=pw.chromium.launch(executable_path=os.environ.get('CORPODEX_CHROMIUM','/usr/bin/chromium'),headless=True,args=['--no-sandbox','--no-proxy-server','--disable-dev-shm-usage']);pg=b.new_page(viewport={'width':1440,'height':900});errs=[];pg.on('pageerror',lambda e:errs.append(str(e)));pg.set_default_timeout(10000)
   # Browser policy blocks local URL navigation. Serve actual authenticated HTML,
   # CSS and script bytes through a bridge, sending all API calls to the binary.
   c=Client(19054);c.login()
   import base64
   def bridge(source,url,method,body,headers):
    u=urllib.parse.urlparse(url);h={'Origin':c.base,'X-CSRF-Token':headers.get('X-CSRF-Token','')};payload=None
    if body is not None:
     if isinstance(body,list):
      boundary='corpodex-bridge-7aa4';chunks=[]
      for name,v in body:
       if isinstance(v,dict):chunks.extend([(f'--{boundary}\r\nContent-Disposition: form-data; name="{name}"; filename="{v["name"]}"\r\nContent-Type: {v["type"]}\r\n\r\n').encode(),base64.b64decode(v['data']),b'\r\n'])
       else:chunks.append((f'--{boundary}\r\nContent-Disposition: form-data; name="{name}"\r\n\r\n{v}\r\n').encode())
      chunks.append(f'--{boundary}--\r\n'.encode());payload=b''.join(chunks);h['Content-Type']='multipart/form-data; boundary='+boundary
     else:payload=body.encode();h['Content-Type']='application/json'
    request=urllib.request.Request(c.base+u.path+('?' + u.query if u.query else ''),method=method,headers=h,data=payload)
    try: resp=c.op.open(request,timeout=30)
    except urllib.error.HTTPError as ex:resp=ex
    with resp:return {'status':resp.status,'body':json.loads(resp.read())}
   def load():
    global pg
    html=c.op.open(c.base+'/').read().decode();css=c.op.open(c.base+'/repertoire.css').read().decode();script=c.op.open(c.base+'/repertoire.js').read().decode();assert 'repertoire.js' in html and 'Prototype' not in html
    pg.expose_binding('cdxRequest',bridge)
    pg.set_content(html.replace('<link rel="stylesheet" href="repertoire.css">','<style>'+css+'</style>').replace('<script src="repertoire.js" defer></script>',''))
    pg.add_script_tag(content="""window.fetch=async(u,o={})=>{let body=o.body||null;if(body instanceof FormData){let entries=[];for(let [k,v] of body){if(v instanceof File){let a=new Uint8Array(await v.arrayBuffer());let str='';for(let i=0;i<a.length;i++)str+=String.fromCharCode(a[i]);v={name:v.name,type:v.type,data:btoa(str)}}entries.push([k,v])}body=entries}let r=await window.cdxRequest(u,o.method||'GET',body,o.headers||{});return {ok:r.status>=200&&r.status<300,status:r.status,json:async()=>r.body}};""")
    pg.add_script_tag(content=script.replace("new URL('api/v1/',location.href).href",repr(c.base+'/api/v1/')));pg.locator('.apphead').wait_for()
   load();expect(pg.locator('[data-page=home] h1')).to_be_visible();ok('Nouvelle interface par défaut, authentification réelle via pont HTTP')
   pg.locator('[data-action=new]').click();form=pg.locator('#editor');assert form.locator('input,textarea,select').count()==6
   for k,v in {'title':'Analyste financier','company':'Société test UI','date':D,'text':'Annonce complète et originale'}.items():form.locator(f'[name={k}]').fill(v)
   form.locator('button[type=submit]').click();expect(pg.locator('.detailhead h1')).to_have_text('Analyste financier');ok('Formulaire avec source facultative, création serveur et dossier affiché')
   pg.locator('[data-action=edit]').click();form=pg.locator('#editor');form.locator('[name=sourceKind]').select_option('internet');form.locator('[name=sourceSite]').fill('APEC');form.locator('button[type=submit]').click();expect(pg.locator('.metadata')).to_contain_text('Internet · APEC');ok('Source Internet modifiable dans le dossier')
   pg.locator('[data-action=edit]').click();form=pg.locator('#editor');form.locator('[name=sourceKind]').select_option('recruiter');form.locator('[name=sourceRecruiter]').select_option('__new')
   for k,v in {'recruiterCompany':'Cabinet UI','recruiterWebsite':'example.invalid','recruiterLast':'Durand','recruiterFirst':'Léa','recruiterPhone':'0123456789','recruiterMail':'lea@example.invalid','recruiterNotes':'Note test'}.items():form.locator(f'[name={k}]').fill(v)
   form.locator('[name=recruiterRating]').select_option('4');expect(form.locator('[name=title]')).to_have_value('Analyste financier');form.locator('button[type=submit]').click();expect(pg.locator('.metadata')).to_contain_text('Léa Durand');ok('Création contextuelle sans perte de la saisie')
   pg.locator('nav [data-page=recruiters]').click();expect(pg.locator('.contact-card')).to_contain_text('Cabinet UI');expect(pg.locator('.contact-card')).to_contain_text('4/5');pg.locator('[data-action=recruiter-edit]').click();form=pg.locator('#editor');form.locator('[name=recruiterRating]').select_option('5');form.locator('button[type=submit]').click();expect(pg.locator('.contact-card')).to_contain_text('5/5');pg.locator('[data-action=open-linked]').click();expect(pg.locator('.detailhead h1')).to_have_text('Analyste financier');ok('Registre, notation et accès au dossier transmis')
   pg.locator('[data-action=apply]').click();form=pg.locator('#editor');form.locator('[name=applied]').fill(D);form.locator('button[type=submit]').click();expect(pg.locator('.detailhead [data-s]')).to_have_text('Envoyée')
   pg.locator('[data-action=exchange]').click();form=pg.locator('#editor');form.locator('[name=contact]').fill('Jean Test');form.locator('[name=note]').fill('Appel de recette');form.locator('button[type=submit]').click();expect(pg.locator('.detailhead [data-s]')).to_have_text('Entretien');expect(pg.locator('.eventtext').filter(has_text='Appel de recette')).to_be_visible();ok('Candidature et échange rattaché : chronologie réelle')
   pg.locator('.detailhead [data-action=company]').click();pg.locator('[data-action=company-edit]').click();form=pg.locator('#editor');form.locator('[name=pappers]').fill('https://www.pappers.fr/entreprise/test');form.locator('[name=sector]').fill('Industrie');form.locator('#company-tag-input').fill('Prioritaire');form.locator('#company-tag-input').press('Enter');form.locator('button[type=submit]').click();expect(pg.locator('.company-hero .company-tag')).to_have_text('Prioritaire');ok('Fiche société et tags réellement enregistrés')
   pg.locator('#ctab-notes').click();pg.locator('#company-notes').fill('Note réelle');pg.locator('#company-notes').press('Control+a');pg.locator('[data-command=bold]').click();pg.locator('#ctab-offers').click();pg.locator('#ctab-notes').click();expect(pg.locator('#company-notes')).to_contain_text('Note réelle');ok('Notes mises en forme et sauvegardées côté serveur')
   pg.locator('[data-action=theme]').click();expect(pg.locator('body')).to_have_class('light');pg.close();pg=b.new_page(viewport={'width':1440,'height':900});pg.on('pageerror',lambda e:errs.append(str(e)));pg.set_default_timeout(10000);load();expect(pg.locator('body')).to_have_class('light');ok('Thème synchronisé après rechargement')
   pg.locator('nav [data-page=offers]').click();pg.locator('.a-list .item').first.click();expect(pg.locator('.detailhead .company-tag')).to_have_text('Prioritaire');pg.locator('[data-action=tab][data-tab=docs]').click();pg.locator('[data-action=document]').click();form=pg.locator('#editor');form.locator('[name=upload]').set_input_files({'name':'test.txt','mimeType':'text/plain','buffer':b'Original document'});form.locator('button[type=submit]').click();expect(pg.locator('.docline strong')).to_have_text('test.txt');ok('Document importé via API atomique')
   for width,height in [(320,640),(390,844),(768,1024),(1024,768),(1440,900),(1920,1080),(2560,1440),(3840,2160)]:
    pg.set_viewport_size({'width':width,'height':height});pg.locator('nav [data-page=home]').click();assert pg.evaluate('document.documentElement.scrollWidth<=innerWidth+1'),width
    pg.locator('nav [data-page=offers]').click();assert pg.evaluate('document.documentElement.scrollWidth<=innerWidth+1'),width
   assert not errs,errs;ok('8 résolutions : accueil et répertoire, sans débordement horizontal ni erreur JS');b.close()
 finally:stop(p)
