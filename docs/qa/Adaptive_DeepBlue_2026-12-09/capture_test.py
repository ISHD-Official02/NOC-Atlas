from pathlib import Path
from playwright.sync_api import sync_playwright
from bs4 import BeautifulSoup
import json,base64,io,hashlib
import numpy as np
from PIL import Image
root=Path(__file__).parent;p=Path(__import__('os').environ['ATLAS_SOURCE'])/'web';src=(p/'app.js').read_text();src=src[:src.index('window.selectMonitor=selectMonitor;')]
soup=BeautifulSoup((p/'index.html').read_text(),'html.parser')
for x in soup.select('script,link'):x.decompose()
html=str(soup);css=(p/'style.css').read_text()
fixture='''(cfg)=>{const storage=new Map([['nocPrecisionFull','1'],['nocMasterFill','0'],['nocUiTheme','hybrid']]);const localStorage={get length(){return storage.size},key(i){return [...storage.keys()][i]},getItem(k){return storage.get(k)??null},setItem(k,v){storage.set(k,String(v));},removeItem(k){storage.delete(k)}};const sessionStorage={removeItem(){},getItem(){return null},setItem(){}};\n'''+src+'''
settings={language:'it',uiTheme:'hybrid',highLatencyMs:150,layoutMode:'Comfortable',defaultLatencyIntervalSec:30};
monitors=[{id:'a',name:'Melbourne | Australia',host:'192.0.2.1',state:'UP',lastLatencyMs:306,intervalMs:30000,highLatencyMs:150,lossPercent:0,uptimePercent:100,healthScore:100,sent:30,received:30,mode:'auto'}];selectedMonitor='a';activeHistoryPeriod='24h';currentView='latency';
for(const v of document.querySelectorAll('.view'))v.classList.toggle('active',v.id==='view-latency');
for(const id of ['#themeMode','#setThemeMode'])$(id).value='hybrid';
setPrecisionPeriod(activeHistoryPeriod);applyShellClasses();updateMobileViewportVars();applyMobileAppShellState();
const base=Date.parse('2026-11-29T00:00:00Z'); const rows=Array.from({length:30},(_,i)=>{let z=306+i%5-2;return {start:new Date(base+i*30000).toISOString(),end:new Date(base+i*30000).toISOString(),avgLatencyExactMs:z,minLatencyExactMs:z,maxLatencyExactMs:z,received:1,sent:1,status:'HIGH LATENCY',lossPercent:0}});rows[15].maxLatencyExactMs=1050;
// Stub only unrelated live refresh/history source; production canvas, modal,
// theme and capture functions execute against the actual HTML/CSS.
window.__captures=[];window.__historyReads=[];
renderHistoricalMonitor=async (id,force,bulk)=>{window.__historyReads.push([id,activeHistoryPeriod]);lastHistoryRows=rows;lastHistorySnapshot=monitors[0];lastHistoryWindow={maxLatencyExactMs:1050};lastHistoryFetchKey=`${id}:${activeHistoryPeriod}`;drawHistoryCharts(rows,lastHistorySnapshot,lastHistoryWindow);};
post=async (path,req)=>{window.__captures.push({path,target:req.target,period:req.bulkPeriod,session:req.bulkSession,monitorId:req.monitorId,theme:screenshotResolvedTheme(),prefs:precisionPreferences(),geometry:{id:lastChartGeometry.monitorId,period:lastChartGeometry.period,ymax:lastChartGeometry.ymax},canvasData:$('#detailMetricChart').toDataURL('image/png'),imageData:req.imageData});return {ok:true,relative_path:req.target+'.png',size:req.imageData.length};};
wireBulkScreenshot();renderLatencySelectedHero('a');renderHistoricalMonitor('a',true,true);
window.T={open:openBulkScreenshotDialog,close:closeBulkScreenshotDialog,manual:captureFullSectionScreenshot,run:runBulkScreenshotJob,variants:bulkScreenshotVariants,counts:bulkScreenshotCounts,prefs:precisionPreferences,theme:currentUiTheme,state:()=>({view:currentView,monitor:selectedMonitor,period:activeHistoryPeriod,theme:currentUiTheme(),prefs:precisionPreferences(),busy:bulkScreenshotBusy,storage:[storage.get('nocPrecisionFull'),storage.get('nocMasterFill'),storage.get('nocUiTheme')]}),results:()=>bulkScreenshotResults}; T.open();
}'''
with sync_playwright() as pw:
 browser=pw.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox']);print('Chromium',browser.version,flush=True);results=[]
 for name,w,h,mobile in [('phone-portrait',384,832,True),('phone-landscape',832,384,True),('tablet-portrait',800,1280,True),('tablet-landscape',1280,800,True),('desktop',1440,900,False)]:
  ctx=browser.new_context(viewport={'width':w,'height':h},screen={'width':w,'height':h},has_touch=mobile,is_mobile=mobile,user_agent='Mozilla/5.0 (Linux; Android 17; '+('Mobile ' if 'phone' in name else '')+'Test) AppleWebKit/537.36 Chrome/144.0.0.0 Safari/537.36' if mobile else 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/144.0.0.0 Safari/537.36');page=ctx.new_page();page.set_content(html);page.add_style_tag(content=css);page.evaluate(fixture,{'name':name});page.wait_for_timeout(150)
  assert page.evaluate('T.variants().length')==1
  assert page.locator('#nocBulkCount').inner_text().endswith('= 1 PNG')
  for el in page.locator('#nocBulkOverlay input[data-bulk-theme],#nocBulkOverlay input[data-bulk-scale],#nocBulkOverlay input[data-bulk-area]').all():
   el.check(timeout=4000)
  assert page.locator('#nocBulkCount').inner_text().endswith('= 16 PNG');page.locator('#nocBulkOverlay input[data-bulk-period="30d"]').check();assert page.locator('#nocBulkCount').inner_text().endswith('= 32 PNG');page.locator('#nocBulkOverlay input[data-bulk-period="30d"]').uncheck()
  page.locator('#nocBulkStart').scroll_into_view_if_needed();rects=page.evaluate('''()=>{const dialog=document.querySelector('.noc-bulk-dialog'),config=document.querySelector('.noc-bulk-config');return {dialogW:dialog.clientWidth,dialogSW:dialog.scrollWidth,configW:config.clientWidth,configSW:config.scrollWidth,configH:config.clientHeight,viewW:document.documentElement.clientWidth,controls:[...config.querySelectorAll('fieldset,label')].map(e=>{let r=e.getBoundingClientRect();return [r.left,r.right]})}}''');assert rects['configSW']<=rects['configW']+1,rects;assert all(a>=-1 and b<=rects['viewW']+1 for a,b in rects['controls']),rects
  # Desktop covers every combination; four mobile viewports each exercise a pair of real exports.
  rec={'name':name,'layout':rects,'count':16}
  if name!='desktop':
   for e in page.locator('#nocBulkOverlay input[data-bulk-theme="hybrid"],#nocBulkOverlay input[data-bulk-theme="dark"],#nocBulkOverlay input[data-bulk-theme="light"],#nocBulkOverlay input[data-bulk-area="off"]').all():e.uncheck()
   assert page.locator('#nocBulkCount').inner_text().endswith('= 2 PNG')
  expected=16 if name=='desktop' else 2
  page.evaluate('T.run()');summary=page.locator('#nocBulkSummary').inner_text();print(name,summary,flush=True);captures=page.evaluate('window.__captures');assert len(captures)==expected,(summary,page.evaluate('T.results()'))
  hashes=set();meta=[]
  for c in captures:
   data=base64.b64decode(c.pop('imageData').split(',',1)[1]);im=Image.open(io.BytesIO(data));im.load();assert im.format=='PNG';assert im.width>100 and im.height>100
   canvas_data=base64.b64decode(c.pop('canvasData').split(',',1)[1]);canvas=Image.open(io.BytesIO(canvas_data));canvas.load();assert canvas.width>50 and canvas.height>50
   # Verify both the real renderer and the exported full-page image contain colored pixels.
   color=(0,117,173) if c['theme']=='light' else (56,189,248)
   counts=int((np.abs(np.asarray(im.convert('RGB'),dtype=np.int16)-np.array(color,dtype=np.int16)).sum(axis=2)<=90).sum())
   canvas_pixels=int((np.abs(np.asarray(canvas.convert('RGB'),dtype=np.int16)-np.array(color,dtype=np.int16)).sum(axis=2)<=12).sum())
   assert canvas_pixels>=10,(name,c['target'],'no real Canvas RTT color',canvas_pixels)
   assert counts>=10,(name,c['target'],'no rendered RTT color',counts)
   digest=hashlib.sha256(data).hexdigest();hashes.add(digest);c.update(width=im.width,height=im.height,sha256=digest,canvas_sha256=hashlib.sha256(canvas_data).hexdigest(),rtt_color_pixels=counts,canvas_rtt_color_pixels=canvas_pixels);meta.append(c)
   if name=='desktop' and c['theme'] in ('hybrid','light','deepblue') and c['prefs']['full'] and c['prefs']['fill']:
    (root/f"fixture_{c['theme']}_full_area-on.png").write_bytes(data)
  assert len(hashes)==expected
  assert {x['geometry']['ymax'] for x in meta if x['prefs']['full']} != {x['geometry']['ymax'] for x in meta if not x['prefs']['full']},meta
  if name=='desktop':
   for theme in ['hybrid','dark','light','deepblue']:
    assert len({x['canvas_sha256'] for x in meta if x['theme']==theme})==4
  if name=='desktop':
   for x in [c for c in meta if c['theme']=='hybrid']:
    y=next(c for c in meta if c['theme']=='deepblue' and c['prefs']==x['prefs']);assert x['canvas_sha256']==y['canvas_sha256'], ('Canvas changed',x,y)
  assert page.evaluate('T.state()')=={'view':'latency','monitor':'a','period':'24h','theme':'hybrid','prefs':{'full':True,'fill':False},'busy':False,'storage':['1','0','hybrid']};rec['captures']=meta;rec['history_reads']=page.evaluate('window.__historyReads');rec['summary']=summary
  if name=='desktop':
   page.evaluate('T.close(); T.manual("full")');manual=page.evaluate('window.__captures.at(-1)');assert manual.get('period') is None and manual.get('session') is None and manual.get('monitorId') is None,manual.keys();assert len(page.evaluate('window.__captures'))==17
   manual_data=base64.b64decode(manual.pop('imageData').split(',',1)[1]);im=Image.open(io.BytesIO(manual_data));im.load();assert im.format=='PNG';assert manual['prefs']=={'full':True,'fill':False};rec['manual']={'size':len(manual_data),'sha256':hashlib.sha256(manual_data).hexdigest(),'bulk_parameters':False};print('PASS manual screenshot after bulk, no bulk parameters',flush=True)
  print('PASS',name,'config',rects['configW'],rects['configSW'],'count',expected,flush=True);results.append(rec);ctx.close()
 browser.close();(root/'browser_results.json').write_text(json.dumps(results,indent=2));print('PASS 5 modal layouts; 24 real PNG captures (16 desktop + 8 mobile fixtures) + 1 manual',flush=True)
