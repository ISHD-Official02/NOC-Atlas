from pathlib import Path
from playwright.sync_api import sync_playwright
import re,json,os
base=Path(os.environ.get('NOC_WEB','/tmp/noc_signal_build/web'));out=Path(os.environ.get('NOC_QA_OUT','/tmp/signal_build_qa'));out.mkdir(exist_ok=True)
h=(base/'index.html').read_text();h=re.sub(r'<link rel="stylesheet"[^>]*>',lambda m:'<style>'+(base/'style.css').read_text()+'</style>',h);h=re.sub(r'<script[^>]+src=[^>]+></script>','',h)
js=(base/'app.js').read_text();js=re.sub(r'^bootstrapTokenSession\(\).+$','',js,flags=re.M);js=re.sub(r'^setInterval\(\(\)=>\{ if\(!document.hidden.*$','',js,flags=re.M)
mock='''<script>for(const k of ['localStorage','sessionStorage']){const d=new Map;Object.defineProperty(window,k,{value:{getItem:k=>d.has(k)?d.get(k):null,setItem:(k,v)=>d.set(k,String(v)),removeItem:k=>d.delete(k)}})}window.fetch=async()=>new Response('{}',{status:200,headers:{'Content-Type':'application/json'}});</script>'''
h=h.replace('</body>',mock+'<script>'+js.replace('</script>','<\\/script>')+'</script></body>')
results=[]
with sync_playwright() as p:
 b=p.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox','--disable-dev-shm-usage','--disable-gpu'])
 for theme in ['dark','light']:
  for name,w,ht in [('desktop',1486,1024),('phone_portrait',390,844),('phone_landscape',844,390),('tablet_portrait',834,1194),('tablet_landscape',1194,834),('phone_320',320,640)]:
   page=b.new_page(viewport={'width':w,'height':ht},is_mobile='phone' in name,has_touch='phone' in name or 'tablet' in name);errors=[];page.on('pageerror',lambda e:errors.append(str(e)))
   try:
    page.set_content(h,wait_until='domcontentloaded',timeout=12000)
    page.evaluate('''theme=>{settings={language:'it',highLatencyMs:150,defaultLatencyIntervalSec:30};document.body.classList.remove('theme-hybrid','theme-dark','theme-light');document.body.classList.add('theme-'+theme);currentView='latency';document.querySelectorAll('.view').forEach(e=>e.classList.toggle('active',e.id==='view-latency'));document.querySelector('#view-latency').classList.add('active');selectedMonitor='fixture';monitors=[{id:'fixture',name:'QA sintetico',intervalMs:30000}];setPrecisionPeriod('24h');applyResponsiveMode('qa');syncNocResponsiveLiveShell();}''',theme)
    page.wait_for_timeout(100)
    for variant in ['signal']:
     res=page.evaluate('''variant=>{const now=Date.now(),rows=Array.from({length:290},(_,i)=>{const t=now-(289-i)*300000;return {start:new Date(t).toISOString(),end:new Date(t+299999).toISOString(),sent:10,received:i===100?0:10,avgLatencyMs:i===100?0:3+Math.sin(i*.9),minLatencyMs:2,maxLatencyMs:i===30?367:i===160?258:6,maxLatencyAt:new Date(t+123456).toISOString(),status:i===100?'TIMEOUT':'UP',bucketTimeoutCount:i===100?10:0,firstTimeoutAt:i===100?new Date(t+30000).toISOString():undefined}});lastHistoryRows=rows;lastHistorySnapshot=null;lastHistoryWindow={maxLatencyMs:367};activeHistoryPeriod='24h';localStorage.setItem('nocMasterStyle','classic');drawHistoryCharts(rows,null,lastHistoryWindow);const r=document.querySelector('#detailMetricChart').getBoundingClientRect();const boxes=Object.fromEntries(['.shell','.main','#view-latency','#nocLiveLayout','.latency-detail-pane','.latency-single-page-panel','.chart-shell.pro-latency-chart','#detailMetricChart'].map(k=>{const e=document.querySelector(k),b=e?.getBoundingClientRect();return [k,b?{x:b.x,w:b.width,right:b.right}:null]}));const agg=precisionRows(rows,60),peak=agg.reduce((a,b)=>latencyRowMax(b)>latencyRowMax(a)?b:a);const marker=lastChartGeometry.peakMarkers.find(p=>p.value===367);let peakTip='';if(marker){showChartTooltip({clientX:r.left+marker.x,clientY:r.top+marker.y});peakTip=document.querySelector('#chartTooltip').textContent;hideChartTooltip();}return {peakTip,classes:document.body.className,boxes,width:r.width,height:r.height,docWidth:document.documentElement.scrollWidth,peaks:document.querySelector('#precisionPeaks').textContent,mode:document.querySelector('#precisionMode').textContent,peakTimestamp:masterPeakTime(peak),expected:Date.parse(rows[30].maxLatencyAt),style:document.querySelector('#masterStyle')===null&&document.querySelector('#setMasterStyle')===null?'signal':'unexpected',fillHidden:document.querySelector('#masterFill').hidden}}''',variant)
     peakTip=res.pop('peakTip');page.locator('.chart-shell.pro-latency-chart').scroll_into_view_if_needed();page.locator('.chart-shell.pro-latency-chart').screenshot(path=str(out/f'{theme}_{name}_{variant}.png'),timeout=5000)
     # actual handlers, not just direct render
     page.evaluate("document.querySelector('#precisionScale').click()")
     full=page.locator('#precisionMode').inner_text();page.evaluate("document.querySelector('#precisionScale').click()")
     page.evaluate("document.querySelector('#masterFocus').click()")
     page.wait_for_timeout(120)
     focused=page.evaluate("()=>({active:document.body.classList.contains('master-chart-focus'),rect:document.querySelector('.chart-shell.pro-latency-chart').getBoundingClientRect().toJSON()})")
     
     if name=='phone_landscape' and variant=='signal':page.screenshot(path=str(out/f'{theme}_focus_landscape.png'))
     page.keyboard.press('Escape');page.wait_for_timeout(50)
     if variant=='signal':
      page.evaluate("document.querySelector('#masterFill').click()")
      off=page.locator('#masterFill').inner_text();page.evaluate("document.querySelector('#masterFill').click()")
     else:off='N/A'
     ok=res['peakTimestamp']==res['expected'] and res['docWidth']<=w+1 and res['boxes']['#detailMetricChart']['right']<=w+1 and res['boxes']['#detailMetricChart']['x']>=-1 and res['style']==variant and '367' in res['peaks'] and 'completa' in full and focused['active'] and focused['rect']['x']<=12 and focused['rect']['width']>=w-30 and (variant=='classic' or 'OFF' in off) and 'Picco RAW: 367' in peakTip and not errors
     results.append(dict(theme=theme,name=name,variant=variant,errors=errors.copy(),ok=ok,full=full,focus=focused,fillOff=off,peakTip=peakTip,**res))
   except Exception as e:results.append(dict(theme=theme,name=name,error=str(e),errors=errors.copy(),ok=False))
   page.close()
 b.close()
(out/'browser.json').write_text(json.dumps(results,indent=2));print('PASS',sum(r['ok'] for r in results),'/',len(results));print(json.dumps([r for r in results if not r['ok']],indent=2))
