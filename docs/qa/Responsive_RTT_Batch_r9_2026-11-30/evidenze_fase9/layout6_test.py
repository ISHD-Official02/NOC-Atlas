"""Offline rendering of real r8/phase4 and phase5 HTML/CSS (no backend or app boot).
No navigation to restricted local URLs; no scripts fetched. Runtime class setup
uses production viewport classifier with a fixture body shell state.
"""
from pathlib import Path
from playwright.sync_api import sync_playwright
from bs4 import BeautifulSoup
import json,re,sys
root=Path(__file__).parent
p=Path(sys.argv[2])/'web' if len(sys.argv)>2 else root/'work/web'; before=Path(sys.argv[1])/'web' if len(sys.argv)>1 else Path('/mnt/data/noc_phase5/work/web')
js=(p/'app.js').read_text()
def extract(a,b):return js[js.index('function '+a+'('):js.index('function '+b+'(')]
funcs=extract('mobileViewportMetrics','updateVisualViewportVarsOnly')+extract('isAndroidLikeClient','isMobileCompactHeight')+extract('isMobileCompactHeight','ensureViewportMeta')+extract('updateMobileViewportVars','applyMobileAppShellState')
base=re.search(r'const SHELL_BASE_CLASSES = \[(.*?)\];',js,re.S).group(1)
base=' '.join(re.findall(r"'([^']+)'",base))
setup='''(cfg)=>{document.body.className=cfg.base+' theme-'+cfg.theme+' layout-comfortable ux-pro sidebar-'+(cfg.phone?'hidden':'compact')+' controlpanel-hidden rightdock-'+(cfg.phone?'hidden':'expanded')+' mobile-nav-'+cfg.mode;
const setRootClass=(k,v)=>{document.body.classList.toggle(k,!!v);document.documentElement.classList.toggle(k,!!v);};
const clearAndroidLegacyResponsiveClasses=()=>{};const clearAndroidFinalResponsiveClassesV1065=()=>{};
'''+funcs+'''
updateMobileViewportVars();setRootClass('mobile-app-shell',cfg.phone);setRootClass('tablet-app-shell',cfg.tablet);setRootClass('noc-responsive-live-shell',cfg.phone||cfg.tablet);
for(const v of document.querySelectorAll('.view'))v.classList.toggle('active',v.id==='view-latency');
if(cfg.phone||cfg.tablet){document.body.append(document.querySelector('#nocLiveDockScrim'),document.querySelector('#rightDock'));}
if(cfg.mode==='autohide')document.body.classList.add('mobile-nav-hidden-scroll');
for(const id of ['anaCurrent','anaAvg','anaMin','anaMax','anaJitter'])document.getElementById(id).textContent='325,0 ms';document.querySelector('#anaLoss').textContent='0,0%';
document.querySelector('#latencyChartTitle').textContent='Melbourne | Australia | AU';document.querySelector('#latencyChartSubtitle').textContent='Operativo · 325,0 ms · Uptime 100,0% · Loss 0,0%';
if(cfg.shot)document.body.classList.add('noc-screenshot-body');
for(const btn of document.querySelectorAll('#mobileBottomNav button'))btn.classList.toggle('active',btn.dataset.view==='latency');
}'''
# Real production rendering functions; only API and unrelated handlers are stubbed.
fixture='''(code)=>{const settings={language:'it'}, $=s=>document.querySelector(s), $$=s=>[...document.querySelectorAll(s)];const selectedMonitor='a';let selectedDestinationIds=new Set();const monitors=[{id:'a',name:'Ookla - Melbourne - Australia - AU - International Network Exchange',host:'very-long-hostname-for-testing.australia.example.net',resolvedIp:'2001:db8:1234:5678:90ab:cdef:1234:5678',group:'Ookla',lastLatencyMs:325.1,lossPercent:0.2,jitterMs:32.4,state:'UP'},{id:'b',name:'2001:4860:4860::8844',host:'2001:4860:4860::8844',group:'DNS',lastLatencyMs:1000.9,lossPercent:0,jitterMs:250.3,state:'UP'},{id:'c',name:'Germany',host:'159.100.230.1',state:'TIMEOUT',lossPercent:100}];const targetInventoryCache={totalTargets:3,lastCsvFilename:'NOC_Atlas_TUTTI_537_Server_AGGIORNATI_SENZA_TIMEOUT_DNS_AVG_30s_2026_11_29.csv',lastCsvRows:537,lastCsvImported:0,lastImportAudit:{imported:99},lastCsvDuplicates:4};let rightDockSelectionMode=false,currentView='destinations';const selectedDestinationList=()=>[...selectedDestinationIds],duplicateDestinationIds=()=>[],destinationManagerPageItems=()=>monitors;const scheduleDestinationsFullHeightListFit=()=>{},scheduleChromeAndroidV1045NativeWinMTRV1088=()=>{};window.actions=[];window.selectMonitor=id=>actions.push('select:'+id);window.switchView=v=>actions.push('view:'+v);window.duplicateMonitor=id=>actions.push('duplicate:'+id);window.deleteMonitor=id=>actions.push('delete:'+id);eval(code+';window.toggleDestinationSelection=toggleDestinationSelection;renderDestinationsPage();');for(const v of document.querySelectorAll('.view'))v.classList.toggle('active',v.id==='view-destinations');}'''
def rendercode(src):
 j=(src/'app.js').read_text()
 def f(a,b):return j[j.index('function '+a+'('):j.index('function '+b+'(')]
 return f('esc','fmtTime')+f('authenticatedDownloadAttrs','syncDestinationExportLinks')+re.search(r'function statusClass\(.*?\n',j).group()+f('escapeRegExp','monitorTitleAttr')+re.search(r'function isProblemStatus\(.*?\n',j).group()+f('syncDestinationSelectionUI','clearDestinationSelection')+f('destinationActiveFilters','fitDestinationsFullHeightList')+f('renderDestinationsPage','resetDestinationPageFilters')
