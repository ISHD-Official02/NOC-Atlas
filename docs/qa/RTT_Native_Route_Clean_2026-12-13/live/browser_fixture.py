from pathlib import Path
from playwright.sync_api import sync_playwright
from bs4 import BeautifulSoup
import json,os
root=Path(__file__).parent
p=Path(os.environ['ATLAS_SOURCE'])/'web'
src=(p/'app.js').read_text();src=src[:src.index('window.selectMonitor=selectMonitor;')]
soup=BeautifulSoup((p/'index.html').read_text(),'html.parser')
for x in soup.select('script,link'):x.decompose()
html=str(soup);css=(p/'style.css').read_text()
fixture='''(cfg)=>{const storage=new Map([['nocUiTheme','deepblue']]);const localStorage={get length(){return storage.size},key(i){return [...storage.keys()][i]},getItem(k){return storage.get(k)??null},setItem(k,v){storage.set(k,String(v));},removeItem(k){storage.delete(k)}};const sessionStorage={removeItem(){},getItem(){return null},setItem(){}};\n'''+src+'''
settings={language:'it',uiTheme:'deepblue',highLatencyMs:150,layoutMode:'Comfortable',defaultLatencyIntervalSec:30};
monitors=[];selectedMonitor='';currentView='dashboard';authState={authenticated:true,role:'admin'};
const calls=[];api=async(path)=>path.includes('/mtr/report')?'test report':[];post=async()=>({ok:true});
authenticatedDownload=async(path)=>{calls.push(path)};
const target=(id,ip,ttl,cycles)=>({id,name:id,target:ip,group:'QA',status:{target:ip,targetIp:ip,confirmedFinalHop:ttl,finalHop:ttl,cycle:cycles,running:true,avgLatencyMs:41,avgLatencyMsExact:41,packetLoss:0,finalHopLoss:0,finalHopSent:cycles,finalHopReceived:cycles,endToEndMeasured:true,endToEndStatus:'OK',endToEndJitterSamples:cycles-1,endToEndAvgJitterMs:0,endToEndLastRttMs:41,routeChanges:2,hops:[{hop:1,ip:'192.0.2.254',sent:cycles,received:cycles,bestMs:0,avgMs:0,worstMs:1,lastMs:0,status:'OK',jitterAvailable:true,jitterMs:0},{hop:2,ip:'',sent:cycles,received:0,lossPercent:100,status:'NO REPLY'},{hop:ttl,ip,sent:cycles,received:cycles,lossPercent:0,bestMs:39,avgMs:41,worstMs:44,lastMs:41,status:'OK',jitterAvailable:true,jitterMs:1,isFinalHop:true,sessionCumulative:true}]}});
mtrOverview={total:2,running:2,activeId:'a',targets:[target('a','192.0.2.1',12,74705),target('b','2001:db8::1',6,100)]};
window.selectMTRHop=selectMTRHop;window.selectMTRTarget=selectMTRTarget;
initSidebarSections();initMobileNavigation();initRightDock();setSidebarMode(currentSidebarMode(),false);initSidebarResize();setRightDockMode(currentRightDockMode(),false);initRightDockResize();setControlPanelMode(currentControlPanelMode(),false);setUxMode(currentUxMode());wire();initNocResponsiveLiveDock();syncIntervalVisibility();syncGraphMotionSelect();
const resize=()=>{applyShellClasses();updateMobileViewportVars();applyMobileAppShellState();syncNocResponsiveLiveShell();scheduleChromeAndroidV1045NativeWinMTRV1088('fixture');};resize();window.addEventListener('resize',resize);
renderMTRTargets();switchView('dashboard');
window.T={view:switchView,audit:auditNavigationIntegrity,target:selectMTRTarget,theme:setTheme,resize,downloads:()=>calls.slice(),active:()=>currentView,route:()=>mtrOverview.targets,select:()=>selectedMtrHop};
}'''
profiles=[('notebook',1440,900,False,'desktop'),('phone-portrait',384,832,True,'chrome'),('phone-landscape',832,384,True,'chrome'),('tablet-portrait',800,1280,True,'chrome'),('tablet-landscape',1280,800,True,'chrome'),('tablet-portrait-edge-ua',800,1280,True,'edge'),('tablet-portrait-samsung-ua',800,1280,True,'samsung'),('phone-portrait-samsung-ua',384,832,True,'samsung')]
results=[]
with sync_playwright() as pw:
 browser=pw.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox','--disable-dev-shm-usage']); print('Engine',browser.version,flush=True)
 for name,w,h,mobile,ua_kind in profiles:
  ua=('Mozilla/5.0 (Linux; Android 17; '+('Mobile ' if 'phone' in name else '')+'Test) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/144.0.0.0 '+('EdgA/144.0.0.0 ' if ua_kind=='edge' else 'SamsungBrowser/27.0 ' if ua_kind=='samsung' else '')+'Safari/537.36') if mobile else 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/144.0.0.0 Safari/537.36'
  ctx=browser.new_context(viewport={'width':w,'height':h},screen={'width':w,'height':h},has_touch=mobile,is_mobile=mobile,user_agent=ua)
  page=ctx.new_page();errors=[];page.on('pageerror',lambda e: errors.append(str(e)));page.set_content(html);page.add_style_tag(content=css);page.evaluate(fixture,{'name':name});page.wait_for_timeout(150)
  assert page.locator('#view-reports,[data-view="reports"]').count()==0
  assert page.evaluate('T.audit()')==[]
  views=page.evaluate("[...new Set([...document.querySelectorAll('[data-view]')].map(e=>e.dataset.view))]")
  assert set(views)=={'dashboard','latency','destinations','mtr','events','settings','about'},views
  layouts=[]
  for v in views:
   if v in ['destinations','about'] and mobile: page.evaluate("T.view('settings')"); page.wait_for_timeout(100)
   options=page.locator(f'[data-view="{v}"]:visible'); chosen=None
   if mobile:
    for sel in [f'#mobileBottomNav [data-view="{v}"]:visible',f'.android-secondary-nav-grid [data-view="{v}"]:visible']:
     candidate=page.locator(sel)
     if candidate.count():
      box=candidate.first.bounding_box()
      if box and box['x']>=-1 and box['x']+box['width']<=w+1: chosen=candidate.first;break
   if chosen is None:
    for candidate in options.all():
     box=candidate.bounding_box()
     if box and box['x']>=-1 and box['x']+box['width']<=w+1 and box['y']<h and box['y']+box['height']>0: chosen=candidate;break
   if chosen is not None: chosen.click(timeout=3000); how='click'
   else: page.evaluate('(v)=>T.view(v)',v);how='switchView'
   page.wait_for_timeout(100)
   assert page.locator(f'#view-{v}').evaluate("el=>el.classList.contains('active') && el.getBoundingClientRect().width>0"),(name,v)
   metrics=page.evaluate("()=>({doc:document.documentElement.clientWidth,scroll:document.documentElement.scrollWidth,active:document.querySelector('.view.active').id})")
   assert metrics['active']=='view-'+v
   layouts.append(dict(view=v,method=how,**metrics))
  page.evaluate("T.view('reports')"); assert page.locator('#view-dashboard.active').count()==1
  page.evaluate("T.view('settings')"); assert page.locator('.android-secondary-nav-grid button').count()==2
  page.evaluate("T.view('destinations')")
  link=page.locator('#destExportCsvBtn'); assert link.get_attribute('data-auth-download')=='/api/latency/export/csv'
  link.evaluate('el=>el.click()');page.wait_for_timeout(50);assert '/api/latency/export/csv' in page.evaluate('T.downloads()')
  page.evaluate("T.view('events')")
  ev=page.locator('#view-events [data-href="/api/latency/events/export/txt"]');assert ev.get_attribute('data-auth-download')=='/api/latency/events/export/txt'
  ev.evaluate('el=>el.click()');page.wait_for_timeout(50);assert '/api/latency/events/export/txt' in page.evaluate('T.downloads()')
  page.evaluate("T.view('mtr'); T.target('a')");page.wait_for_timeout(300)
  assert page.locator('#mtrRows tr').count()==3
  assert page.locator('#mtrRows tr.target-hop').count()==1
  assert '74705' in page.locator('#mtrRows tr.target-hop').inner_text()
  assert 'NO REPLY' in page.locator('#mtrRows').inner_text()
  assert '74705' in page.locator('#mtrTargetLoss').inner_text()
  page.evaluate("T.target('b')");page.wait_for_timeout(300);assert '2001:db8::1' in page.locator('#mtrRows tr.target-hop').inner_text()
  page.evaluate("T.target('a')")
  if mobile:
   page.set_viewport_size({'width':h,'height':w});page.wait_for_timeout(300);assert page.evaluate('T.audit()')==[];assert page.locator('#view-mtr.active').count()==1
   page.set_viewport_size({'width':w,'height':h});page.wait_for_timeout(300)
  page.evaluate("T.view('settings')")
  for theme in ['hybrid','dark','light','deepblue','auto']:
   page.evaluate('(theme)=>T.theme(theme)',theme);page.wait_for_timeout(50);assert page.locator('#view-settings.active').count()==1
  page.evaluate("T.theme('deepblue'); T.view('dashboard')");page.wait_for_timeout(100)
  page.screenshot(path=str(root/(name+'.png')))
  assert not errors,errors
  results.append(dict(profile=name,viewport=[w,h],browser_engine='Chromium',ua_kind=ua_kind,views=layouts,rotation=mobile,theme_count=5,page_errors=errors,route_target_rows=1,download_dispatch=True))
  (root/'browser_results.json').write_text(json.dumps(results,indent=2));print('PASS',name,'views',len(views),'rotation',mobile,flush=True);ctx.close()
 browser.close()
print('PASS ALL',len(results),flush=True)
