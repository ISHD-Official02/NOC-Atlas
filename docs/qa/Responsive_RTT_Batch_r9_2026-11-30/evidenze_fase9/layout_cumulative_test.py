"""Offline rendering of real r8/phase4 and phase5 HTML/CSS (no backend or app boot).
No navigation to restricted local URLs; no scripts fetched. Runtime class setup
uses production viewport classifier with a fixture body shell state.
"""
from pathlib import Path
from playwright.sync_api import sync_playwright
from bs4 import BeautifulSoup
import json,re,sys
root=Path(__file__).parent
p=Path(sys.argv[2])/'web' if len(sys.argv)>2 else root/'work/web'; before=Path(sys.argv[1])/'web' if len(sys.argv)>1 else Path('/mnt/data/noc_phase4/work/web')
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
measure='''()=>{const rect=e=>{const r=e.getBoundingClientRect(),s=getComputedStyle(e);return {x:r.x,y:r.y,w:r.width,h:r.height,right:r.right,bottom:r.bottom,position:s.position,display:s.display,opacity:s.opacity,pointer:s.pointerEvents,padBottom:s.paddingBottom,background:s.backgroundColor,grid:s.gridTemplateColumns};};const g=id=>rect(document.querySelector(id));return {viewport:document.documentElement.clientWidth,body:g('body'),shell:g('.shell'),main:g('.main'),layout:g('#nocLiveLayout'),side:g('.latency-side'),detail:g('.latency-detail-pane'),quick:g('#nocLiveQuickbar'),chart:g('#detailMetricChart'),period:g('#historyPeriod'),actionGrid:g('.mobile-latency-action-grid'),toolbar:g('.latency-period-controls'),nav:g('#mobileBottomNav'),buttons:[...document.querySelectorAll('#mobileBottomNav button')].map(rect),staticMode:document.body.classList.contains('mobile-nav-static'),classPhone:document.body.classList.contains('android-phone'),classTablet:document.body.classList.contains('android-tablet')};}'''
configs=[]
for name,w,h,phone,tablet in [('phone-small',360,740,True,False),('phone-portrait',384,832,True,False),('phone-landscape',832,384,True,False),('tablet-portrait',800,1280,False,True),('tablet-landscape',1280,800,False,True),('desktop',1440,900,False,False)]:
 for theme in ['hybrid','light']:
  configs.append(dict(name=name,w=w,h=h,phone=phone,tablet=tablet,theme=theme,mode='fixed',shot=False,base=base))
for mode in ['static','autohide']:
 configs.append(dict(name='phone-'+mode,w=384,h=832,phone=True,tablet=False,theme='hybrid',mode=mode,shot=False,base=base))