measure='''()=>{const r=e=>{const b=e.getBoundingClientRect();return {x:b.x,right:b.right,w:b.width,h:b.height,sw:e.scrollWidth,cw:e.clientWidth,sh:e.scrollHeight,ch:e.clientHeight,text:e.textContent.trim(),overflow:getComputedStyle(e).overflow,cols:getComputedStyle(e).gridTemplateColumns}};const list=document.querySelector('#destinationsManagerList');return {vw:document.documentElement.clientWidth,docSW:document.documentElement.scrollWidth,list:r(list),summary:r(list.querySelector('.destination-inventory-summary')),csv:r(list.querySelector('.destination-csv-audit')),rows:[...list.querySelectorAll('article')].map(r),fields:[...list.querySelectorAll('article strong,article small,article .destination-page-metrics b,article button,.destination-csv-audit span,.destination-csv-audit b,.destination-inventory-actions a,.destination-inventory-actions button')].map(r),checkbox:r(list.querySelector('.dest-check')),count:list.querySelectorAll('article').length};}'''
metrics='''()=>{for(const v of document.querySelectorAll('.view'))v.classList.toggle('active',v.id==='view-latency');const vals=['325,0 ms','152,2 ms','141,0 ms','2000,9 ms','100,0%','1234,5 ms'];return [...document.querySelectorAll('.latency-metric-cards .card.stat')].map((e,i)=>{let s=e.querySelector('strong');s.textContent=vals[i];let a=e.getBoundingClientRect(),b=s.getBoundingClientRect(),range=document.createRange();range.selectNodeContents(s);let t=range.getBoundingClientRect();return {card:[a.x,a.right,a.width],value:[t.x,t.right],w:s.clientWidth,sw:s.scrollWidth,txt:s.textContent};});}'''
configs=[]
for name,w,h,phone,tablet in [('phone-small',360,740,True,False),('phone-portrait',384,832,True,False),('phone-landscape',832,384,True,False),('tablet-portrait',800,1280,False,True),('tablet-landscape',1280,800,False,True),('desktop',1440,900,False,False)]:
 for theme in ['hybrid','light']:
  configs.append(dict(name=name,w=w,h=h,phone=phone,tablet=tablet,theme=theme,mode='fixed',shot=False,base=base))
