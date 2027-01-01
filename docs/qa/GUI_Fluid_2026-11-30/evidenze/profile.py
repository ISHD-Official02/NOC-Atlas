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
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox']);
 for rev in ['r10','fluid']:
  js=(old if rev=='r10' else p/'app.js').read_text().split('window.selectMonitor=selectMonitor;')[0]
  c=b.new_context(viewport={'width':800,'height':1280},screen={'width':800,'height':1280},has_touch=True,is_mobile=True,user_agent='Mozilla/5.0 (Linux; Android 17; Test Tablet) AppleWebKit/537.36 Chrome/144.0.0.0 Safari/537.36');page=c.new_page();page.set_content(html);page.add_style_tag(content=css);f=fixture.replace('CODE',js).replace('window.T={view', "window.times=[];function timed(name,fn){return (...args)=>{const a=performance.now();try{return fn(...args)}finally{times.push([name,performance.now()-a])}}}filteredMonitors=timed('filtered',filteredMonitors);renderLatencySidebar=timed('sidebar',renderLatencySidebar);renderLatencySelectedHero=timed('hero',renderLatencySelectedHero);renderDestinationsPage=timed('destinations',renderDestinationsPage);syncDestinationSelectionUI=timed('selection',syncDestinationSelectionUI);renderDetail=timed('detail',renderDetail);window.T={view");page.evaluate(f,{});page.evaluate('T.render(0)');page.wait_for_timeout(200)
  for i in range(1,4):print(rev,page.evaluate("(i)=>{times.length=0;let a=performance.now();T.render(i);let b=performance.now();void document.body.offsetHeight;return {times,render:b-a,layout:performance.now()-b,body:document.body.className,visible:getComputedStyle(document.getElementById('rightDock')).display}}",i),flush=True);page.wait_for_timeout(100)
  c.close()
 b.close()
