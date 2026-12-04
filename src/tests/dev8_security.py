"""Real target HTTP checks on disposable data; no external connections."""
import tempfile, pathlib, json, http.client, urllib.parse
from dev2_api import Client,start,stop,ok,restore,PASS

with tempfile.TemporaryDirectory(prefix='cdx-dev8-security-') as td:
 root=pathlib.Path(td);src=root/'source';src.mkdir();p=start(src,18808)
 try:
  c=Client(18808);c.login();co=c.req('companies','POST',{'name':'Exemple','country':'France'})
  c.req('companies','POST',b'{"name":"A","name":"B","country":"France"}',{'Content-Type':'application/json'},status=400)
  c.req('companies/'+co['id'],'PATCH',{'rev':co['rev']+.5,'name':'Incorrect'},status=409)
  c.req('contacts','POST',{'last':'Contact','emails':[12]},status=400)
  c.req('apps','POST',{'company':co['id'],'title':'Candidature','type':'Spontanée','status':'Brouillon|Envoyée'},status=400)
  assert c.req('companies/'+co['id'])==co;ok('JSON duplique, revision fractionnaire, valeur multitypee et statut composite refuses')
  # A same-browser login replaces the token and invalidates the prior session.
  old=next(x for x in c.req('sessions') if x['current'])['id'];c.login();assert len(c.req('sessions'))==1 and c.req('sessions')[0]['id']!=old;ok('Reconnexion meme navigateur : session anterieure revoquee')
  streams=[];cookies='; '.join(x.name+'='+x.value for h in c.op.handlers if hasattr(h,'cookiejar') for x in h.cookiejar)
  try:
   for _ in range(3):
    h=http.client.HTTPConnection('127.0.0.1',18808,timeout=4);h.request('GET','/api/v1/stream',headers={'Cookie':cookies});r=h.getresponse();assert r.status==200 and r.readline()==b'event: ready\n';r.readline();r.readline();streams.append((h,r))
   h=http.client.HTTPConnection('127.0.0.1',18808,timeout=4);h.request('GET','/api/v1/stream',headers={'Cookie':cookies});r=h.getresponse();assert r.status==429;r.read();h.close();ok('Trois flux SSE simultanes par session, quatrieme refuse')
   prefs=c.req('preferences');c.req('preferences','PATCH',{**prefs,'blur':5});assert streams[0][1].readline()==b'event: change\n';ok('Notification SSE apres changement de profil')
  finally:
   for h,r in streams:r.close();h.close()
  view={'id':'view-00000000-0000-4000-8000-000000000001','name':'Chronos societes','kind':'timeline','target':co['id'],'options':{'chrono':'horizontal','chronoScale':'custom','chronoFrom':'2026-01-01','chronoTo':'2026-12-31','chronoMini':'yes'}}
  graph={'id':'view-00000000-0000-4000-8000-000000000002','name':'Reseau','kind':'relations','target':co['id'],'options':{'graphLayout':'structured','zoom':1.5,'graphNodes':{co['id']:[300,190]}}}
  c.req('preferences','PATCH',{**c.req('preferences'),'savedViews':[view,graph]})
  for bad in [{**view,'target':None},{**view,'options':{'unknown':'x'}},{**view,'options':{'chronoFrom':'2026-12-31','chronoTo':'2026-01-01'}},{**graph,'options':{'zoom':0}},{**graph,'options':{'graphNodes':{co['id']:[0,'x']}}}]:c.req('preferences','PATCH',{**c.req('preferences'),'savedViews':[bad]},status=400)
  assert c.req('preferences')['savedViews']==[view,graph];ok('Vues nommees validees, options et coordonnees invalides refusees')
  ct=c.req('contacts','POST',{'last':'Contact','companies':[co['id']],'phones':['+33 1 11 11 11 11','+33 2 22 22 22 22'],'phoneLabels':['+33 1 11 11 11 11\tBureau','+33 2 22 22 22 22\tMobile'],'emails':['contact@example.test'],'emailLabels':['contact@example.test\tProfessionnel']})
  c.req('contacts/'+ct['id'],'PATCH',{'rev':ct['rev'],'phoneLabels':['unknown\tIncorrect']},status=400)
  ct2=c.req('contacts/'+ct['id'],'PATCH',{'rev':ct['rev'],'phones':['+33 2 22 22 22 22']});assert ct2['phoneLabels']==['+33 2 22 22 22 22\tMobile'];assert any(v.get('phoneLabels')==ct['phoneLabels'] for v in c.req('contacts/'+ct['id']+'/versions'));ok('Libelles lies a la coordonnee exacte, historique intact, anciennes requetes compatibles')
  c.req('preferences','PATCH',{**c.req('preferences'),'chronoIdleDays':'180'});c.req('preferences','PATCH',{**c.req('preferences'),'chronoIdleDays':'999'},status=400);ok('Seuils descriptifs d inactivite valides')
  archive=c.req('export',raw=True);dst=root/'target';dst.mkdir();p2=start(dst,18809)
  try:
   t=Client(18809);t.login();restore(t,archive);assert t.req('preferences')['savedViews']==[view,graph] and t.req('preferences')['chronoIdleDays']=='180' and t.req('contacts/'+ct['id'])==ct2;ok('Restauration des vues, positions et libelles nommes')
  finally:stop(p2)
  for _ in range(5):Client(18808).login(password='incorrect-password',status=401)
  Client(18808).login(status=429)
  assert c.req('security/totp/start','POST',{'password':PASS})['secret'];ok('Limitation des connexions anonymes independante de la reauthentification proprietaire')
 finally:stop(p)