with sync_playwright() as pw:
 browser=pw.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox']); print('Chromium',browser.version,flush=True);results=[]
 for cfg in configs:
  out={}
  for phase,src in [('before',before),('after',p)]:
   ctx=browser.new_context(viewport={'width':cfg['w'],'height':cfg['h']},screen={'width':cfg['w'],'height':cfg['h']},has_touch=cfg['phone'] or cfg['tablet'],is_mobile=cfg['phone'] or cfg['tablet'],user_agent='Mozilla/5.0 (Linux; Android 17; '+('Mobile ' if cfg['phone'] else '')+'Test) AppleWebKit/537.36 Chrome/144.0.0.0 Safari/537.36' if cfg['phone'] or cfg['tablet'] else 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/144.0.0.0 Safari/537.36')
   page=ctx.new_page();soup=BeautifulSoup((src/'index.html').read_text(),'html.parser')
   for x in soup.select('script,link'):x.decompose()
   page.set_content(str(soup),timeout=10000);page.add_style_tag(content=(src/'style.css').read_text());page.add_style_tag(content='*,*::before,*::after{transition:none!important;animation:none!important}');page.evaluate(setup,cfg);page.evaluate(fixture,rendercode(src));page.evaluate('document.fonts.ready');page.wait_for_timeout(100)
   res=page.evaluate(measure);out[phase]=res
   if phase=='after' and cfg['phone']:
    page.locator('.destination-page-row .dest-check').first.click(position={'x':4,'y':4},timeout=3000);assert page.locator('.destination-select').first.is_checked();assert page.evaluate('actions.length')==0
    page.locator('.destination-page-row .dest-check').first.click(position={'x':4,'y':4},timeout=3000);assert not page.locator('.destination-select').first.is_checked();assert page.evaluate('actions.length')==0
    page.locator('.destination-page-actions button').nth(1).click(timeout=3000);assert page.evaluate('actions')==['duplicate:a'];res['clicks']='PASS label select/deselect; duplicate button'
   res['metrics']=page.evaluate(metrics);ctx.close()
  results.append(dict(config=cfg,**out));a=out['after'];b=out['before'];print(cfg['name'],cfg['theme'],'CSV',b['csv']['h'],'=>',a['csv']['h'],'row',b['rows'][0]['w'],'=>',a['rows'][0]['w'],'viewport',a['vw'],'list',a['list']['w'],'metric width',a['metrics'][0]['card'][2],flush=True)
 (root/'layout_results.json').write_text(json.dumps(results,indent=2))
 for r in results:
  cfg=r['config'];a=r['after'];b=r['before'];assert a['count']==3
  if cfg['phone'] or cfg['tablet']:
   assert all(x['x']>=-1 and x['right']<=a['vw']+1 for x in a['rows']+a['fields']), (cfg['name'], 'horizontal containment',[(x['text'],x['right']) for x in a['fields'] if x['right']>a['vw']+1])
   assert all(x['sw']<=x['cw']+1 and x['sh']<=x['ch']+1 for x in a['fields']), (cfg['name'],'text containment',[(x['text'],x['sw'],x['cw'],x['sh'],x['ch']) for x in a['fields'] if x['sw']>x['cw']+1 or x['sh']>x['ch']+1])
   assert all(x['value'][0]>=x['card'][0]-1 and x['value'][1]<=x['card'][1]+1 and x['sw']<=x['w']+1 for x in a['metrics']), (cfg['name'],'metric',a['metrics'])
   assert 'Importati/aggiornati: 0' in a['csv']['text']
  else: assert a['metrics']==b['metrics'], ('desktop metrics changed',cfg['theme'])
 print('PASS 12 offline scenarios; Android fields/metrics containment; actual row/summary renderer; phone checkbox and duplicate event wiring; desktop metric geometry unchanged',flush=True)
 browser.close()
