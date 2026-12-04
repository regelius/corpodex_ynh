"""Exercise native hooks against a disposable shim of YunoHost/systemd.
Actual Corpodex target binary, Unix sockets, SQLite, DAC (nobody/nogroup), archive
contents and hook shell logic. NO native YunoHost or systemd PID1 qualification.
Only runs as root in an isolated CI/container. No system config or users modified.
"""
import os, pathlib, shutil, tempfile, subprocess, json, sqlite3, http.client, socket, time, sys, hashlib, re
ROOT=pathlib.Path(__file__).resolve().parents[2]; PKG=ROOT
PASS='Recette-Dev6-Only-Password!'; NEW='Recette-Dev6-New-Password!'; MARK='Recette-DoNot-Log-Secret!'
LAUNCH=r'''import os,sys,socket,subprocess,pathlib,time,signal
root=pathlib.Path(os.environ['CDX_HARNESS']); state=root/'runtime.json'; sock=root/'run/corpodex.sock'
import json
wrap='import os,sys; f=int(sys.argv[1]); os.dup2(f,3,inheritable=True); e=os.environ.copy(); e.update(LISTEN_PID=str(os.getpid()),LISTEN_FDS="1"); os.execve(sys.argv[2],sys.argv[2:],e)'
def live(pid):
 try:
  x=pathlib.Path('/proc')/str(pid); return (x/'stat').read_text().split(') ')[1][0]!='Z' and str(root) in (x/'cmdline').read_bytes().decode(errors='replace')
 except (OSError,IndexError):return False
def stop():
 if state.exists():
  pid=json.loads(state.read_text())['pid']
  if live(pid):
   os.kill(pid,signal.SIGTERM)
   for _ in range(100):
    if not live(pid):break
    time.sleep(.05)
   else:raise SystemExit('Fixture backend did not stop')
  state.unlink(missing_ok=True)
 sock.unlink(missing_ok=True)
args=sys.argv[1:]; a=args[0]
if a=='stop':stop()
elif a=='is-active':
 if not state.exists():raise SystemExit(1)
 raise SystemExit(0 if live(json.loads(state.read_text())['pid']) and sock.exists() else 1)
elif a=='start':
 if state.exists() and live(json.loads(state.read_text())['pid']):raise SystemExit(0)
 stop();l=socket.socket(socket.AF_UNIX,socket.SOCK_STREAM);l.bind(str(sock));l.listen(32);os.chmod(sock,0o660)
 fd=l.fileno(); domain=os.environ['domain']; prefix=os.environ['path'].rstrip('/')
 bin=os.environ['install_dir']+'/corpodex'; data=os.environ['data_dir']+'/instance'
 with open(root/'backend.log','ab') as log:
  p=subprocess.Popen([sys.executable,'-c',wrap,str(fd),bin,'-data',data,'-systemd-socket','-origin','https://'+domain,'-prefix',prefix],pass_fds=(fd,),stdout=log,stderr=subprocess.STDOUT,user='nobody',group='nogroup',extra_groups=[],start_new_session=True)
 l.close();state.write_text(json.dumps({'pid':p.pid}));time.sleep(.1)
elif a in ('daemon-reload','enable','disable','reload-or-restart'):pass
else:raise SystemExit('Unexpected systemctl '+str(args))
'''
HELPERS=r'''# Native helper shims; do not install on a real YunoHost machine.
ynh_die() { echo "$*" >&2; exit 1; }
ynh_print_info() { echo "$*"; }
ynh_script_progression() { echo "$*"; }
ynh_abort_if_errors() { set -e; }
ynh_app_setting_get() { local n=${1#--key=}; printf '%s\n' "${!n}"; }
ynh_app_config_run() { "run__$1"; }
ynh_safe_rm() { [[ "$1" == "$CDX_HARNESS/"* ]] || exit 99; rm -rf -- "$1"; }
ynh_config_add() {
 local name=${1#--template=} dest=${2#--destination=}
 python3 "$CDX_HARNESS/render.py" "$CDX_CONF/$name" "$dest" "$app" "$domain" "$path" "$prefix" "$install_dir" "$data_dir"
}
ynh_config_add_systemd() { ynh_config_add --template=systemd.service --destination="$CDX_HARNESS/etc/systemd/system/$app.service"; }
ynh_config_remove_systemd() { ynh_safe_rm "$CDX_HARNESS/etc/systemd/system/$app.service"; }
ynh_config_add_nginx() {
 if [[ "${CDX_FAIL_NGINX:-0}" == 1 ]]; then ynh_die 'Injected configuration failure'; fi
 ynh_config_add --template=nginx.conf --destination="$CDX_HARNESS/etc/nginx/conf.d/$domain.d/$app.conf"
}
ynh_config_remove_nginx() { ynh_safe_rm "$CDX_HARNESS/etc/nginx/conf.d/$domain.d/$app.conf"; }
ynh_config_change_url_nginx() { ynh_safe_rm "$CDX_HARNESS/etc/nginx/conf.d/$old_domain.d/$app.conf"; ynh_config_add_nginx; }
ynh_backup() { printf '%s\n' "$1" >> "$PWD/backup-paths.txt"; }
ynh_restore() {
 local p=$1
 [[ "$p" == "$CDX_HARNESS/"* ]] || exit 99
 [[ -e "$PWD/archive$p" ]] || ynh_die 'Archive path missing'
 rm -rf -- "$p"; cp -a -- "$PWD/archive$p" "$p"
}
'''
RENDER=r'''import sys,pathlib
src,dst,app,domain,path,prefix,inst,data=sys.argv[1:]
s=pathlib.Path(src).read_text()
vals={'APP':app,'DOMAIN':domain,'PATH':path,'PREFIX':prefix,'INSTALL_DIR':inst,'DATA_DIR':data}
for k,v in vals.items():s=s.replace('__'+k+'__',v)
s=s.replace('#root_path_only ','') if path=='/' else s.replace('#sub_path_only ','')
p=pathlib.Path(dst);p.parent.mkdir(parents=True,exist_ok=True);p.write_text(s)
'''
class UnixHTTP(http.client.HTTPConnection):
 def __init__(self,path):super().__init__('localhost',timeout=6);self.path=path
 def connect(self):self.sock=socket.socket(socket.AF_UNIX,socket.SOCK_STREAM);self.sock.settimeout(self.timeout);self.sock.connect(str(self.path))

