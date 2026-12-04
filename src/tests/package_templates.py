"""Parse native Nginx and systemd templates in temporary directories only.
This is not installation or YunoHost integration qualification.
"""
import pathlib,subprocess,tempfile,tomllib,re,os,shutil
root=pathlib.Path(__file__).resolve().parents[2];pkg=root;bin=pathlib.Path(os.environ.get('CORPODEX_TEST_BIN',str(root/'src/bin/corpodex-local'))).resolve()
m=tomllib.loads((pkg/'manifest.toml').read_text());assert m['integration']['architectures']==['amd64','arm64'] and not m['integration']['sso'];assert m['resources']['permissions']['main']['auth_header']==False
assert (pkg/'manifest.toml').exists()
with tempfile.TemporaryDirectory(prefix='cdx-pkg-') as td:
 p=pathlib.Path(td);(p/'install').mkdir();(p/'data').mkdir();(p/'data/instance').mkdir();(p/'install/corpodex').symlink_to(bin)
 for prefix in ['', '/corpodex']:
  values={'APP':'corpodex-test','DOMAIN':'corpodex.example.org','PATH':prefix or '/','PREFIX':prefix,'INSTALL_DIR':str(p/'install'),'DATA_DIR':str(p/'data')}
  def render(n):
   s=(pkg/'conf'/n).read_text()
   if prefix:s=s.replace('#sub_path_only ','')
   else:s=s.replace('#root_path_only ','')
   for k,v in values.items():s=s.replace('__'+k+'__',v)
   assert not re.search(r'__[A-Z_]+__',s),s
   return s
  conf='pid '+str(p/'nginx.pid')+'; error_log stderr; events {} http { access_log off; client_body_temp_path '+str(p/'body')+'; proxy_temp_path '+str(p/'proxy')+'; fastcgi_temp_path '+str(p/'fastcgi')+'; uwsgi_temp_path '+str(p/'uwsgi')+'; scgi_temp_path '+str(p/'scgi')+'; server { listen 127.0.0.1:18800; server_name corpodex.example.org; '+render('nginx.conf')+' } }'
  (p/'nginx.conf').write_text(conf)
  subprocess.run(['nginx','-t','-p',td+'/', '-c',str(p/'nginx.conf')],check=True)
  service=p/'corpodex-test.service';sock=p/'corpodex-test.socket';service.write_text(render('systemd.service'));sock.write_text(render('systemd.socket'))
  subprocess.run(['systemd-analyze','verify',str(service),str(sock)],check=True)
  print('OK Nginx et systemd : syntaxe des modeles '+(prefix or '/')+', pas de lancement',flush=True)
