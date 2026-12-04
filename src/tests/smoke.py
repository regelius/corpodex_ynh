import urllib.request as U, urllib.error as E, http.cookiejar,json,io,zipfile,hashlib,time,sys
base='http://127.0.0.1:8765/'
jar=http.cookiejar.CookieJar();op=U.build_opener(U.HTTPCookieProcessor(jar));csrf='';report=[]
def req(route,method='GET',data=None,headers=None,status=200,raw=False):
 h={'Origin':base.rstrip('/'),'X-CSRF-Token':csrf,**(headers or {})};b=data
 if isinstance(data,dict): b=json.dumps(data).encode();h['Content-Type']='application/json'
 r=U.Request(base+route,data=b,headers=h,method=method)
 try:
  x=op.open(r,timeout=10);body=x.read();code=x.status
 except E.HTTPError as ex:code=ex.code;body=ex.read()
 assert code==status,(route,code,status,body[:300]);return body if raw else json.loads(body)
def ok(n):report.append(n);print('OK',n,flush=True)
a='api/v1/'
req(a+'snapshot',status=401);ok('D168 accès anonyme refusé')
req(a+'login','POST',{'username':'recette','password':'wrong-password-123'},status=401);ok('D167 mauvais mot de passe refusé')
req(a+'login','POST',{'username':'recette','password':'Recette-Test-2026-Only!'});csrf=req(a+'session')['csrf'];ok('D167 connexion propriétaire')
req(a+'companies','POST',{'name':'bad'},headers={'X-CSRF-Token':'wrong'},status=403);req(a+'companies','POST',{'name':'bad'},headers={'Origin':'https://example.invalid'},status=403);ok('D172 CSRF et origine refusés')
s=req(a+'snapshot');assert all(not x for x in s.values());ok('D07 base initiale vide')
c=req(a+'companies','POST',{'name':'Énergie Démo','country':'France','city':'Paris','siren':'123456789'});cid=c['id'];assert len(cid)==36;ok('D09 création entreprise / UUID')
p=req(a+'contacts','POST',{'last':'Dupont','phones':['123','456'],'emails':['x@example.invalid'],'companies':[cid]});assert p['companies']==[cid] and len(p['phones'])==2;ok('D16/D17 coordonnées multiples')
req(a+'contacts','POST',{'last':'Test','companies':[cid,'fake']},status=400);ok('D18 plusieurs entreprises refusées')
o=req(a+'offers','POST',{'company':cid,'title':'Comptable','text':'Texte original'});ap=req(a+'apps','POST',{'company':cid,'offer':o['id'],'title':'Comptable','type':'Réponse à une annonce','status':'Brouillon'});assert ap['offerVersion']=='1';ok('D27/D32 candidature associée et version')
e=req(a+'events','POST',{'company':cid,'contacts':[p['id']],'offer':o['id'],'app':ap['id'],'title':'Entretien','date':'2026-12-01','type':'Entretien','notes':'Essai'});assert e['contacts']==[p['id']];ok('D38/D40 événement relationnel')
req(a+'events','POST',{'title':'sans relation','type':'Note','date':'2026-12-01'},status=400);ok('D38 rattachement obligatoire')
c2=req(a+'companies/'+cid,'PATCH',{'rev':c['rev'],'city':'Lyon'});req(a+'companies/'+cid,'PATCH',{'rev':c['rev'],'city':'Nice'},status=409);assert c2['city']=='Lyon';ok('D136 conflit de révision')
v=req(a+'companies/'+cid+'/versions');assert len(v)==2 and v[1]['city']=='Paris';ok('D128 historique des révisions')
req(a+'companies/'+cid+'/state','PATCH',{'rev':c2['rev'],'state':'trash'},status=400);ok('D126 dépendances bloquent corbeille')
req(a+'companies/'+cid+'/state','PATCH',{'rev':c2['rev'],'state':'archived'});assert req(a+'contacts/'+p['id'])['companies']==[cid];c3=req(a+'companies/'+cid);req(a+'companies/'+cid+'/state','PATCH',{'rev':c3['rev'],'state':'active'});ok('D124 archive sans cascade/restauration')
r=req(a+'search?q=energie');assert any(x['id']==cid for x in r);ok('D97 index FTS5 insensible aux accents')
g=req(a+'campaigns','POST',{'title':'Campagne','status':'Active'});t=req(a+'tasks','POST',{'title':'Relance','type':'Relance','status':'À faire','date':'2020-01-01','campaign':g['id']});assert any(x['id']==t['id'] for x in req(a+'notifications'));ok('D66/D69 tâche et échéance')
d=req(a+'docs','POST',{'name':'CV','kind':'CV','company':cid});payload=b'Test documentaire 1';f=req(a+'docs/'+d['id']+'/file','POST',payload,{'X-Filename':'CV.txt','X-Revision':str(d['rev'])});assert f['hash']==hashlib.sha256(payload).hexdigest();assert req(a+'docs/'+d['id']+'/file',raw=True)==payload;d2=req(a+'docs/'+d['id']);req(a+'docs/'+d['id']+'/file','POST',b'Version 2',{'X-Filename':'CV.txt','X-Revision':str(d2['rev'])});assert req(a+'docs/'+d['id']+'/file?version=1',raw=True)==payload;ok('D85/D88/D93 fichier réel, empreinte, version ancienne')
prefs=req(a+'preferences');q=req(a+'preferences','PATCH',{'rev':prefs['rev'],'dark':False,'opacity':72});assert req(a+'preferences')['opacity']==72;req(a+'preferences','PATCH',{'rev':prefs['rev'],'dark':True},status=409);ok('D149 persistance et conflit des préférences')
assert req(a+'integrity')['sqlite']=='ok';ok('D132 contrôle SQLite')
b=req(a+'export',raw=True);z=zipfile.ZipFile(io.BytesIO(b));m=json.loads(z.read('manifest.json'));assert all(hashlib.sha256(z.read(n)).hexdigest()==h for n,h in m.items());assert b'password' not in z.read('data.json');ok('D123 export intégral non chiffré, manifeste et versions documentaires')
req(a+'logout','POST',{});req(a+'snapshot',status=401);ok('D170 révocation session actuelle')
print('TOTAL',len(report),'contrôles passés (partiels, pas validation complète des décisions)')
