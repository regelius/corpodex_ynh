"""Linux target PDF isolation check. Disposable files, no real data or network."""
import os,pathlib,tempfile,subprocess,time,urllib.request,shutil
from dev2_api import BIN,Client,PASS,stop,ok
from dev4_documents import upload,wait_preview

def fixture_pdf():
 text=b'BT /F1 14 Tf 50 750 Td (Test extraction galaxie alpha) Tj ET'
 objects=[b'<< /Type /Catalog /Pages 2 0 R >>',b'<< /Type /Pages /Kids [3 0 R] /Count 1 >>',b'<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>',b'<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>',b'<< /Length '+str(len(text)).encode()+b' >>\nstream\n'+text+b'\nendstream']
 out=b'%PDF-1.4\n';offsets=[]
 for i,obj in enumerate(objects,1):offsets.append(len(out));out+=f'{i} 0 obj\n'.encode()+obj+b'\nendobj\n'
 start=len(out);out+=b'xref\n0 6\n0000000000 65535 f \n'+b''.join(f'{x:010} 00000 n \n'.encode() for x in offsets);return out+b'trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n'+str(start).encode()+b'\n%%EOF\n'

def serve(root,port,uid):
 args=[str(BIN),'-data',str(root),'-listen',f'127.0.0.1:{port}','-origin',f'http://127.0.0.1:{port}','-enable-pdf-extraction']
 if uid:
  assert os.geteuid()==0,'isolated root fixture required to set DAC'
  os.chown(root,65534,65534);prefix=['setpriv','--reuid=65534','--regid=65534','--clear-groups','--no-new-privs','--bounding-set=-all','--'];args=prefix+args
 subprocess.run(args+['-init-owner','owner'],input=(PASS+'\n').encode(),check=True,stdout=subprocess.DEVNULL)
 log=open(root/'pdf-test.log','ab');p=subprocess.Popen(args,stdout=log,stderr=log);log.close()
 for _ in range(100):
  try:urllib.request.urlopen(f'http://127.0.0.1:{port}/',timeout=.5).close();return p
  except Exception:
   if p.poll() is not None:raise AssertionError((root/'pdf-test.log').read_text())
   time.sleep(.1)
 stop(p);raise AssertionError('server not ready')

with tempfile.TemporaryDirectory(prefix='cdx-dev8-pdf-') as td:
 root=pathlib.Path(td);root.chmod(0o755);nonroot=root/'user';nonroot.mkdir();admin=root/'root';admin.mkdir()
 p=serve(nonroot,18810,True)
 try:
  c=Client(18810);c.login();assert c.req('session')['pdfExtraction'];ok('Sonde isolation PDF positive sous UID non privilegie, NoNewPrivileges et bounding set vide')
  d=c.req('docs','POST',{'name':'PDF de recette','kind':'CV'});data=fixture_pdf();rev=upload(c,d,'test.pdf',data);preview=wait_preview(c,d['id'],rev);assert preview['state']=='ready' and 'galaxie alpha' in preview['text'],preview
  assert c.req('docs/'+d['id']+'/file?version=1',raw=True)==data
  results=c.req('search/advanced?q=galaxie&related=0')['results'];assert any(x['id']==d['id'] for x in results);ok('PDF reel indexe et retrouve, original byte-a-byte inchange')
  rev=upload(c,d,'bad.pdf',b'%PDF-1.4\n%%EOF\n');preview=wait_preview(c,d['id'],rev);assert preview['state']=='error',preview;assert wait_preview(c,d['id'],1)['state']=='ready';ok('PDF invalide refuse sans alterer le texte de la version precedente')
  c.req('integrity/rebuild-index','POST',{});assert wait_preview(c,d['id'],1)['state']=='ready';ok('Reconstruction de l index PDF')
 finally:stop(p)
 assert not list((nonroot/'staging').glob('pdf-root-*'));ok('Repertoires temporaires PDF nettoyes')
 p=serve(admin,18811,False)
 try:
  c=Client(18811);c.login();assert not c.req('session')['pdfExtraction'];d=c.req('docs','POST',{'name':'Refus root','kind':'CV'});rev=upload(c,d,'test.pdf',fixture_pdf());assert wait_preview(c,d['id'],rev)['state']=='unsupported';ok('Execution root : extraction refusee meme avec opt-in')
 finally:stop(p)
 x=subprocess.run([str(BIN),'-internal-pdf-probe',str(admin)],capture_output=True,timeout=4);assert x.returncode==125;ok('Invocation directe du worker hors namespaces refusee')
