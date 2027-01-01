import os
from pathlib import Path
from playwright.sync_api import sync_playwright
exec((Path(__file__).resolve().parent/'probe-desktopua.py').read_text().split('with sync_playwright() as pw:')[0])
fixture=fixture.replace("document.querySelectorAll('.nav')", "document.querySelectorAll('.nav,.mobile-nav-btn,.quick-nav')")
# fixture API calls mocked only where view-switch needs backend.
fixture=fixture.replace("window.T={update", "get=async()=>({});loadTargetSuspensionState=async()=>{};window.T={update")
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox']);
 for w,h in [(600,960),(720,1152),(800,1280)]:
  c=b.new_context(viewport={'width':w,'height':h},screen={'width':w,'height':h},has_touch=True,is_mobile=True,user_agent='Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/144.0.0.0 Safari/537.36');page=c.new_page();page.set_content(str(soup));page.add_style_tag(content=(p/'style.css').read_text());page.evaluate(fixture,'compact');page.wait_for_timeout(150)
  for x,y in [(w,h),(h,w),(w,h)]:
   page.set_viewport_size({'width':x,'height':y});page.evaluate('T.update()');page.wait_for_timeout(200)
   for view in ['dashboard','latency','mtr','events','settings']:
    loc=page.locator(f'button[data-view="{view}"]:visible').first;loc.tap(timeout=3000);assert page.locator('.view.active').get_attribute('id')=='view-'+view;print('PASS tap',x,y,view,flush=True)
   page.locator('button[data-view="dashboard"]:visible').first.tap(timeout=3000);page.wait_for_timeout(100);page.evaluate('window.scrollTo(0,600)');page.wait_for_timeout(200);pos=page.evaluate('({y:scrollY,h:document.scrollingElement.scrollHeight,v:innerHeight})');print('scroll',x,y,pos,flush=True);assert pos['y']>0
  c.close()
 b.close()
