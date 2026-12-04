"""Local integration: real Nginx TLS + inherited Unix socket + target Go backend.
No external network, no modification of system configuration, no browser-policy bypass.
This is not a YunoHost installation or actual systemd isolation test.
"""
import http.client,json,os,pathlib,re,socket,ssl,subprocess,sys,tempfile,time
from dev2_api import BIN,PASS,stop
PKG=pathlib.Path(__file__).resolve().parents[2]
WRAPPER='import os,sys; f=int(sys.argv[1]); os.dup2(f,3,inheritable=True); e=os.environ.copy(); e.update(LISTEN_PID=str(os.getpid()),LISTEN_FDS="1"); os.execve(sys.argv[2],sys.argv[2:],e)'

def check(prefix,browser_check=None):
 with tempfile.TemporaryDirectory(prefix='cdx-nginx-') as td:
  root=pathlib.Path(td);data=root/'data';path=root/'app.sock'
  # Bind a free test port, use the loopback SAN and explicitly trust only this fixture certificate.
  with socket.socket() as reserve:
   reserve.bind(('127.0.0.1',0));port=reserve.getsockname()[1]
  host=f'127.0.0.1:{port}';origin='https://'+host
  subprocess.run(['openssl','req','-x509','-newkey','rsa:2048','-sha256','-nodes','-days','1','-subj','/CN=Corpodex local test','-addext','subjectAltName=IP:127.0.0.1','-keyout',str(root/'key.pem'),'-out',str(root/'cert.pem')],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
  context=ssl.create_default_context(cafile=str(root/'cert.pem'))
  subprocess.run([str(BIN),'-data',str(data),'-init-owner','owner'],input=(PASS+'\n').encode(),check=True,stdout=subprocess.DEVNULL)
  listener=socket.socket(socket.AF_UNIX,socket.SOCK_STREAM);listener.bind(str(path));listener.listen(32);os.chmod(path,0o660)
  fd=listener.fileno()
  cfg=(PKG/'conf/nginx.conf').read_text().replace('/run/__APP__.sock',str(path))
  cfg=cfg.replace('#sub_path_only ','') if prefix else cfg.replace('#root_path_only ','')
  cfg=cfg.replace('__PATH__',prefix or '/').replace('__PREFIX__',prefix)
  assert not re.search(r'__[A-Z_]+__',cfg)
  conf=f'''master_process off; daemon off; pid {root}/nginx.pid; error_log stderr; events {{}} http {{ access_log off; client_body_temp_path {root}/body; proxy_temp_path {root}/proxy; fastcgi_temp_path {root}/fastcgi; uwsgi_temp_path {root}/uwsgi; scgi_temp_path {root}/scgi; server {{ listen 127.0.0.1:{port} ssl; server_name 127.0.0.1; ssl_certificate {root}/cert.pem; ssl_certificate_key {root}/key.pem; {cfg} }} }}'''
  (root/'nginx.conf').write_text(conf)
  p=n=None;cookie='';csrf=''
  with open(root/'backend.log','wb') as backendlog,open(root/'nginx.log','wb') as nginxlog:
   try:
    p=subprocess.Popen([sys.executable,'-c',WRAPPER,str(fd),str(BIN),'-data',str(data),'-systemd-socket','-origin',origin,'-prefix',prefix],pass_fds=(fd,),stdout=backendlog,stderr=subprocess.STDOUT);listener.close()
    subprocess.run(['nginx','-t','-p',td+'/', '-c',str(root/'nginx.conf')],check=True,capture_output=True)
    n=subprocess.Popen(['nginx','-p',td+'/', '-c',str(root/'nginx.conf')],stdout=nginxlog,stderr=subprocess.STDOUT)
    def conn():return http.client.HTTPSConnection('127.0.0.1',port,context=context,timeout=10)
    def req(route,method='GET',body=None,status=200,extra=None):
     c=conn();headers={'Host':host,'Origin':origin,'Cookie':cookie,'X-CSRF-Token':csrf,**(extra or {})};b=None
     if body is not None:b=json.dumps(body).encode();headers['Content-Type']='application/json'
     try:c.request(method,route,b,headers);r=c.getresponse();data=r.read();assert r.status==status,(route,r.status,data[:200]);return data,{k.lower():v for k,v in r.getheaders()}
     finally:c.close()
    for _ in range(60):
     if p.poll() is not None or n.poll() is not None:raise RuntimeError('backend or proxy stopped')
     try:req(prefix+'/');break
     except (OSError,http.client.HTTPException):time.sleep(.1)
    else:raise RuntimeError('proxy not ready')
    if prefix: req(prefix,status=308);req('/api/v1/snapshot',status=404)
    req(prefix+'/api/v1/snapshot',status=401,extra={'Remote-User':'owner','YNH_USER':'owner','Authorization':'Bearer fake'});req(prefix+'/api/v1/snapshot',status=421,extra={'Host':'evil.example.org'})
    page,headers=req(prefix+'/');assert 'no-store' in headers['cache-control'] and 'frame-ancestors' in headers['content-security-policy'] and 'max-age' in headers['strict-transport-security'];assert b'login.js' in page
    req(prefix+'/login.js');req(prefix+'/api/v1/login','POST',{'username':'owner','password':PASS},status=403,extra={'Origin':'https://evil.example.org'})
    _,headers=req(prefix+'/api/v1/login','POST',{'username':'owner','password':PASS});v=headers['set-cookie'];assert 'Secure' in v and 'HttpOnly' in v and 'Path='+prefix+'/' in v and 'SameSite=Strict' in v,v;cookie=v.split(';')[0]
    csrf=json.loads(req(prefix+'/api/v1/session')[0])['csrf'];page,_=req(prefix+'/');assert b'repertoire.js' in page;req(prefix+'/repertoire.js');req(prefix+'/repertoire.css');legacy,_=req(prefix+'/?legacy=1');assert b'app.js' in legacy;req(prefix+'/app.js');req(prefix+'/api/v1/companies','POST',{'name':'bad csrf'},status=403,extra={'X-CSRF-Token':'wrong'});print('OK Nginx TLS '+(prefix or '/')+' : origine, hote, cookies, ressources, session, CSP et CSRF',flush=True)
    c=conn()
    try:
     c.request('GET',prefix+'/api/v1/stream',headers={'Host':host,'Cookie':cookie});r=c.getresponse();assert r.status==200 and r.getheader('Content-Type').startswith('text/event-stream');assert r.readline()==b'event: ready\n';assert r.readline()==b'data: {}\n';assert r.readline()==b'\n'
     req(prefix+'/api/v1/companies','POST',{'name':'Nginx TLS'});assert r.readline()==b'event: change\n';assert json.loads(req(prefix+'/api/v1/snapshot')[0])['companies'][0]['name']=='Nginx TLS'
    finally:c.close()
    print('OK Nginx TLS '+(prefix or '/')+' : flux SSE reel sans buffering et mise a jour SQLite',flush=True)
    req(prefix+'/api/v1/logout','POST',{});req(prefix+'/api/v1/snapshot',status=401);req(prefix+'/api/v1/stream',status=401);print('OK Nginx TLS '+(prefix or '/')+' : deconnexion et acces au flux refuse',flush=True)
    if browser_check:browser_check(origin,prefix,root)
   except Exception:
    for name in ['backend.log','nginx.log']:
     print(name,(root/name).read_text(errors='replace')[-6000:],file=sys.stderr)
    raise
   finally:
    if n:stop(n)
    if p:stop(p)
    listener.close()

if __name__=='__main__':
 for prefix in ['', '/corpodex']:check(prefix)