configs.append(dict(name='screenshot-guard',w=384,h=832,phone=True,tablet=False,theme='hybrid',mode='fixed',shot=True,base=base))
with sync_playwright() as pw:
 browser=pw.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox'])
 print('Chromium',browser.version)
 results=[]
 for cfg in configs:
  out={}
  for phase,src in [('before',before),('after',p)]:
   ctx=browser.new_context(viewport={'width':cfg['w'],'height':cfg['h']},screen={'width':cfg['w'],'height':cfg['h']},has_touch=cfg['phone'] or cfg['tablet'],is_mobile=cfg['phone'] or cfg['tablet'],user_agent='Mozilla/5.0 (Linux; Android 17; '+('Mobile ' if cfg['phone'] else '')+'Test) AppleWebKit/537.36 Chrome/144.0.0.0 Safari/537.36' if cfg['phone'] or cfg['tablet'] else 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/144.0.0.0 Safari/537.36')
   page=ctx.new_page();soup=BeautifulSoup((src/'index.html').read_text(),'html.parser')
   for x in soup.select('script,link'):x.decompose()
   page.set_content(str(soup),timeout=10000);page.add_style_tag(content=(src/'style.css').read_text());page.add_style_tag(content='*,*::before,*::after{transition:none!important;animation:none!important}');page.evaluate(setup,cfg);page.evaluate('document.fonts.ready');page.wait_for_timeout(800 if cfg['name']=='desktop' else 0)
   out[phase]=page.evaluate(measure)
   if cfg['phone'] and not cfg['shot']:
    tooltip_fn=extract('positionChartTooltip','refreshChartHover')
    out[phase]['tooltip']=page.evaluate("(fn)=>{"+tooltip_fn+"const tip=document.querySelector('#chartTooltip'),c=document.querySelector('#detailMetricChart');tip.textContent='Bucket: 09:47:00 – 09:49:00\\nCampioni: 4 (4 validi)\\nMedia bucket: 152,01 ms\\nMin/Max bucket: 148,75 ms / 159,72 ms\\nUltimo valido bucket: 159,72 ms\\nPacket Loss RAW: 0,0%\\nTimestamp max: 29/11/2026, 09:48:50\\nOra ultimo valido: 29/11/2026, 09:48:50\\nSentICMP/RecvICMP: 4 / 4\\nJitter medio: 4,96 ms';positionChartTooltip(tip,c,{clientX:innerWidth-5,clientY:innerHeight-5});let r=tip.getBoundingClientRect();const result={x:r.x,y:r.y,right:r.right,bottom:r.bottom,width:r.width,height:r.height,scrollHeight:tip.scrollHeight,clientHeight:tip.clientHeight,pointer:getComputedStyle(tip).pointerEvents,vw:document.documentElement.clientWidth,vh:innerHeight};tip.classList.remove('show');return result;}",tooltip_fn)
   # Render snapshots were captured during development; not needed in regression run.
   ctx.close()
  results.append(dict(config=cfg,**out));a=out['after'];b=out['before']
  print(cfg['name'],cfg['theme'], 'nav',b['nav']['h'],'=>',a['nav']['h'],a['nav']['position'],'main bottom',b['main']['padBottom'],'=>',a['main']['padBottom'],'chart',b['chart']['h'],'=>',a['chart']['h'],'layout',a['layout']['grid'],'side',a['side']['position'],a['side']['h'],'detail offset',round(a['detail']['y']-a['layout']['y'],1))
 (root/'layout_cumulative_results.json').write_text(json.dumps(results,indent=2))
 for r in results:
  cfg=r['config'];a=r['after'];b=r['before'];w,h=cfg['w'],cfg['h']
  if cfg['phone'] and not cfg['shot']:
   assert a['side']['position']=='absolute' and a['side']['h']<=1.1, cfg['name']
   assert a['period']['w']>=132 and a['period']['h']>=44, (cfg['name'],a['period'])
   assert a['chart']['h']>=b['chart']['h'], cfg['name']
   assert len(a['buttons'])==5 and all(x['h']>=44 and x['w']>=44 for x in a['buttons']), cfg['name']
   t=a['tooltip'];assert t['x']>=-1 and t['y']>=-1 and t['right']<=t['vw']+1 and t['bottom']<=t['vh']+1 and t['scrollHeight']<=t['clientHeight']+1 and t['pointer']=='none', (cfg['name'],t)
   if cfg['mode']=='static':assert a['nav']['position']=='static' and a['body']['padBottom']=='0px'
   elif cfg['mode']=='autohide':assert a['nav']['opacity']=='0' and a['nav']['pointer']=='none'
   else:assert a['nav']['position']=='fixed' and a['nav']['bottom']<=h
  if cfg['name']=='desktop':assert a['chart']['h']==b['chart']['h'] and a['nav']==b['nav'], cfg['name']
  if cfg['shot']:
   print('screenshot geometry differences:', {k:(b[k],a[k]) for k in a if a[k]!=b[k]},flush=True)
   assert a['chart']['h']==b['chart']['h'] and a['chart']['w']==b['chart']['w'] and a['nav']==b['nav'], cfg['name']
  if cfg['tablet']:
   print('tablet chart differences:',{k:(b['chart'][k],a['chart'][k]) for k in a['chart'] if a['chart'][k]!=b['chart'][k]},flush=True)
   assert a['chart']['h']==b['chart']['h'] and a['chart']['w']==b['chart']['w'] and a['nav']==b['nav'], cfg['name']
 print('PASS: 15 offline layout scenarios, per-scenario assertions; desktop chart height/nav equality; screenshot and tablet chart width/height and nav equality; geometry differences logged')
 (root/'layout_results.json').write_text(json.dumps(results,indent=2))
 browser.close()
