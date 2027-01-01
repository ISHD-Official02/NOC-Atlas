from pathlib import Path
import os, json
from playwright.sync_api import sync_playwright
root=Path(__file__).parent
exec((root/'benchmark.py').read_text().split('result=[]')[0])
js=(p/'app.js').read_text().split('window.selectMonitor=selectMonitor;')[0]
f=fixture.replace('CODE',js).replace('window.T={view','''window.selectMonitor=selectMonitor;window.toggleDestinationSelection=toggleDestinationSelection;initNocResponsiveLiveDock();initMobileNavigation();window.T={update(){applyResponsiveMode();syncNocResponsiveLiveShell();},value(){return monitors[0].lastLatencyMs},view''')
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox']);
 for w,h in [(600,960),(720,1152),(800,1280),(390,844)]:
  c=b.new_context(viewport={'width':w,'height':h},screen={'width':w,'height':h},has_touch=True,is_mobile=True,user_agent=('Mozilla/5.0 (Linux; Android 17; Mobile Test) AppleWebKit/537.36 Chrome/144.0.0.0 Safari/537.36' if w<600 else 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/144.0.0.0 Safari/537.36'));page=c.new_page();page.set_content(html);page.add_style_tag(content=css);page.evaluate(f,{});page.evaluate('T.render(0)');page.wait_for_timeout(100)
  for x,y in [(w,h),(h,w),(w,h)]:
   page.set_viewport_size({'width':x,'height':y});page.evaluate('T.update()');page.wait_for_timeout(180)
   page.evaluate('T.render(0)');button=page.locator('#nocOpenLiveMonitors');assert button.is_visible(),(x,y);button.tap(timeout=3000);assert page.locator('#rightDock').is_visible();cards=page.locator('#sentinelMonitorList article');assert cards.count()>0;first=page.locator('#sentinelMonitorList article[data-id="m0"]');assert first.count()==1;assert first.locator('aside b').inner_text().endswith('ms');
   page.evaluate('T.render(0)');assert first.locator('aside b').inner_text().replace(',','.')==f"{page.evaluate('T.value()'):.1f} ms";page.locator('#nocCloseLiveDock').tap(timeout=3000);assert not page.locator('#rightDock').is_visible();page.evaluate('T.render(0)');button.tap(timeout=3000);assert first.locator('aside b').inner_text().replace(',','.')==f"{page.evaluate('T.value()'):.1f} ms";page.locator('#nocCloseLiveDock').tap(timeout=3000)
   # Use the actual navigation handler; avoid API-only calls for settings/MTR in this fixture.
   page.evaluate('T.view("dashboard")');page.evaluate('window.scrollTo(0,600)');page.wait_for_timeout(100);assert page.evaluate('scrollY')>0,(x,y);page.evaluate('T.view("latency")');print('PASS dock latest data, tap open/close, orientation and scroll',x,y,flush=True)
  c.close()
 b.close()
