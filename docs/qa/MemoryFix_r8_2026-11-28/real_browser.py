from pathlib import Path
import subprocess, json, time, datetime as dt, re, hashlib, math, os, shutil, requests, urllib3
urllib3.disable_warnings()
from playwright.sync_api import sync_playwright
W=Path(os.environ.get('NOC_QA_ROOT','/tmp/noc_r7_work')); Q=W/'qa'
labels=['Bucket:','Campioni:','Media bucket:','Min/Max bucket:','Ultimo valido bucket:','Packet Loss RAW:']
# Identical seeded history in both isolated instances. No operational files used.
now=int(time.time())//30*30
seed=now-24*3600
iso=lambda t:dt.datetime.fromtimestamp(t,dt.timezone.utc).isoformat().replace('+00:00','Z')
def prepare(root):
 d=root/'data';shutil.rmtree(d,ignore_errors=True); (d/'history/monitors').mkdir(parents=True);(d/'settings').mkdir()
 (d/'settings.json').write_text(json.dumps(dict(language='it',uiTheme='dark',defaultLatencyIntervalSec=3,uiRefreshMs=1000,saveLatencyHistory=True,historyRetentionDays=30,performanceProfile='Realtime',maxConcurrentPings=4,graphPoints=300,dashboardAccessMode='local',dashboardHttpsEnabled=True)))
 (d/'monitors.json').write_text(json.dumps([dict(id='fixture',name='QA Loopback',host='127.0.0.1',intervalMs=3000,timeoutMs=1000,packetSize=32,mode='Auto',enabled=False)]))
 (d/'settings/latency_view_state.json').write_text(json.dumps(dict(selectedMonitorId='fixture',selectedPeriod='7d',animationMode='off')))
 with (d/'history/monitors/fixture_history.jsonl').open('w') as f:
  for i in range(2880):
   t=iso(seed+i*30); v=round(34+5*math.sin(i*.62)+2*math.cos(i*.13),2);ok=i%251!=0
   p=dict(time=t,sampleTimestamp=t,scheduledAt=t,sentAt=t,completedAt=t,monitorId='fixture',latency=round(v) if ok else 0,latencyExactMs=v if ok else 0,status='UP' if ok else 'TIMEOUT',sent=1,received=int(ok),lost=int(not ok),rawSampleVersion=1,icmpSent=True,icmpReceived=ok,timeoutAfterSend=not ok,intervalSec=30,loss=0 if ok else 100)
   if ok:p['receivedAt']=t
   f.write(json.dumps(p)+'\n')
def launch(root):
 prepare(root)
 p=subprocess.Popen([str(root/'NOCAtlas'),'--no-browser','--https-port=55391','--strict-port','--access-mode=local','--bind=127.0.0.1'],cwd=root,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,bufsize=1)
 try:
  for _ in range(80):
   line=p.stdout.readline()
   if not line and p.poll()!=None:raise RuntimeError('server exited')
   m=re.search(r'https://127\.0\.0\.1:\d+/#token=[A-Za-z0-9_-]+',line)
   if m:return p,m.group(0)
  raise RuntimeError('bootstrap URL not found')
 except: p.terminate();p.wait(timeout=10);raise

def geom(page):
 page.locator('#detailMetricChart').scroll_into_view_if_needed();page.wait_for_timeout(450)
 return page.evaluate('''()=>{const c=document.querySelector('#detailMetricChart'),r=c.getBoundingClientRect(),g=lastChartGeometry,q=lastChartPoints[Math.floor(lastChartPoints.length/2)];return {x:r.left+g.padL+g.plotW*(pointTimeMs(q)-g.domain.min)/(g.domain.max-g.domain.min),y:Math.max(3,Math.min(innerHeight-4,r.top+g.top+Math.min(35,(g.bottom-g.top)/2))),canvas:c.toDataURL(),registered:c.dataset.tooltipReady||'',points:lastChartPoints.length,period:g.period,end:g.domain.max,stats:['anaCurrent','anaAvg','anaMin','anaMax','anaLoss','anaJitter'].map(i=>document.getElementById(i)?.textContent)}}''')
