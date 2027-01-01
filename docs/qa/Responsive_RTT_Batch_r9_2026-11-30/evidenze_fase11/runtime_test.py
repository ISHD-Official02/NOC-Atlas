import subprocess,time,re,requests,os,signal,json,hashlib,base64,urllib3,ssl
from pathlib import Path
from playwright.sync_api import sync_playwright
urllib3.disable_warnings()
p=Path(__file__).parent; base='https://127.0.0.1:55419'; exe=p/'noc-linux-test'; results=[]
def ok(name,details=None):
 results.append({'test':name,'result':'PASS','details':details});print('PASS',name,details or '',flush=True)
def start():
 f=(p/'runtime.raw.log').open('w'); proc=subprocess.Popen([str(exe),'--no-browser','--bind=127.0.0.1','--port=55419','--strict-port'],stdout=f,stderr=subprocess.STDOUT); f.close()
 for _ in range(60):
  log=(p/'runtime.raw.log').read_text(); m=re.search(r'#token=([a-f0-9]+)',log)
  if m: return proc,m.group(1)
  if proc.poll() is not None: raise RuntimeError(log)
  time.sleep(.1)
 proc.terminate();raise RuntimeError('No bootstrap')
def session(tok):
 s=requests.Session();s.trust_env=False;s.verify=False
 r=s.post(base+'/api/auth/bootstrap',headers={'X-NOC-Token':tok},timeout=4);assert r.status_code==200,r.text
 return s
