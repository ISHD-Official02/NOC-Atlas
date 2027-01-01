from pathlib import Path
from playwright.sync_api import sync_playwright
import json,shutil,os,hashlib,rarfile,sys
root=Path(__file__).resolve().parents[1]
original=Path(sys.argv[1]) if len(sys.argv)>1 else root.parent/'NOC_Atlas_Signal_Master_Unico_Live_Hover_CORRETTO_2026-11-28.rar'
with rarfile.RarFile(original) as r: base=r.read('APRI_PROTOTIPO.html').decode()
new=(root/'APRI_PROTOTIPO.html').read_text(); results=[]
labels=['Bucket:','Campioni:','Media bucket:','Min/Max bucket:','Ultimo valido bucket:','Packet Loss RAW:']
periods=['1h','3h','6h','12h','24h','7d','30d','custom'];views=[(1486,1024),(390,844),(844,390),(834,1194),(1194,834)]
def record(name,ok,**kw):
 results.append({'test':name,'pass':bool(ok),**kw});assert ok,(name,kw)
def load(p,src,query):
 p.set_content(src.replace('new URLSearchParams(location.search)','new URLSearchParams('+json.dumps(query)+')'));p.wait_for_function('!!window.__preview');p.evaluate('()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r)))')
def snap(p):
 a=p.evaluate('''()=>{let c=document.querySelector('#plot');return {canvas:c.toDataURL(),stats:__preview.stats,rect:[c.getBoundingClientRect().width,c.getBoundingClientRect().height],overflow:document.documentElement.scrollWidth>innerWidth}}''');a['canvas']=hashlib.sha256(a['canvas'].encode()).hexdigest();return a
def state(p):return p.evaluate('''()=>({live:__preview.live,geom:__preview.geometry,selected:__preview.selected,tip:document.querySelector('#tooltip').textContent,visible:getComputedStyle(document.querySelector('#tooltip')).display!=='none',canvas:document.querySelector('#plot').toDataURL()})''')
def checktip(p):
 return p.evaluate('''()=>{const el=document.querySelector('#tooltip'),r=el.getBoundingClientRect(),s=__preview.selected,b=__preview.buckets.find(b=>s&&s.t>=b.start&&s.t<=b.end),f=v=>Number.isFinite(v)?v.toLocaleString('it-IT',{minimumFractionDigits:1,maximumFractionDigits:1})+' ms':'N/D',loss=b?(b.n+b.timeout? (b.timeout*100/(b.n+b.timeout)).toLocaleString('it-IT',{minimumFractionDigits:1,maximumFractionDigits:1})+'%':'N/D'):'';return {visible:getComputedStyle(el).display!=='none',fits:r.left>=0&&r.top>=0&&r.right<=innerWidth+.5&&r.bottom<=innerHeight+.5&&el.scrollHeight<=el.clientHeight+1,valid:!!b&&el.textContent.includes(`Campioni: ${b.n+b.timeout+b.dns+b.missing} (${b.n} validi)`)&&el.textContent.includes('Media bucket: '+f(b.mean))&&el.textContent.includes('Min/Max bucket: '+f(b.lo)+' / '+f(b.hi))&&el.textContent.includes('Ultimo valido bucket: '+f(b.last))&&el.textContent.includes('Packet Loss RAW: '+loss),text:el.textContent,rect:[r.x,r.y,r.width,r.height]}}''')
def point(p,w,h,f=.43):
 p.locator('#plot').scroll_into_view_if_needed();box=p.locator('#plot').bounding_box();g=p.evaluate('__preview.geometry');return box['x']+g['L']+g['PW']*f,max(3,min(h-3,box['y']+g['T']+(g['bt']-g['T'])*.45))