def tooltip(page):return page.evaluate('''()=>{const t=document.querySelector('#chartTooltip'),c=getComputedStyle(t),r=t.getBoundingClientRect();return {shown:t.classList.contains('show')&&c.visibility==='visible'&&c.display!=='none'&&Number(c.opacity)===1,content:t.textContent,transition:c.transitionDuration,animation:c.animationName,bounds:[r.left,r.top,r.right,r.bottom],clipped:t.scrollHeight>t.clientHeight+1}}''')
def init_page(page,url):
 # Chromium direct loopback navigation is blocked in this environment. Load the
 # embedded HTML/CSS/JS from the actual local TLS server using requests, then
 # bridge API calls to the same server/session. Production scripts unmodified.
 origin=url.split('/#')[0]; token=url.split('#token=')[1]
 session=requests.Session();session.trust_env=False;session.verify=False
 auth=session.post(origin+'/api/auth/bootstrap',headers={'X-NOC-Token':token},timeout=5);auth.raise_for_status()
 def bridge(source,path,opts):
  assert path.startswith('/') and not path.startswith('//'),path
  resp=session.request(opts.get('method','GET'),origin+path,headers={**opts.get('headers',{}),'Origin':origin,'Referer':origin+'/'},data=opts.get('body'),timeout=8)
  return dict(status=resp.status_code,body=resp.text,ct=resp.headers.get('Content-Type','text/plain'))
 page.expose_binding('__qa_fetch',bridge)
 h=session.get(origin+'/').text;css=session.get(origin+'/style.css').text;js=session.get(origin+'/app.js').text
 h=re.sub(r'<link rel="stylesheet"[^>]*>',lambda m:'<style>'+css+'</style>',h)
 h=re.sub(r'<script[^>]+src=[^>]+></script>','',h)
 shim="""<script>for(const k of ['localStorage','sessionStorage']){const d=new Map;Object.defineProperty(window,k,{value:{getItem:k=>d.has(k)?d.get(k):null,setItem:(k,v)=>d.set(k,String(v)),removeItem:k=>d.delete(k)}})}window.fetch=async(path,o={})=>{const r=await window.__qa_fetch(String(path),{method:o.method||'GET',headers:o.headers||{},body:o.body||null});return new Response(r.body,{status:r.status,headers:{'Content-Type':r.ct}})};</script>"""
 page.set_content(h.replace('</body>',shim+'<script>'+js.replace('</script>','<\\/script>')+'</script></body>'),wait_until='domcontentloaded',timeout=20000)
 page.wait_for_function("typeof latencyViewStateLoaded!=='undefined'&&latencyViewStateLoaded&&monitors.length>0",timeout=25000)
 page.locator('.nav[data-view=latency]').click()
 page.wait_for_function("lastChartGeometry?.monitorId==='fixture'&&lastChartPoints.length>1&&currentView==='latency'",timeout=20000)

results={}; screenshots=[]
with sync_playwright() as pw:
 browser=pw.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox','--disable-dev-shm-usage','--disable-gpu'])
 for name in ['old','new']:
  proc,url=launch(W/('linux_'+name)); ctx=browser.new_context(ignore_https_errors=True,viewport={'width':1486,'height':1024}); page=ctx.new_page();errors=[];page.on('pageerror',lambda e:errors.append(str(e)))
  try:
   init_page(page,url);g=geom(page);page.mouse.move(g['x'],g['y']);page.wait_for_timeout(150);tip=tooltip(page)
   results[name]={'registered':g['registered'],'points':g['points'],'period':g['period'],'canvas_sha256':hashlib.sha256(g['canvas'].encode()).hexdigest(),'stats':g['stats'],'tooltip':tip,'errors':errors}
   print(name,g['registered'],g['points'],tip['shown'],tip['content'][:180],flush=True)
   page.screenshot(path=str(Q/f'{name}_real_hover.png'))
   if name=='old': assert tip['shown'] and g['registered'] and all(x in tip['content'] for x in labels),results[name]
   else:
    assert tip['shown'] and all(x in tip['content'] for x in labels) and not tip['clipped'] and tip['transition']=='0s' and tip['animation']=='none',tip
    assert results['old']['canvas_sha256']==results['new']['canvas_sha256'], 'canvas pixels differed'
    assert results['old']['stats']==results['new']['stats']
    # Pointer movement does not redraw; actual periodic API refresh keeps tooltip open.
    page.mouse.move(g['x']+8,g['y']+12);t2=tooltip(page);assert t2['shown'] and t2['bounds']!=tip['bounds']
    page.wait_for_timeout(2300);assert tooltip(page)['shown'];assert geom(page)['canvas']==g['canvas']
    # Real loopback monitoring and ordinary polling, no manual attach or renderer calls.
    page.evaluate("async()=>{await startMonitor('fixture')}")
    page.wait_for_function(f'lastChartGeometry.domain.max>{g["end"]}',timeout=30000)
    t3=tooltip(page); assert t3['shown'] and all(x in t3['content'] for x in labels),t3
    results['new']['live']={'before':g['end'],'after':page.evaluate('lastChartGeometry.domain.max'),'tooltip':t3,'pass':True}
    page.screenshot(path=str(Q/'new_real_live_hover.png'))
    page.evaluate("async()=>{await stopMonitor('fixture')}")
    # Normal UI period changes and focus mode; mouse, not programmatic tooltip invocation.
    checks=[]
    for period in ['15m','1h','3h','6h','12h','24h','7d','30d']:
     page.locator('#historyPeriod').select_option(period)
     page.wait_for_function('p=>lastChartGeometry?.period===p&&lastChartPoints.length>0',arg=period,timeout=20000)
     a=geom(page);page.mouse.move(a['x'],a['y']);page.wait_for_timeout(80);t=tooltip(page)
     checks.append(dict(period=period,shown=t['shown'],labels=all(x in t['content'] for x in labels),clipped=t['clipped']))
     assert t['shown'] and all(x in t['content'] for x in labels), (period,t)
    page.mouse.move(1,1);assert not tooltip(page)['shown']
    page.locator('#masterFocus').click();a=geom(page);page.mouse.move(a['x'],a['y']);page.wait_for_timeout(100);assert tooltip(page)['shown'];page.keyboard.press('Escape');page.wait_for_timeout(100)
    results['new']['periods']=checks;results['new']['focus']=True
    assert not errors,errors
  finally:
   ctx.close();proc.terminate();proc.wait(timeout=15)
 browser.close()
(Q/'real_browser.json').write_text(json.dumps(results,indent=2));print('PASS: embedded dashboard regression via HTTPS API bridge, canvas parity, Live loopback and eight periods')