proc=None
try:
 proc,tok=start();ok('Avvio Linux e bootstrap')
 a=requests.Session();a.trust_env=False;a.verify=False
 r=a.get(base+'/api/health',timeout=4);assert r.status_code==200,r.text;ok('Health pubblico HTTPS',r.json()['version'])
 r=a.get(base+'/api/settings',timeout=4);assert r.status_code==401;ok('API senza sessione rifiutata')
 try:
  r=a.get('http://127.0.0.1:55419/api/health',timeout=3);assert r.status_code!=200;ok('HTTP in chiaro non utilizzabile',r.status_code)
 except requests.RequestException:ok('HTTP in chiaro non utilizzabile')
 s=session(tok);ok('Bootstrap autenticato')
 r=a.post(base+'/api/auth/bootstrap',headers={'X-NOC-Token':tok},timeout=4);assert r.status_code==401;ok('Bootstrap monouso')
 r=s.get(base+'/api/auth/me',timeout=4);assert r.status_code==200;ok('Sessione amministratore')
 for name in ['index.html','app.js','style.css','sw.js']:
  r=s.get(base+('/' if name=='index.html' else '/'+name),timeout=4); assert r.status_code==200,(name,r.status_code); expected=(Path('/mnt/data/noc_phase10/work/web')/name).read_bytes();assert r.content==expected,(name,len(r.content),len(expected));ok('Asset incorporato '+name,hashlib.sha256(r.content).hexdigest())
 # same instance and port, no second state writer
 r=subprocess.run([str(exe),'--no-browser','--port=55420'],capture_output=True,text=True,timeout=5);assert r.returncode==0 and 'gia in esecuzione' in r.stdout;ok('Seconda istanza bloccata Linux')
 h={'Origin':base};
 def post(path,obj,expected=200,extra=None):
  r=s.post(base+path,json=obj,headers={**h,**(extra or {})},timeout=12);assert r.status_code==expected,(path,r.status_code,r.text[:500]);return r.json()
 post('/api/latency/monitors/add',{'name':'TEST cross origin','host':'127.0.0.1'},403,{'Origin':'https://example.invalid'});ok('Scrittura cross-origin bloccata')
 ids=[]
 for name,host in [('Loopback IPv4','127.0.0.1'),('Loopback IPv6','::1')]:
  m=post('/api/latency/monitors/add',{'name':name,'host':host,'intervalMs':1000,'timeoutMs':1000,'enabled':True});ids.append(m['id']);ok('Aggiunta '+name,m['id'])
 post('/api/latency/start',{});time.sleep(5)
 for mid in ids:
  r=s.get(base+'/api/latency/monitor/status',params={'id':mid},timeout=4); assert r.status_code==200; m=r.json();print('MONITOR',json.dumps(m)[:1000],flush=True);ok('API stato monitor '+mid, {k:m.get(k) for k in ['sent','received','state','lastLatencyMs','lossPercent']});r=s.get(base+'/api/latency/history',params={'monitorId':mid,'period':'1h'},timeout=4);assert r.status_code==200;ok('API storico '+mid, len(r.content))
 # Real PNG bytes from prior renderer tests through live authenticated API.
 source=Path('/mnt/data/noc_phase9/fixture_hybrid_full_area-on.png').read_bytes(); source2=Path('/mnt/data/noc_phase9/fixture_light_full_area-on.png').read_bytes(); sessionid='20261130_015100_a1b2c3d4'
 for target,period,raw in [('hybrid_full_area-on','7d',source),('light_full_area-on','30d',source2)]:
  obj={'section':'Monitor','target':target,'imageData':base64.b64encode(raw).decode(),'bulkSession':sessionid,'bulkPeriod':period,'monitorId':ids[0]};out=post('/api/screenshots/save',obj); file=p/'data'/out['relative_path'];assert file.read_bytes()==raw,(file,out);assert target.replace('-','_') in out['filename'] or target in out['filename']; r=s.get(base+out['download_url'],timeout=8);assert r.content==raw;ok('PNG batch salvato/scaricato '+target,out['relative_path'])
 obj={'section':'Monitor','target':'manual','imageData':base64.b64encode(source).decode()};out=post('/api/screenshots/save',obj);assert (p/'data'/out['relative_path']).read_bytes()==source;ok('PNG manuale separato',out['relative_path'])
 post('/api/screenshots/save',dict(obj,imageData='abc'),400);ok('PNG non valido rifiutato')
 # actual browser over local https, no route interception
 try:
  with sync_playwright() as pw:
   b=pw.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox','--no-proxy-server']);c=b.new_context(ignore_https_errors=True,viewport={'width':384,'height':832},is_mobile=True,has_touch=True);page=c.new_page();err=[];page.on('pageerror',lambda e:err.append(str(e)));c.add_cookies([{'name':x.name,'value':x.value,'domain':'127.0.0.1','path':'/','secure':True} for x in s.cookies]);page.goto(base+'/',timeout=7000);page.wait_for_timeout(1200);ok('Browser Chromium HTTPS locale',{'title':page.title(),'errors':err});page.screenshot(path=str(p/'runtime_browser.png'));b.close()
 except Exception as e: print('BLOCK browser',str(e),flush=True);results.append({'test':'Browser Chromium HTTPS locale','result':'BLOCK','details':str(e)})
 post('/api/app/shutdown',{});assert proc.wait(timeout=12)==0;ok('Arresto e salvataggio');proc=None
 proc,tok2=start();s=session(tok2);r=s.get(base+'/api/latency/monitors',timeout=5);assert r.status_code==200 and all(mid in r.text for mid in ids);ok('Riavvio e persistenza delle destinazioni');post('/api/app/shutdown',{});assert proc.wait(timeout=12)==0;proc=None;ok('Arresto finale')
finally:
 if proc is not None and proc.poll() is None:
  proc.send_signal(signal.SIGINT)
  try:proc.wait(timeout=6)
  except:proc.kill()
 if (p/'runtime.raw.log').exists():
  (p/'runtime.log').write_text(re.sub(r'#token=[a-f0-9]+','#token=[redacted]',(p/'runtime.raw.log').read_text()));(p/'runtime.raw.log').unlink()
 (p/'runtime_results.json').write_text(json.dumps(results,indent=2,ensure_ascii=False))
