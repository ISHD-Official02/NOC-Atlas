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
  for name,w,ht in [('desktop',1486,1024),('phone_portrait',390,844),('phone_landscape',844,390),('tablet_portrait',834,1194),('tablet_landscape',1194,834)]:
   page=b.new_page(viewport={'width':w,'height':ht},is_mobile='phone' in name,has_touch='phone' in name or 'tablet' in name);errors=[];page.on('pageerror',lambda e:errors.append(str(e)))
   page.set_content(h,wait_until='domcontentloaded',timeout=12000)
   page.evaluate('''theme=>{settings={language:'it',highLatencyMs:150,defaultLatencyIntervalSec:30};document.body.classList.remove('theme-hybrid','theme-dark','theme-light');document.body.classList.add('theme-'+theme);currentView='latency';document.querySelectorAll('.view').forEach(e=>e.classList.toggle('active',e.id==='view-latency'));document.querySelector('#view-latency').classList.add('active');selectedMonitor='fixture';monitors=[{id:'fixture',name:'QA sintetico',intervalMs:30000}];setPrecisionPeriod('24h');applyResponsiveMode('qa');syncNocResponsiveLiveShell();}''',theme)
   for period,hours in [('1h',1),('3h',3),('6h',6),('12h',12),('24h',24),('7d',168),('30d',720),('custom',17)]:
    res=page.evaluate('''([period,hours])=>{const end=Math.floor(Date.now()/1000)*1000-1000,start=end-hours*3600000,step=Math.max(30000,Math.floor(hours*3600000/290/30000)*30000),n=Math.floor((end-start)/step)+1;const rows=Array.from({length:n},(_,i)=>{const t=start+i*step,raw=step===30000,sent=step/30000,timeout=i===40,nd=i===65,peak=i===23;return {start:new Date(t).toISOString(),end:new Date(raw?t:Math.min(t+step-1,end)).toISOString(),sent:nd?0:sent,received:timeout||nd?0:sent,avgLatencyMs:timeout||nd?0:3+Math.sin(i*.9)*.3,minLatencyMs:2,maxLatencyMs:peak?367:6,maxLatencyAt:new Date(raw?t:t+Math.floor(step/2)).toISOString(),status:timeout?'TIMEOUT':nd?'N/D':'UP',bucketTimeoutCount:timeout?sent:0,bucketGapCount:nd?1:0,firstTimeoutAt:timeout?new Date(t).toISOString():undefined}});lastHistoryRows=rows;lastHistorySnapshot=null;lastHistoryWindow={maxLatencyMs:367};activeHistoryPeriod=period==='custom'?`custom-${start/1000}-${end/1000}`:period;setPrecisionPeriod(activeHistoryPeriod);drawHistoryCharts(rows,null,lastHistoryWindow);const r=document.querySelector('#detailMetricChart').getBoundingClientRect(),m=lastChartGeometry?.peakMarkers?.find(p=>p.value===367);let tip='';if(m){showChartTooltip({clientX:r.left+m.x,clientY:r.top+m.y});tip=document.querySelector('#chartTooltip').textContent;hideChartTooltip();}return {width:r.width,height:r.height,x:r.x,right:r.right,docWidth:document.documentElement.scrollWidth,legend:document.querySelector('#chartLegend').textContent,max:document.querySelector('#precisionPeaks').textContent,tip,peakAt:m?.at,expected:Date.parse(rows[23].maxLatencyAt),period:activeHistoryPeriod,rows:n}}''',[period,hours])
    page.locator('#detailMetricChart').scroll_into_view_if_needed();page.wait_for_timeout(120)
    pos=page.evaluate('''()=>{const c=$('#detailMetricChart'),r=c.getBoundingClientRect(),g=lastChartGeometry;return {x:r.left+g.padL+g.plotW*.45,y:Math.max(3,Math.min(innerHeight-4,r.top+g.top+12)),bound:c.dataset.tooltipReady==='1'}}''')
    page.mouse.move(pos['x'],pos['y']);page.wait_for_timeout(40)
    hover=page.evaluate('''()=>{const t=$('#chartTooltip'),c=getComputedStyle(t),r=t.getBoundingClientRect();return {shown:t.classList.contains('show')&&c.visibility==='visible'&&c.display!=='none'&&Number(c.opacity)===1,labels:['Bucket:','Campioni:','Media bucket:','Min/Max bucket:','Ultimo valido bucket:','Packet Loss RAW:'].every(k=>t.textContent.includes(k)),noMotion:c.transitionDuration==='0s'&&c.animationName==='none',fits:r.left>=-1&&r.top>=-1&&r.right<=innerWidth+1&&r.bottom<=innerHeight+1}}''')
    res['realMouse']=hover;res['bound']=pos['bound'];page.mouse.move(1,1)
    ok=pos['bound'] and all(hover.values()) and res['peakAt']==res['expected'] and '367' in res['max'] and 'Picco RAW: 367' in res['tip'] and res['docWidth']<=w+1 and res['right']<=w+1 and res['x']>=-1 and not errors
    results.append(dict(theme=theme,device=name,requested=period,ok=ok,errors=errors.copy(),**res))
   page.close()
 b.close()
(out/'interval_matrix.json').write_text(json.dumps(results,indent=2));print('PASS',sum(r['ok'] for r in results),'/',len(results));print(json.dumps([r for r in results if not r['ok']],indent=2))
