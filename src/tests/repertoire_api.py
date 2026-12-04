"""Real API, migration, transaction and restore tests for the simplified repertoire."""
import datetime, pathlib, tempfile, os, sys
import dev2_api as api
from dev2_api import Client,start,stop,ok,restore
now=datetime.date.today().isoformat();future=(datetime.date.today()+datetime.timedelta(days=2)).isoformat()
with tempfile.TemporaryDirectory(prefix='cdx-rp-') as td:
 root=pathlib.Path(td);p=None;q=None
 try:
  data=root/'instance';data.mkdir();old=os.environ.get('CORPODEX_OLD_BIN');baseline=None
  if old:
   new=api.BIN;api.BIN=pathlib.Path(old);p=start(data,19052);c=Client(19052);c.login();assert c.req('session')['version']=='0.1.1'
   co=c.req('companies','POST',{'name':'Société historique','notes':'Ancienne note','tags':['Ancien']});of=c.req('offers','POST',{'title':'Ancienne annonce','company':co['id'],'text':'Texte original'});c.req('apps','POST',{'title':of['title'],'company':co['id'],'offer':of['id'],'date':now,'type':'Réponse à une annonce','status':'Envoyée'});baseline=c.req('snapshot');stop(p);p=None;api.BIN=new
  p=start(data,19052,initialize=not old);c=Client(19052);c.login();assert c.req('session')['version']=='0.2.0'
  if baseline is not None:assert c.req('snapshot')==baseline;ok('Migration réelle 0.1.1 : fiches, relations, versions et notes historiques conservées')
  before=c.req('snapshot');new={'title':'DAF','company':'Société de recette','date':now,'applied':now,'text':'Annonce complète\nTexte préservé'}
  c.req('repertoire/offer','POST',dict(new,company='Ne doit pas rester',applied=future),status=400);assert c.req('snapshot')==before;ok('Création transactionnelle : date invalide, aucune société ni annonce orpheline')
  r=c.req('repertoire/offer','POST',new);s=c.req('snapshot');o=next(x for x in s['offers'] if x['id']==r['id']);a=next(x for x in s['apps'] if x['id']==r['app']);co=next(x for x in s['companies'] if x['id']==r['company']);assert o['company']==co['id']==a['company'] and a['offer']==o['id'] and a['status']=='Envoyée' and o['text']==new['text'];ok('Une seule saisie crée société, annonce, candidature et événement de gestion')
  r2=c.req('repertoire/offer','POST',dict(new,company='  société  de recette ',title='Deuxième annonce',applied=''));assert r2['company']==co['id'] and not r2['app'];ok('Société réutilisée sans doublon et annonce sans candidature possible')
  args={'offer':o['id'],'offerRev':o['rev'],'app':a['id'],'appRev':a['rev']};ex=dict(args,type='phone',date=now,time='10:00',planned='0',contact='Camille Test',email='camille@example.invalid',phone='',note='Entretien réalisé')
  c.req('repertoire/exchange','POST',dict(ex,date=future),status=400);assert c.req('snapshot')['contacts']==[];c.req('repertoire/exchange','POST',ex);s=c.req('snapshot');contact=s['contacts'][0];a=c.req('apps/'+a['id']);assert a['status']=='Entretiens' and len([e for e in s['events'] if e['offer']==o['id'] and contact['id'] in e['contacts']])==1;ok('Entretien réel : création du contact, rattachements et statut automatiques')
  c.req('repertoire/exchange','POST',ex,status=409);assert len(c.req('snapshot')['contacts'])==1;ok('Révision obsolète refusée sans double création')
  args['appRev']=a['rev'];c.req('repertoire/exchange','POST',dict(ex,**{})|dict(args,type='video',date=future,planned='1'));s=c.req('snapshot');t=s['tasks'][0];assert t['offer']==o['id'] and t['contacts']==[contact['id']];ok('Entretien prévu enregistré comme tâche, interlocuteur réutilisé')
  c.req('repertoire/exchange','POST',dict(ex,**{})|dict(args,id=t['id'],eventRev=t['rev'],kind='tasks',type='video',planned='0'));assert c.req('tasks/'+t['id'])['status']=='Terminée';assert len([e for e in c.req('snapshot')['events'] if e['task']==t['id'] and e['automatic']!='true'])==1;ok('Rendez-vous transformé atomiquement en échange réalisé')
  tags=['Tag '+str(i) for i in range(1200)];co=c.req('companies/'+co['id'],'PATCH',{'rev':co['rev'],'pappers':'https://www.pappers.fr/entreprise/test','sector':'Industrie','siret':'12345678901234','site':'https://example.invalid','address':'1 rue Test','postalCode':'13000','city':'Marseille','tags':tags,'notes':'<!--corpodex-rich-v1--><p><strong>Note</strong></p>'});assert co['tags']==tags and co['pappers'].startswith('https:');assert all(t in c.req('repertoire/tags') for t in tags[:5]);ok('1200 tags sans plafond numérique, champs société et notes persistants')
  a=c.req('apps/'+a['id']);c.req('repertoire/status','POST',dict(args,appRev=a['rev'],status='Refusée par entreprise',note='Réponse négative'));assert c.req('apps/'+a['id'])['closed']==now;ok('Clôture et note de suivi persistantes')
  anon=Client(19052);anon.req('repertoire/tags',status=401);anon.req('repertoire/offer','POST',new,status=401);c.req('repertoire/offer','POST',new,{'X-CSRF-Token':'wrong'},status=403);ok('Nouvelles routes soumises à session et CSRF')
  s=c.req('snapshot');archive=c.req('export',raw=True);dst=root/'restored';dst.mkdir();q=start(dst,19053);d=Client(19053);d.login();restore(d,archive);assert d.req('snapshot')==s;assert not d.req('integrity')['critical'];ok('Export et restauration des nouveaux champs, tags, échanges et versions')
  stop(p);p=start(data,19052,initialize=False);c=Client(19052);c.login();assert c.req('snapshot')==s;ok('Persistance réelle après redémarrage')
 finally:
  if p:stop(p)
  if q:stop(q)
