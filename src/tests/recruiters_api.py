"""Real HTTP migration and source/recruiter regression (never a production instance)."""
import pathlib, tempfile, os
import dev2_api as api
from dev2_api import Client,start,stop,ok,restore
base={'title':'Poste','company':'Employeur','date':'','applied':'','text':'Texte original'}
rec={'recruiterCompany':'Cabinet Alpha','recruiterWebsite':'example.invalid','recruiterLast':'Martin','recruiterFirst':'Camille','recruiterPhone':'0123456789','recruiterMail':'camille@example.invalid','recruiterNotes':'Notes confidentielles','recruiterRating':'4'}
with tempfile.TemporaryDirectory(prefix='cdx-recruiter-') as td:
 root=pathlib.Path(td);data=root/'instance';data.mkdir();p=q=None;old=os.environ.get('CORPODEX_OLD_020_BIN');baseline=None
 try:
  if old:
   new=api.BIN;api.BIN=pathlib.Path(old);p=start(data,19056);c=Client(19056);c.login();assert c.req('session')['version']=='0.2.0'
   co=c.req('companies','POST',{'name':'Employeur historique','notes':'Note conservée'});c.req('offers','POST',{'title':'Ancienne annonce','company':co['id'],'text':'Texte historique','source':'Source historique'});baseline=c.req('snapshot');stop(p);p=None;api.BIN=new
  p=start(data,19056,initialize=not old);c=Client(19056);c.login();assert c.req('session')['version']=='0.2.1'
  if baseline is not None:assert c.req('snapshot')==baseline;ok('Migration réelle 0.2.0 : snapshot et ancienne source strictement conservés')
  before=c.req('snapshot');c.req('repertoire/offer','POST',dict(base,sourceKind='internet'),status=400);assert c.req('snapshot')==before
  c.req('repertoire/offer','POST',dict(base,sourceKind='recruiter',sourceRecruiter='invalid'),status=400);assert c.req('snapshot')==before
  c.req('repertoire/offer','POST',dict(base,sourceKind='company',sourceCompany='invalid'),status=400);assert c.req('snapshot')==before;ok('Sources incomplètes ou inconnues refusées, aucune création orpheline')
  r=c.req('repertoire/offer','POST',dict(base,sourceKind='internet',sourceSite='APEC'));o=c.req('offers/'+r['id']);assert o['sourceKind']=='internet' and o['sourceSite']=='APEC';ok('Internet et nom du site persistants')
  bad=dict(rec,recruiterRating='6');c.req('repertoire/recruiter','POST',bad,status=400)
  bad=dict(rec,recruiterWebsite='javascript://alert');c.req('repertoire/recruiter','POST',bad,status=400);ok('Validation note et protocole du site')
  before=c.req('snapshot');c.req('repertoire/offer','POST',dict(base,**rec,sourceKind='recruiter',sourceRecruiter='__new',applied='2099-12-31'),status=400);assert c.req('snapshot')==before;ok('Création contextuelle atomique, y compris si candidature invalide')
  r2=c.req('repertoire/offer','POST',dict(base,**rec,sourceKind='recruiter',sourceRecruiter='__new'));o2=c.req('offers/'+r2['id']);rid=o2['sourceRecruiter'];p1=c.req('contacts/'+rid);cab=c.req('companies/'+p1['companies'][0]);assert cab['name']=='Cabinet Alpha' and cab['site']=='https://example.invalid' and o2['company']!=cab['id'] and p1['recruiterRating']=='4';ok('Cabinet et employeur distincts, coordonnées et note enregistrées')
  c.req('repertoire/recruiter','POST',rec,status=400);r3=c.req('repertoire/offer','POST',dict(base,sourceKind='recruiter',sourceRecruiter=rid));assert c.req('offers/'+r3['id'])['sourceRecruiter']==rid;ok('Réutilisation du recruteur et refus du doublon')
  p2=c.req('repertoire/recruiter','POST',dict(rec,id=rid,rev=p1['rev'],recruiterRating='5',recruiterNotes='Modifié'));assert p2['recruiterRating']=='5' and p2['notes']=='Modifié';c.req('repertoire/recruiter','POST',dict(rec,id=rid,rev=p1['rev']),status=409);ok('Modification avec contrôle des révisions')
  c.req('repertoire/offer','POST',dict(base,id=o['id'],rev=o['rev'],sourceKind='company',sourceCompany=cab['id']));o=c.req('offers/'+o['id']);assert o['sourceCompany']==cab['id'] and not o.get('sourceSite');ok('Changement de source efface les liens de provenance devenus inutiles')
  c.req('repertoire/offer','POST',dict(base,id=o['id'],rev=o['rev']));o=c.req('offers/'+o['id']);assert o['sourceKind']=='company';ok('Client historique sans champ source : provenance préservée')
  c.req('contacts/'+rid+'/state','PATCH',{'rev':p2['rev'],'state':'trash'},status=400);Client(19056).req('repertoire/recruiter','POST',rec,status=401);c.req('repertoire/recruiter','POST',rec,{'X-CSRF-Token':'wrong'},status=403);ok('Références protégées, authentification et CSRF')
  snap=c.req('snapshot');archive=c.req('export',raw=True);dst=root/'restored';dst.mkdir();q=start(dst,19057);d=Client(19057);d.login();restore(d,archive);assert d.req('snapshot')==snap and not d.req('integrity')['critical'];ok('Export/restauration de la provenance et du recruteur, intégrité')
  stop(p);p=start(data,19056,initialize=False);c=Client(19056);c.login();assert c.req('snapshot')==snap;ok('Persistance après redémarrage')
 finally:
  if p:stop(p)
  if q:stop(q)
