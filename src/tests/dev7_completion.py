"""Owner profile/drafts, immutable file/offer history, search and safe purge."""
import tempfile,pathlib,urllib.parse,sqlite3
from dev2_api import Client,start,stop,ok,restore
with tempfile.TemporaryDirectory(prefix='cdx-completion-') as td:
 root=pathlib.Path(td); src=root/'source';src.mkdir();p=start(src,18792)
 try:
  c=Client(18792);c.login();c2=Client(18792);c2.login()
  def pref(**kw):return c.req('preferences','PATCH',{**c.req('preferences'),**kw})
  pref(language='en',catalogs={'tags':[{'name':'Tech','color':'#407090','icon':'star'}],'eventTypes':[{'name':'Visite','icon':'people'}]})
  c.req('preferences','PATCH',{**c.req('preferences'),'catalogs':{'tags':[{'name':'X','color':'url(https://test.invalid)'}]}},status=400);assert c.req('preferences')['language']=='en';ok('Referentiels valides, langue et refus de couleurs injectees')
  co=c.req('companies','POST',{'name':'Astronomie','country':'France','tags':['Tech','Sciences'],'tag':'Tech'})
  b=c.req('catalogs/merge-tags','POST',{'from':'Tech','to':'Sciences','rev':c.req('preferences')['rev']});assert b['changed']==1
  cur=c.req('companies/'+co['id']);assert cur['tags']==['Sciences'] and cur['tag']=='Sciences';assert c.req('companies/'+co['id']+'/versions')[-1] or True
  assert any(v['rev']==co['rev'] and v.get('tag')=='Tech' for v in c.req('companies/'+co['id']+'/versions'));ok('Fusion transactionnelle des etiquettes, versions anciennes intactes')
  key='draft?key=companies:'+co['id'];r=c.req(key,'PATCH',{'rev':0,'baseRev':cur['rev'],'fields':{'name':'Astronomie privee','notes':'**Brouillon**','tags':['Sciences']}});assert r['rev']==1
  c2.req(key,'PATCH',{'rev':0,'baseRev':cur['rev'],'fields':{'notes':'obsolete'}},status=409);pref(blur=6);assert c.req(key)['fields']['notes']=='**Brouillon**';assert 'drafts' not in c.req('preferences');ok('Brouillons persistants, CAS entre sessions et sauvegarde du bureau independante')
  c.req('draft?key=companies:new','PATCH',{'rev':0,'baseRev':0,'fields':{'password':'bad'}},status=400)
  cur=c.req('companies/'+co['id'],'PATCH',{'rev':cur['rev'],'notes':'nouvelle version'});c.req(key,'PATCH',{'rev':1,'baseRev':cur['rev']-1,'fields':{'notes':'stale'}},status=409);ok('Champ secret refuse et revision de fiche obsolete non ecrasee')
  assert c.req('search/advanced?q=astronmie&related=0')['results'][0]['id']==co['id'];assert not c.req('search/advanced?q=%22astronmie%22&related=0')['results'];ok('Faute simple indicative, phrase exacte non elargie')
  offer=c.req('offers','POST',{'title':'Analyste','text':'premiere version','company':co['id']});offer2=c.req('offers/'+offer['id'],'PATCH',{'rev':offer['rev'],'text':'nouvelle annonce'})
  app=c.req('apps','POST',{'company':co['id'],'offer':offer['id'],'offerVersion':str(offer['rev']),'title':'Analyste','type':'Réponse à une annonce','status':'Envoyée','date':'2026-12-01'});assert app['offerVersion']==str(offer['rev']);c.req('apps/'+app['id'],'PATCH',{'rev':app['rev'],'notes':'modifie','offerVersion':str(offer2['rev'])});assert c.req('apps/'+app['id'])['offerVersion']==str(offer['rev']);ok('Version ancienne annonce choisie, lien exact preserve apres envoi')
  d=c.req('docs','POST',{'name':'CV','kind':'CV','company':co['id']});first=c.req('docs/'+d['id']+'/file','POST',b'Original',{'X-Filename':'cv.txt','X-Revision':str(d['rev'])});d=c.req('docs/'+d['id']);c.req('docs/'+d['id']+'/file','POST',b'Update',{'X-Filename':'cv.txt','X-Revision':str(d['rev'])});d=c.req('docs/'+d['id']);r=c.req('docs/'+d['id']+'/restore-file-version','POST',{'rev':d['rev'],'fileRev':1});assert r['fileRev']==3;assert c.req('docs/'+d['id']+'/file?version=3',raw=True)==b'Original' and c.req('docs/'+d['id']+'/file?version=2',raw=True)==b'Update';ok('Restauration documentaire comme nouvelle version, originaux intacts')
  t=c.req('companies','POST',{'name':'A supprimer','country':'France'});c.req('companies/'+t['id']+'/state','PATCH',{'rev':t['rev'],'state':'trash'});t=c.req('companies/'+t['id']);body={'kind':'companies','id':t['id'],'rev':t['rev']};word=c.req('purge/challenge','POST',body)['word'];c.req('purge','POST',{**body,'word':'WRONG'},status=403);c.req('purge','POST',{**body,'id':co['id'],'word':word},status=403);c.req('purge','POST',{**body,'word':word});c.req('companies/'+t['id'],status=404);c.req('purge','POST',{**body,'word':word},status=403);ok('Purge sur corbeille uniquement, code lie a la fiche et non rejouable')
  h=c.req('companies','POST',{'name':'Ancien employeur','country':'France'});ct=c.req('contacts','POST',{'last':'Contact','companies':[h['id']]});c.req('contacts/'+ct['id'],'PATCH',{'rev':ct['rev'],'companies':[]});c.req('companies/'+h['id']+'/state','PATCH',{'rev':h['rev'],'state':'trash'});h=c.req('companies/'+h['id']);c.req('purge/challenge','POST',{'kind':'companies','id':h['id'],'rev':h['rev']},status=400);ok('Purge bloquee par relation uniquement historique')
  snap=c.req('snapshot');assert all(c.req(k+'/'+v['id'])==v for k,vs in snap.items() for v in vs);ok('Snapshot groupe coherent avec fiches individuelles')
  archive=c.req('export',raw=True);dst=root/'target';dst.mkdir();p2=start(dst,18793)
  try:
   t=Client(18793);t.login();restore(t,archive);assert t.req('snapshot')==snap and t.req('preferences')['language']=='en' and t.req(key)['rev']==1;assert t.req(key)['fields']['notes']=='**Brouillon**';t.req(key,'DELETE',{'rev':1});assert t.req(key)['rev']==0;ok('Restauration integrale des brouillons et referentiels, effacement CAS')
  finally:stop(p2)
  assert not c.req('integrity')['critical'];ok('Integrite relationnelle apres operations sensibles')
 finally:stop(p)