def main():
 assert os.geteuid()==0,'Isolated root container required for DAC fixture'
 with tempfile.TemporaryDirectory(prefix='cdx-ynh-fixture-') as td:
  r=pathlib.Path(td);r.chmod(0o755);pkg=r/'package';pkg.mkdir();[shutil.copytree(PKG/n,pkg/n) for n in ('assets','conf','scripts')];shims=r/'bin';shims.mkdir();(r/'run').mkdir();(r/'etc/systemd/system').mkdir(parents=True);(r/'etc/nginx/conf.d').mkdir(parents=True)
  (r/'helpers').write_text(HELPERS);(r/'render.py').write_text(RENDER);(r/'service.py').write_text(LAUNCH)
  def shim(n,s):p=shims/n;p.write_text(s);p.chmod(0o755)
  shim('systemctl',f'#!/bin/bash\nexec {sys.executable} "{r}/service.py" "$@"\n')
  shim('yunohost','#!/bin/bash\n[[ "$1" == service ]]\n')
  shim('runuser','#!/bin/bash\n[[ "$1" == -u && "$2" == corpodex && "$3" == -- ]] || exit 99\nshift 3\nexec /usr/sbin/runuser -u nobody -- "$@"\n')
  shim('chown','#!/bin/bash\nargs=(); for x in "$@"; do case "$x" in root:corpodex) x=root:nogroup;; corpodex:corpodex) x=nobody:nogroup;; esac; args+=("$x"); done\nexec /usr/bin/chown "${args[@]}"\n')
  shim('install','#!/bin/bash\nargs=(); for x in "$@"; do [[ "$x" != corpodex ]] || x=nogroup; args+=("$x"); done\n# -o and -g are distinguished below\nfor ((i=1;i<${#args[@]};i++)); do if [[ "${args[i-1]}" == -o && "${args[i]}" == nogroup ]]; then args[i]=nobody; fi; done\nexec /usr/bin/install "${args[@]}"\n')
  # Rewrite only absolute system paths in disposable package copy. Test the actual hook bodies.
  for p in (pkg/'scripts').iterdir():
   s=p.read_text().replace('/usr/share/yunohost/helpers',str(r/'helpers')).replace('/etc/systemd/system',str(r/'etc/systemd/system')).replace('/etc/nginx/conf.d',str(r/'etc/nginx/conf.d')).replace('/run/$app.sock',str(r/'run')+'/$app.sock');p.write_text(s)
  for p in (pkg/'conf').iterdir():
   s=p.read_text().replace('/run/__APP__.sock',str(r/'run')+'/__APP__.sock');p.write_text(s)
  install=r/'installed/corpodex';data=r/'storage/corpodex';install.mkdir(parents=True);data.mkdir(parents=True);instance=data/'instance'
  env=dict(os.environ,PATH=str(shims)+':'+os.environ['PATH'],CDX_HARNESS=str(r),CDX_CONF=str(pkg/'conf'),app='corpodex',domain='corpodex.example.org',path='/corpodex',install_dir=str(install),data_dir=str(data),owner_login='owner',password=PASS)
  cookie=csrf=''; checks=0
  def ok(msg):
   nonlocal checks;checks+=1;print('OK',msg,flush=True)
  def hook(name,*,cwd=None,expect=True,extra=None,args=(),trace=False):
   p=subprocess.run(['bash',*(['-x'] if trace else []),str(pkg/'scripts'/name),*args],cwd=cwd or pkg/'scripts',env={**env,**(extra or {})},capture_output=True,timeout=90)
   out=(p.stdout+p.stderr).decode(errors='replace');assert PASS not in out and NEW not in out and MARK not in out, 'Secret leaked in hook trace'
   assert (p.returncode==0)==expect,(name,p.returncode,out[-8000:]);return out
  def req(route,method='GET',body=None,status=200):
   c=UnixHTTP(r/'run/corpodex.sock');headers={'Host':env['domain'],'Origin':'https://'+env['domain'],'Cookie':cookie,'X-CSRF-Token':csrf};b=None
   if body is not None:b=json.dumps(body).encode();headers['Content-Type']='application/json'
   try:
    c.request(method,env['path'].rstrip('/')+route,b,headers);a=c.getresponse();buf=a.read();assert a.status==status,(route,a.status,buf[:500]);return buf,{k.lower():v for k,v in a.getheaders()}
   finally:c.close()
  def login(password=PASS):
   nonlocal cookie,csrf;cookie=csrf='';_,h=req('/api/v1/login','POST',{'username':'owner','password':password});cookie=h['set-cookie'].split(';')[0];csrf=json.loads(req('/api/v1/session')[0])['csrf']
  def snapshot():return json.loads(req('/api/v1/snapshot')[0])
  def make_backup(name,core=False):
   b=r/name/'backup';b.mkdir(parents=True);(b.parent/'settings').symlink_to(pkg,target_is_directory=True)
   hook('backup',cwd=b,extra={'BACKUP_CORE_ONLY':'1' if core else '0'})
   # As in the real core, copy the declared code/configuration paths AFTER the hook returns.
   for line in (b/'backup-paths.txt').read_text().splitlines():
    p=pathlib.Path(line);dest=pathlib.Path(str(b/'archive')+line);dest.parent.mkdir(parents=True,exist_ok=True)
    if p.is_dir():shutil.copytree(p,dest)
    else:shutil.copy2(p,dest)
   return b
  def reset_cookie():
   nonlocal cookie,csrf;cookie=csrf=''
  def stop():subprocess.run([str(shims/'systemctl'),'stop','corpodex.socket','corpodex.service'],env=env,check=True,timeout=20)
  try:
   hook('install',trace=True);login();assert snapshot()['companies']==[];assert (install/'corpodex').stat().st_uid==0 and instance.stat().st_uid==65534 and instance.stat().st_mode&0o777==0o700
   p=subprocess.run(['/usr/sbin/runuser','-u','nobody','--','test','-w',str(install/'corpodex')]);assert p.returncode!=0
   ok('Installation hook, independent owner, root-owned immutable binary, private data, no password in trace')
   req('/api/v1/companies','POST',{'name':'Before backup','country':'France'});prefs=json.loads(req('/api/v1/preferences')[0]);req('/api/v1/preferences','PATCH',{'rev':prefs['rev'],'opacity':83});snap=snapshot()
   backup=make_backup('ordinary');assert (backup/'corpodex-native/native-manifest.json').is_file();assert not (backup/'corpodex-native/corpodex.sqlite-wal').exists()
   reset_cookie();login();assert snapshot()==snap;ok('Native backup hook builds immutable consistent snapshot and resumes service')
   req('/api/v1/companies','POST',{'name':'After backup'});changed=snapshot();hook('remove');assert instance.exists();shutil.rmtree(install);install.mkdir();hook('install',extra={'password':MARK,'owner_login':'other'},trace=True);reset_cookie();login();assert snapshot()==changed;ok('Remove/reinstall retains data and original owner, no password reassignment')
   hook('remove');shutil.rmtree(install);install.mkdir();hook('restore',cwd=backup);reset_cookie();login();assert snapshot()==snap;preserved=list(data.glob('.previous-*'));assert len(preserved)==1 and preserved[0].stat().st_uid==0 and preserved[0].stat().st_mode&0o777==0o700
   ok('Ordinary restore validates archive before replacing, retains previous data privately')
   # Restore archive corruption must not move any existing data.
   bad=make_backup('bad');(bad/'corpodex-native/corpodex.sqlite').write_bytes(b'corrupt');hook('remove');shutil.rmtree(install);install.mkdir();hook('restore',cwd=bad,expect=False);assert instance.exists();hook('install',extra={'password':MARK});reset_cookie();login();assert snapshot()==snap;ok('Corrupt snapshot rejected, existing data unchanged')
   # Capture pre-upgrade snapshot, then a late write. Force failure after final snapshot.
   safety=make_backup('safety',core=True);reset_cookie();login();req('/api/v1/companies','POST',{'name':'Late before upgrade'});late=snapshot();hook('upgrade',expect=False,extra={'CDX_FAIL_NGINX':'1'});assert (data/'.upgrade-rollback/native-manifest.json').exists();hook('remove');shutil.rmtree(install);install.mkdir();hook('restore',cwd=safety);reset_cookie();login();assert snapshot()==late and not (data/'.upgrade-rollback').exists();ok('Failed upgrade rollback uses final stopped snapshot, preserving late writes')
   hook('upgrade');reset_cookie();login();assert snapshot()==late and not (data/'.upgrade-rollback').exists();ok('Successful upgrade preserves state and releases rollback slot')
   old=env['domain'];env.update(domain='other.example.org',path='/');hook('change_url',extra={'old_domain':old});reset_cookie();login();assert snapshot()==late;assert not (r/f'etc/nginx/conf.d/{old}.d/corpodex.conf').exists();ok('Change domain/path reconfigures backend and retains data')
   hook('config',args=('check_instance',));reset_cookie();login();assert snapshot()==late;hook('config',args=('reset_owner',),expect=False,extra={'recovery_confirmation':'wrong','recovery_password':NEW,'recovery_reset_totp':'0'});reset_cookie();login();ok('Config diagnostic and rejected recovery confirmation')
   hook('config',args=('reset_owner',),trace=True,extra={'recovery_confirmation':'RECOVER','recovery_password':NEW,'recovery_reset_totp':'1'});reset_cookie();req('/api/v1/login','POST',{'username':'owner','password':PASS},status=401);login(NEW);assert snapshot()==late;ok('Config recovery changes password, revokes sessions and retains data without exposing secret')
   # Explicit architecture validation of both assets, no native ARM64 execution here.
   import tarfile,struct
   for arch,machine in [('amd64',62),('arm64',183)]:
    with tarfile.open(install/'assets'/f'corpodex-linux-{arch}.tar.gz') as t:assert len(t.getmembers())==1 and struct.unpack_from('<H',t.extractfile('corpodex').read(64),18)[0]==machine
   ok('Both architecture assets have the expected ELF machine')
   hook('remove');assert instance.exists() and not (r/'etc/systemd/system/corpodex.socket').exists();ok('Remove hook only removes app-specific units/config; data retained')
   print(f'{checks} controls passed; YunoHost/systemd helpers emulated, real target backend.',flush=True)
  finally:
   stop()
if __name__=='__main__':main()
