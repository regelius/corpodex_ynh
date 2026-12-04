"""Versioned read-only Office views on real backend, with hostile input."""
import pathlib,tempfile,hashlib,time
from dev2_api import Client,start,stop,ok
from office_fixtures import office,word,workbook,slides

def upload(c,d,name,b):
 current=c.req('docs/'+d['id']);c.req('docs/'+d['id']+'/file','POST',b,{'X-Filename':name,'X-Revision':str(current['rev']),'Content-Type':'application/octet-stream'});return c.req('docs/'+d['id'])
with tempfile.TemporaryDirectory(prefix='cdx-office-') as td:
 root=pathlib.Path(td);p=start(root,18951)
 try:
  c=Client(18951);c.login();d=c.req('docs','POST',{'name':'CV Office','kind':'CV'});original_word=word();v1=upload(c,d,'cv.docx',original_word);assert c.req('docs/'+d['id']+'/preview')['officeVisual'];route='docs/'+d['id']+'/office-preview?version='
  Client(18951).req(route+'1',status=401);c.req(route+'0',status=400);c.req(route+'1.5',status=400);c.req(route+'99',status=404);ok('Office: session and exact integer revision required')
  w=c.req(route+'1');b=w['sections'][0]['blocks'];assert w['format']=='docx' and b[0]['level']==1 and b[0]['runs'][0]['bold'] and b[0]['runs'][0]['italic'];assert b[1]['runs'][0]['text'].startswith('<img');assert b[2]['rows'][0]['cells'][1]['text']=='7 ans';ok('Word: titles, emphasis, table and inert literal markup')
  v2=upload(c,d,'workbook.xlsx',workbook());x=c.req(route+'2');assert [s['name'] for s in x['sections']]==['Synthèse','Détail'];assert x['sections'][0]['rows'][0]['cells'][1]=={'text':'42','column':3,'formula':True};assert 'WEBSERVICE' not in str(x);ok('Excel: sheet order, shared strings, sparse cells and cached formula values only')
  v3=upload(c,d,'slides.pptx',slides());x=c.req(route+'3');assert [s['blocks'][0]['runs'][0]['text'] for s in x['sections']]==['Première','Deuxième'];assert c.req(route+'1')==w;assert c.req('docs/'+d['id']+'/file?version=1',raw=True)==original_word;ok('PowerPoint: declared slide order, previous version and original preserved')
  v4=upload(c,d,'hostile.docx',office({'word/document.xml':'<!DOCTYPE doc SYSTEM "https://example.invalid/secret"><document><body/></document>'}));c.req(route+'4',status=422);assert c.req(route+'1')==w;ok('XML directives fail closed; prior previews still available')
  v5=upload(c,d,'txt.txt',b'plain');c.req(route+'5',status=422);ok('Other file types cannot enter Office parser')
  blob=root/'documents'/v2['hash'][:2]/v2['hash'];original=blob.read_bytes();blob.write_bytes(b'altered');c.req(route+'2',status=409);blob.write_bytes(original);assert c.req(route+'2')['format']=='xlsx';ok('Content hash verified before structural preview')
  assert not c.req('integrity')['critical'];ok('Office preview is read-only and database remains intact')
 finally:stop(p)
