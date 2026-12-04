"""Target-only: actual Unix listener through an inherited systemd-style FD.
No external HTTP or SSH access. The caller must be a no-CGO target build.
"""
import http.client,json,os,pathlib,socket,subprocess,sys,tempfile,time
from dev2_api import BIN,PASS,stop
HOST='corpodex.example.org';ORIGIN='https://'+HOST
class UnixHTTP(http.client.HTTPConnection):
 def __init__(self,path):super().__init__(HOST,timeout=10);self.socket_path=str(path)
 def connect(self):self.sock=socket.socket(socket.AF_UNIX,socket.SOCK_STREAM);self.sock.settimeout(self.timeout);self.sock.connect(self.socket_path)
with tempfile.TemporaryDirectory(prefix='corpodex-target-') as td:
 root=pathlib.Path(td);data=root/'data';path=root/'app.sock';subprocess.run([str(BIN),'-data',str(data),'-init-owner','owner'],input=(PASS+'\n').encode(),check=True)
 listener=socket.socket(socket.AF_UNIX,socket.SOCK_STREAM);listener.bind(str(path));listener.listen(32);os.chmod(path,0o660)
 fd=listener.fileno();wrapper='import os,sys; f=int(sys.argv[1]); os.dup2(f,3,inheritable=True); e=os.environ.copy(); e.update(LISTEN_PID=str(os.getpid()),LISTEN_FDS="1"); os.execve(sys.argv[2],sys.argv[2:],e)'
 p=subprocess.Popen([sys.executable,'-c',wrapper,str(fd),str(BIN),'-data',str(data),'-systemd-socket','-origin',ORIGIN,'-prefix','/corpodex'],pass_fds=(fd,),stdout=subprocess.PIPE,stderr=subprocess.STDOUT);listener.close();cookie='';csrf=''
 def req(route,method='GET',body=None,status=200,extra=None):
  c=UnixHTTP(path);headers={'Host':HOST,'Origin':ORIGIN,'Cookie':cookie,'X-CSRF-Token':csrf,**(extra or {})};b=None
  if body is not None:b=json.dumps(body).encode();headers['Content-Type']='application/json'
  try:c.request(method,route,b,headers);r=c.getresponse();data=r.read();assert r.status==status,(r.status,data);return data,r.getheaders()
  finally:c.close()
 try:
  for _ in range(50):
   if p.poll() is not None:raise RuntimeError(p.stdout.read().decode())
   try:req('/corpodex/');break
   except OSError:time.sleep(.1)
  req('/corpodex/api/v1/snapshot',status=401);req('/api/v1/snapshot',status=404)
  data,headers=req('/corpodex/api/v1/login','POST',{'username':'owner','password':PASS});v=next(x for k,x in headers if k.lower()=='set-cookie');assert 'Secure' in v and 'HttpOnly' in v and 'Path=/corpodex/' in v;cookie=v.split(';')[0]
  csrf=json.loads(req('/corpodex/api/v1/session')[0])['csrf'];req('/corpodex/api/v1/companies','POST',{'name':'Unix socket'},extra={'Origin':'https://evil.example.org'},status=403);req('/corpodex/api/v1/companies','POST',{'name':'Unix socket'});assert json.loads(req('/corpodex/api/v1/snapshot')[0])['companies'][0]['name']=='Unix socket';print('OK Target Unix socket, HTTPS origin, prefix, cookies and authorization')
 finally:stop(p)
