"""Reject ambiguous numbers and composite states at mutation boundaries."""
import tempfile,pathlib,time
from dev2_api import Client,start,stop,ok
with tempfile.TemporaryDirectory(prefix='cdx-dev10-validation-') as td:
 p=start(pathlib.Path(td),18846)
 try:
  c=Client(18846);c.login();a=c.req('companies','POST',{'name':'Same','country':'France'});b=c.req('companies','POST',{'name':'Same','country':'France'});body={'kind':'companies','keep':a['id'],'absorb':b['id'],'keepRev':a['rev'],'absorbRev':b['rev'],'choices':{}};snap=c.req('snapshot')
  for bad in [{'keepRev':1.5},{'absorbRev':1.1},{'keepRev':-1},{'keepRev':'1'},{'absorbRev':None}]:c.req('relations/merge','POST',{**body,**bad},status=400)
  assert c.req('snapshot')==snap;c.req('relations/merge','POST',{**body,'keepRev':999},status=409);ok('Fusion : revisions fractionnaires, textuelles, absentes ou perimees refusees sans mutation')
  t={'title':'Action','type':'Relance','status':'À faire','date':'2020-01-01','reminder':'5'};c.req('tasks','POST',{**t,'status':'À faire|En cours'},status=400);task=c.req('tasks','POST',t);c.req('tasks/'+task['id'],'PATCH',{'rev':task['rev'],'status':'En cours|Terminée'},status=400);assert c.req('tasks/'+task['id'])==task;ok('Statuts composites des actions refuses en creation et modification')
  for i in range(80):
   notices=c.req('reminders');n=next((x for x in notices if x['task']==task['id']),None)
   if n:break
   time.sleep(.25)
  assert n is not None, 'fixture reminder missing'
  for v in [1.5,0,-1,'15',10081]:c.req('reminders/action','POST',{'id':n['id'],'action':'snooze','minutes':v},status=400)
  assert next(x for x in c.req('reminders') if x['id']==n['id'])==n
  c.req('reminders/action','POST',{'id':n['id'],'action':'snooze','minutes':15});assert next(x for x in c.req('reminders') if x['id']==n['id'])['snoozeUntil'];assert c.req('tasks/'+task['id'])==task;ok('Report de rappel : minutes entieres dans les bornes, aucune modification du statut')
 finally:stop(p)
