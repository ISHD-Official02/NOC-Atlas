from pathlib import Path
import os,json,statistics,hashlib
from bs4 import BeautifulSoup
from playwright.sync_api import sync_playwright
root=Path(__file__).parent
p=Path(os.environ.get('ATLAS_SOURCE',str(next(root.glob('*SOURCE')))))/'web'
old=Path(os.environ.get('ATLAS_R10_APP',str(root/'app.r10.js')))
soup=BeautifulSoup((p/'index.html').read_text(),'html.parser')
for tag in soup.select('script,link'):tag.decompose()
html=str(soup);css=(p/'style.css').read_text()
fixture='''(cfg)=>{const storage=new Map([['nocSidebarMode','compact'],['nocRightDockMode','expanded']]); const localStorage={get length(){return storage.size},key(i){return [...storage.keys()][i]},getItem(k){return storage.get(k)??null},setItem(k,v){storage.set(k,String(v));},removeItem(k){storage.delete(k)}}; const sessionStorage={removeItem(){},getItem(){return null},setItem(){}};
CODE
settings={language:'it',uiTheme:'hybrid',layoutMode:'Comfortable',defaultLatencyIntervalSec:30,performanceProfile:'Large Scale / 500+ Targets'};
monitors=Array.from({length:590},(_,i)=>({id:'m'+i,name:'Test '+String(i).padStart(3,'0'),host:'192.0.2.'+(i%250+1),group:'G'+i%4,state:'UP',lastLatencyMs:20+i%100,avgLatencyMs:20+i%100,lossPercent:0,jitterMs:2,uptimePercent:100,intervalMs:30000,healthScore:100,sent:30,received:30,lastCheck:'2026-11-30T12:00:00Z',history:[]})); selectedMonitor='m0';
currentView='latency';document.querySelectorAll('.view').forEach(v=>v.classList.toggle('active',v.id==='view-latency'));applyShellClasses();updateMobileViewportVars();applyMobileAppShellState();syncNocResponsiveLiveShell();
// Isolate list/UI work: no backend or history fetch in this microbenchmark.
renderHistoricalMonitor=async()=>{};window.T={view(v){currentView=v;document.querySelectorAll('.view').forEach(e=>e.classList.toggle('active',e.id==='view-'+v));},render(i){lastMonitorRenderAt=0;for(let j=0;j<59;j++){let m=monitors[(i*59+j)%590];m.lastLatencyMs+=0.1;}renderMonitors();},open(){setNocResponsiveLiveDock(true,'monitor')},close(){setNocResponsiveLiveDock(false)},count(){return [$('#sentinelMonitorList').querySelectorAll('article').length,$('#destinationsManagerList').querySelectorAll('article').length]},select(){toggleDestinationSelection('m3',true)},sort(){ $('#destManagerSort').value='latency';renderDestinationsPage(); },filter(){ $('#destManagerSearch').value='Test 003';renderDestinationsPage(); },clear(){ $('#destManagerSearch').value='';renderDestinationsPage(); },remove(){monitors=monitors.filter(m=>m.id!=='m3');renderDestinationsPage();},selection(){return [...selectedDestinationIds]},setAll(){selectedDestinationIds=new Set(monitors.map(m=>m.id));syncDestinationSelectionUI();},empty(){monitors=[];renderDestinationsPage();}};
}'''
result=[]
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox']);print('Chromium',b.version,flush=True)
 for name,w,h,mobile in [('tablet-portrait',800,1280,True),('tablet-landscape',1280,800,True),('desktop',1440,900,False),('phone',390,844,True)]:
  for rev in ['r10','fluid']:
   js=(old if rev=='r10' else p/'app.js').read_text().split('window.selectMonitor=selectMonitor;')[0]
   c=b.new_context(viewport={'width':w,'height':h},screen={'width':w,'height':h},has_touch=mobile,is_mobile=mobile,user_agent='Mozilla/5.0 (Linux; Android 17; Test Tablet) AppleWebKit/537.36 Chrome/144.0.0.0 Safari/537.36' if mobile else 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/144.0.0.0 Safari/537.36');page=c.new_page();page.set_content(html);page.add_style_tag(content=css);page.evaluate(fixture.replace('CODE',js),{});page.evaluate('T.render(0)');page.wait_for_timeout(100)
   client=c.new_cdp_session(page);client.send('Performance.enable');
   def metrics():return {m['name']:m['value'] for m in client.send('Performance.getMetrics')['metrics']}
   for view in ['latency','destinations']:
    page.evaluate('(v)=>T.view(v)',view);page.evaluate('T.render(0)');page.wait_for_timeout(100)
    before=metrics();r=page.evaluate('''async()=>{const out=[];let added=0,removed=0;const obs=new MutationObserver(records=>{for(const r of records){added+=r.addedNodes.length;removed+=r.removedNodes.length}});obs.observe(document.body,{childList:true,subtree:true});let list=document.querySelector('#'+(document.querySelector('#view-destinations.active')?'destinationsManagerList':'sentinelMonitorList'));let stable=list.querySelector('article:nth-of-type(200)');for(let i=1;i<=5;i++){await new Promise(r=>requestAnimationFrame(r));const t=performance.now();T.render(i);void document.body.offsetHeight;out.push(performance.now()-t);}await new Promise(r=>requestAnimationFrame(r));obs.disconnect();return {ms:out,added,removed,counts:T.count(),stable:stable?stable.isConnected:null}}''');after=metrics();r.update(name=name,rev=rev,view=view,median=statistics.median(r['ms']),task_ms=(after['TaskDuration']-before['TaskDuration'])*1000,script_ms=(after['ScriptDuration']-before['ScriptDuration'])*1000,layout_ms=(after['LayoutDuration']-before['LayoutDuration'])*1000,heap_bytes=after['JSHeapUsedSize']);result.append(r);print(name,rev,view,r,flush=True)
   page.evaluate('T.select()');assert page.locator('#destinationsManagerList input[value=m3]').is_checked();page.evaluate('T.sort()');assert page.locator('#destinationsManagerList article').count()==590;page.evaluate('T.filter()');assert page.locator('#destinationsManagerList article').count()==1;page.evaluate('T.clear()');assert page.locator('#destinationsManagerList article').count()==590;page.evaluate('T.setAll()');assert len(page.evaluate('T.selection()'))==590;page.evaluate('T.remove()');assert page.locator('#destinationsManagerList article').count()==589;assert len(page.evaluate('T.selection()'))==589;page.evaluate('T.empty()');assert page.locator('#destinationsManagerList article').count()==0;print('PASS filters, selection, sort, deletion, empty',name,rev,flush=True);c.close()
 b.close()
(root/'benchmark.json').write_text(json.dumps(result,indent=2))
