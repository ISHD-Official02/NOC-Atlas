import os
from pathlib import Path
from playwright.sync_api import sync_playwright
from bs4 import BeautifulSoup
p=Path(os.environ['ATLAS_SOURCE'])/'web'; src=(p/'app.js').read_text();src=src[:src.index('window.selectMonitor=selectMonitor;')];soup=BeautifulSoup((p/'index.html').read_text(),'html.parser')
for x in soup.select('script,link'):x.decompose()
fixture='''(mode)=>{const storage=new Map([['nocSidebarMode',mode]]);const localStorage={get length(){return storage.size},key(i){return [...storage.keys()][i]},getItem(k){return storage.get(k)??null},setItem(k,v){storage.set(k,String(v));},removeItem(k){storage.delete(k)}};const sessionStorage={removeItem(){},getItem(){return null},setItem(){}};\n'''+src+'''
settings={language:'it',uiTheme:'hybrid',sidebarMode:mode,layoutMode:'Comfortable'};currentView='dashboard';applyShellClasses();updateMobileViewportVars();applyMobileAppShellState();syncNocResponsiveLiveShell();window.T={update:()=>{applyResponsiveMode();syncNocResponsiveLiveShell();},switch:switchView};document.querySelectorAll('.nav').forEach(b=>b.addEventListener('click',()=>switchView(b.dataset.view)));}'''
measure='''()=>{let g=e=>{let r=e.getBoundingClientRect(),s=getComputedStyle(e);return [e.id||e.className,r.x,r.y,r.width,r.height,s.display,s.position,s.overflowY,s.visibility,s.pointerEvents,s.gridTemplateColumns,s.transform,s.opacity,s.zIndex]};return {w:document.documentElement.clientWidth,scroll:document.scrollingElement.scrollHeight,classes:document.body.className,rects:[...document.querySelectorAll('.shell,.main,#sidebar,.topbar,.view.active,#nocLiveDockScrim,#rightDock,#mobileBottomNav,.sentinel-backdrop,#loginOverlay')].map(g),hit:document.elementsFromPoint(innerWidth/2,innerHeight/2).slice(0,6).map(e=>e.id||e.className)}}'''
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox']);
 for w,h in [(600,960),(720,1152),(800,1280)]:
  for mode in ['expanded','compact','hidden']:
   c=b.new_context(viewport={'width':w,'height':h},screen={'width':w,'height':h},has_touch=True,is_mobile=True,user_agent='Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/145.0.0.0 Safari/537.36');page=c.new_page();page.set_content(str(soup));page.add_style_tag(content=(p/'style.css').read_text());page.evaluate(fixture,mode);page.wait_for_timeout(150);r=page.evaluate(measure);print(w,h,mode,'scroll',r['scroll'],'hit',str(r['hit'])[:130],flush=True);print('  ',[(a[0][:20],a[1:5],a[5:9],a[10]) for a in r['rects'] if a[0] in ('shell','main','sidebar','view-dashboard','nocLiveDockScrim','mobileBottomNav')],flush=True);c.close()
 b.close()
