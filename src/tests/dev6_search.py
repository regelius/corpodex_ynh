"""Real API: revision index, facets, history, document text and portable restore."""
import tempfile,pathlib,time,urllib.parse,subprocess
from dev2_api import BIN,Client,start,stop,ok,restore
with tempfile.TemporaryDirectory(prefix='cdx-search-') as td:
 root=pathlib.Path(td);src=root/'src';src.mkdir();p=start(src,18786)
 try:
  c=Client(18786);c.login()
  def query(**kwargs):return c.req('search/advanced?'+urllib.parse.urlencode(kwargs,doseq=True))
  def ids(**kw):return {x['id'] for x in query(**kw)['results']}
  co=c.req('companies','POST',{'name':'Étoile ingénierie','country':'France','tags':['tech'],'notes':'Projet solaire'});other=c.req('companies','POST',{'name':'Autre société','country':'France','tags':['finance'],'notes':'Projet solaire'});ct=c.req('contacts','POST',{'first':'Émilie','last':'Dupont','companies':[co['id']],'phones':['06 12 34 56 78'],'notes':'ancienne information'});c.req('contacts/'+ct['id'],'PATCH',{'rev':ct['rev'],'notes':'nouvelle information'});of=c.req('offers','POST',{'title':'Projet solaire archivé','text':'description','company':co['id'],'date':'2026-01-01','tags':['tech']});c.req('offers/'+of['id']+'/state','PATCH',{'rev':of['rev'],'state':'archived'});trash=c.req('companies','POST',{'name':'Étoile corbeille','country':'France'});c.req('companies/'+trash['id']+'/state','PATCH',{'rev':trash['rev'],'state':'trash'})
  Client(18786).req('search/advanced?q=etoile',status=401);ok('Recherche avancee privee')
  assert ids(q='etoile',related=0)=={co['id']};assert ids(q='etoile',related=1)=={co['id'],ct['id']};ok('Accents, relations directes, exclusion corbeille et archives par defaut')
  assert ids(q='"projet solaire"',related=0,archived=1,tag=['tech','inconnu'],kind=['companies','offers'])=={co['id'],of['id']};assert not ids(q='"solaire projet"',related=0,archived=1);assert ids(kind=['offers'],company=[co['id']],archived=1,**{'from':'2026-01-01','to':'2026-01-01'})=={of['id']};ok('Phrase exacte, OU entre valeurs et ET entre facettes, dates et archives')
  assert ids(q='ancienne',history=1,company=co['id'],related=0)=={ct['id']};assert not ids(q='ancienne',history=0,related=0);m=query(q='ancienne',history=1,related=0)['results'][0]['matches'][0];assert m['source']=='history' and m['rev']==ct['rev'];assert ids(q='0612345678',related=0)=={ct['id']};ok('Revision historique exacte et numero de telephone normalise')
  doc=c.req('docs','POST',{'name':'Document technique','kind':'CV','company':co['id']});c.req('docs/'+doc['id']+'/file','POST',b'ancienpassageunique',{'X-Filename':'test.txt','X-Revision':str(doc['rev'])});d=c.req('docs/'+doc['id']);c.req('docs/'+doc['id']+'/file','POST',b'nouveaupassageunique',{'X-Filename':'test.txt','X-Revision':str(d['rev'])})
  for _ in range(35):
   if ids(q='ancienpassageunique',history=1,related=0)=={doc['id']} and ids(q='nouveaupassageunique',related=0)=={doc['id']}:break
   time.sleep(1)
  else:raise AssertionError('Document index not ready')
  assert not ids(q='ancienpassageunique',related=0);assert not ids(q='nouveaupassageunique',documents=0,related=0);m=query(q='ancienpassageunique',history=1,related=0)['results'][0]['matches'][0];assert m['source']=='document' and m['fileRev']==1;ok('Contenu documentaire actuel/historique, filtre et version de fichier exacte')
  c.req('search/advanced?q=%22nonferme',status=400);c.req('search/advanced?sort=bad',status=400);c.req('search/advanced?kind=unknown',status=400);assert isinstance(query(q="' OR 1=1 --",related=0)['results'],list);ok('Syntaxes invalides refusees, saisie litterale')
  pref=c.req('preferences');c.req('preferences','PATCH',{**pref,'savedSearches':[{'id':'saved-1','name':'Historique','query':'q=ancienne&history=1&related=0'}]});assert c.req('preferences')['savedSearches'][0]['query'].startswith('q=ancienne');archive=c.req('export',raw=True);c.req('integrity/rebuild-index','POST',{});assert ids(q='ancienne',history=1,related=0)=={ct['id']};ok('Criteres serveur et reconstruction index des revisions')
  dst=root/'dst';dst.mkdir();p2=start(dst,18787)
  try:
   c2=Client(18787);c2.login();restore(c2,archive);assert c2.req('preferences')['savedSearches'][0]['id']=='saved-1';r=c2.req('search/advanced?q=ancienne&history=1&related=0')['results'];assert len(r)==1 and r[0]['id']==ct['id'];ok('Restauration ZIP : reconstruction des revisions et criteres preserves')
  finally:stop(p2)
 finally:stop(p)