with sync_playwright() as pw:
 browser=pw.chromium.launch(executable_path=os.environ.get('CHROMIUM_PATH') or shutil.which('chromium'),args=['--no-sandbox','--disable-dev-shm-usage']); print('Chromium',browser.version,flush=True)
 for w,h in views:
  a=browser.new_page(viewport={'width':w,'height':h},timezone_id='Europe/Rome');p=browser.new_page(viewport={'width':w,'height':h},timezone_id='Europe/Rome');load(a,base,'?live=0');load(p,new,'?live=0');errors=[];p.on('pageerror',lambda e:errors.append(str(e)))
  for theme in ['dark','light']:
   for period in periods:
    for page in [a,p]:page.evaluate('([t,p])=>__preview.set(0,t,p)',[theme,period]);page.evaluate('()=>new Promise(r=>requestAnimationFrame(r))')
    p.mouse.move(1,1);s0,s1=snap(a),snap(p);record('parita',s0==s1 and not s1['overflow'],viewport=[w,h],theme=theme,period=period)
    x,y=point(p,w,h);frames=p.evaluate('__preview.live.frames');p.mouse.move(x,y);t=checktip(p);record('tooltip completo',t['visible'] and t['fits'] and t['valid'] and all(z in t['text'] for z in labels),viewport=[w,h],theme=theme,period=period,detail=t)
    p.mouse.move(x+8,y+5 if y+5<h else y-5);t2=checktip(p);record('hover senza redraw',t2['visible'] and t2['valid'] and t2['fits'] and frames==p.evaluate('__preview.live.frames'),viewport=[w,h],theme=theme,period=period)
    if period=='7d':p.screenshot(path=str(root/'qa'/f'Tooltip_{w}x{h}_{theme}.png'))
    p.mouse.move(1,1);record('uscita tooltip',not p.locator('#tooltip').is_visible(),viewport=[w,h],theme=theme,period=period)
  record('nessun errore JS',not errors,viewport=[w,h],errors=errors);a.close();p.close();print(w,h,'PASS',flush=True)
 # Actual timer, exact standalone HTML, hover stationary across two sample-driven updates.
 for w,h,theme,period in [(1486,1024,'dark','1h'),(844,390,'light','30d'),(390,844,'dark','7d')]:
  p=browser.new_page(viewport={'width':w,'height':h},timezone_id='Europe/Rome');errors=[];p.on('pageerror',lambda e:errors.append(str(e)));p.set_content(new);p.wait_for_function('!!window.__preview');p.evaluate('([t,p])=>__preview.set(0,t,p)',[theme,period]);x,y=point(p,w,h,.6);p.wait_for_timeout(150);p.mouse.move(x,y);p.evaluate('''()=>{window._originalCanvas=document.querySelector('#plot');window._originalTip=document.querySelector('#tooltip');window._hidden=[];new MutationObserver(()=>{if(getComputedStyle(_originalTip).display==='none')_hidden.push(performance.now())}).observe(_originalTip,{attributes:true,attributeFilter:['style']});}''');first=state(p);observed=[];start=first['live']['samples'];
  for _ in range(35):
   p.wait_for_timeout(200);s=state(p);observed.append(s);assert s['visible'] and all(l in s['tip'] for l in labels)
   if s['live']['samples']>=start+2:break
  prev=first;stable=True
  for s in observed:
   if s['live']['samples']==prev['live']['samples'] and (s['geom']['end']!=prev['geom']['end'] or s['live']['frames']!=prev['live']['frames'] or s['canvas']!=prev['canvas']):stable=False
   prev=s
  last=observed[-1];delta=last['live']['samples']-start;record('live solo campioni',delta>=2 and stable and last['geom']['end']-first['geom']['end']==delta*30000,viewport=[w,h],theme=theme,period=period,samples=delta,observations=len(observed),frames=last['live']['frames']-first['live']['frames'])
  record('tooltip stabile live',p.evaluate('''()=>_hidden.length===0&&_originalCanvas===document.querySelector('#plot')&&_originalTip===document.querySelector('#tooltip')''') and checktip(p)['valid'],viewport=[w,h],theme=theme,period=period)
  p.screenshot(path=str(root/'qa'/f'Live_{w}x{h}_{theme}.png'));p.locator('#liveToggle').click();paused=state(p);p.wait_for_timeout(3200);record('pausa',state(p)['live']['samples']==paused['live']['samples'],viewport=[w,h]);p.locator('#liveToggle').click();p.wait_for_function('(n)=>__preview.live.samples>n',arg=paused['live']['samples'],timeout=6000);record('ripresa',True,viewport=[w,h]);p.select_option('#period','custom');fixed=state(p);p.wait_for_timeout(3200);record('storico fisso',state(p)['live']['samples']==fixed['live']['samples'] and state(p)['geom']['end']==fixed['geom']['end'],viewport=[w,h]);record('nessun errore live',not errors,errors=errors);p.close();print('LIVE',w,h,'PASS',flush=True)
 p=browser.new_page(viewport={'width':1486,'height':1024},timezone_id='Europe/Rome');load(p,new,'?live=0&period=1h');p.locator('#plot').scroll_into_view_if_needed();box=p.locator('#plot').bounding_box();
 for status in ['ok','timeout','dns','missing']:
  t=p.evaluate('(status)=>__preview.raw.find(r=>r.status===status)?.t',status);assert t is not None
  g=p.evaluate('__preview.geometry');x=box['x']+g['L']+(t-g['start'])/(g['end']-g['start'])*g['PW'];y=box['y']+g['bt']-15;p.mouse.move(x,y);v=checktip(p);record('stato '+status,v['valid'] and p.evaluate('__preview.selected.status')==status,detail=v)
 for id in ['scale','fillBtn','focusBtn']:
  p.locator('#'+id).click();record('controllo '+id,p.locator('#'+id).get_attribute('aria-pressed')==('false' if id=='fillBtn' else 'true'));p.locator('#'+id).click()
 p.locator('#plot').focus();p.keyboard.press('End');record('tastiera',checktip(p)['valid']);p.keyboard.press('Escape');record('Escape',not p.locator('#tooltip').is_visible());p.close();browser.close()
(root/'qa'/'risultati_definitivi.json').write_text(json.dumps(results,indent=2,ensure_ascii=False));print('PASS',len(results),flush=True)
