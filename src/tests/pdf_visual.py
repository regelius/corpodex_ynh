"""Visual PDF regression under the same isolated non-root runner as extraction."""
import ast, io, os, pathlib, tempfile, subprocess
from PIL import Image
from dev2_api import BIN,Client,stop,ok
from dev4_documents import upload
# Load the fixture builder and service starter without executing old suite.
f=pathlib.Path(__file__).with_name('dev8_pdf.py');mod=ast.parse(f.read_text());mod.body=[x for x in mod.body if not isinstance(x,ast.With)];ns={'__file__':str(f)};exec(compile(mod,str(f),'exec'),ns);serve=ns['serve'];fixture_pdf=ns['fixture_pdf']
with tempfile.TemporaryDirectory(prefix='cdx-pdf-visual-') as td:
 root=pathlib.Path(td);root.chmod(0o755);nonroot=root/'user';nonroot.mkdir();admin=root/'root';admin.mkdir()
 p=serve(nonroot,18910,True)
 try:
  c=Client(18910);c.login();d=c.req('docs','POST',{'name':'Visual PDF','kind':'CV'});data=fixture_pdf();rev=upload(c,d,'test.pdf',data);assert rev==1
  base='docs/'+d['id']+'/pdf-page?version=1&page='
  Client(18910).req(base+'1',status=401);ok('Visual PDF is authenticated')
  assert c.req('docs/'+d['id']+'/preview?version=1')['pdfVisual']
  raw=c.req(base+'1',raw=True);im=Image.open(io.BytesIO(raw));im.load();assert im.format=='PNG' and max(im.size)<=1600 and min(im.size)>0 and im.convert('L').getextrema()[0]<200,im.size
  dest=pathlib.Path(__file__).parents[1]/'docs/evidence/dev11/pdf-page.png';dest.parent.mkdir(exist_ok=True,parents=True);im.save(dest)
  ok('Page rasterized in restricted worker, valid bounded PNG with visible text')
  c.req(base+'2',status=422);c.req(base+'0',status=400);c.req(base+'10001',status=400);c.req(base+'1.5',status=400);ok('Out-of-range, fractional and missing pages refused')
  rev=upload(c,d,'bad.pdf',b'%PDF-1.4\n%%EOF\n');c.req('docs/'+d['id']+'/pdf-page?version=2&page=1',status=422);assert c.req(base+'1',raw=True)==raw;assert c.req('docs/'+d['id']+'/file?version=1',raw=True)==data;ok('Invalid new version does not affect old rendering or original bytes')
  rev=upload(c,d,'text.txt',b'text');c.req('docs/'+d['id']+'/pdf-page?version=3&page=1',status=400);ok('Non-PDF cannot enter PDF renderer')
 finally:stop(p)
 assert not list((nonroot/'staging').glob('pdf-root-*'));ok('Temporary sandbox roots cleaned')
 p=serve(admin,18911,False)
 try:
  c=Client(18911);c.login();d=c.req('docs','POST',{'name':'No sandbox','kind':'CV'});upload(c,d,'test.pdf',fixture_pdf());assert not c.req('docs/'+d['id']+'/preview?version=1')['pdfVisual'];c.req('docs/'+d['id']+'/pdf-page?version=1&page=1',status=503);ok('Render denied when sandbox cannot be activated')
 finally:stop(p)
 x=subprocess.run([str(BIN),'-internal-pdf-render',str(admin),'1'],capture_output=True,timeout=4);assert x.returncode==125;ok('Direct host invocation denied')
