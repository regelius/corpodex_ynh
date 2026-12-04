"""Server-owned language, initialization atomicity, and session replacement."""
import pathlib,tempfile,subprocess,urllib.request
from dev2_api import BIN,Client,PASS,start,stop,ok
with tempfile.TemporaryDirectory(prefix='cdx-dev11-lang-') as td:
 p=pathlib.Path(td);d=p/'data';d.mkdir();args=[str(BIN),'-data',str(d),'-init-owner','owner','-init-language']
 x=subprocess.run(args+['xx'],input=(PASS+'\n').encode(),capture_output=True);assert x.returncode!=0 and not (d/'corpodex.sqlite').exists();ok('Invalid initial language rejected before database creation')
 subprocess.run(args+['en'],input=(PASS+'\n').encode(),check=True,stdout=subprocess.DEVNULL)
 x=subprocess.run(args+['fr'],input=(PASS+'\n').encode(),capture_output=True);assert x.returncode!=0
 proc=start(d,18912,initialize=False)
 try:
  def login_page():return urllib.request.urlopen('http://127.0.0.1:18912/',timeout=5).read().decode()
  page=login_page();assert 'lang="en"' in page and 'Sign in' in page and 'owner' not in page;c=Client(18912);c.login();prefs=c.req('preferences');assert prefs['language']=='en';ok('English login and profile initialized together; duplicate owner cannot change language')
  c.req('preferences','PATCH',{**prefs,'language':'fr'});page=login_page();assert 'lang="fr"' in page and 'Se connecter' in page;ok('Language preference follows owner across unauthenticated login pages')
  # The current session can replace itself even at the limit. A new browser
  # remains denied and no extra sessions are created.
  clients=[c];
  for _ in range(31):
   t=Client(18912);t.login();clients.append(t)
  assert len(c.req('sessions'))==32;Client(18912).login(status=429);c.login();assert len(c.req('sessions'))==32;ok('Session ceiling enforced without blocking replacement of current session')
 finally:stop(proc)
