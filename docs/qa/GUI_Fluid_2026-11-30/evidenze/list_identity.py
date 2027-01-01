from pathlib import Path
from playwright.sync_api import sync_playwright
root=Path(__file__).parent
exec((root/'benchmark.py').read_text().split('result=[]')[0])
js=(p/'app.js').read_text().split('window.selectMonitor=selectMonitor;')[0]
f=fixture.replace('CODE',js).replace('window.T={view','''window.selectMonitor=selectMonitor;window.toggleDestinationSelection=toggleDestinationSelection;initNocResponsiveLiveDock();window.T={switch: switchView,view''')
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox']);
 for w,h in [(390,844),(800,1280),(1440,900)]:
  mobile=w<1000;c=b.new_context(viewport={'width':w,'height':h},screen={'width':w,'height':h},has_touch=mobile,is_mobile=mobile,user_agent='Mozilla/5.0 (Linux; Android 17; Mobile Test) AppleWebKit/537.36 Chrome/144.0.0.0 Safari/537.36' if w<600 else 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/144.0.0.0 Safari/537.36');page=c.new_page();page.set_content(html);page.add_style_tag(content=css);page.evaluate(f,{});page.evaluate('T.render(0);T.view("destinations");T.render(0)');
  page.evaluate('window.kept=document.querySelector("#destinationsManagerList input[value=m589]").closest("article")');page.evaluate('T.render(1)');assert page.evaluate('kept===document.querySelector("#destinationsManagerList input[value=m589]").closest("article")');
  check=page.locator('#destinationsManagerList input[value=m3]');check.check(force=True);assert 'm3' in page.evaluate('T.selection()');page.evaluate('T.render(2)');assert check.is_checked();page.evaluate('T.sort()');assert page.locator('#destinationsManagerList article').count()==590;assert page.locator('#destinationsManagerList input[value=m3]').is_checked();
  page.evaluate('T.switch("latency");T.render(2)');
  if mobile:
   page.locator('#nocOpenLiveMonitors').tap(timeout=4000);assert page.locator('#sentinelMonitorList article').count()>0;page.locator('#nocCloseLiveDock').tap(timeout=4000)
  print('PASS unchanged row identity, real checkbox, persistence after update and sort, responsive dock',w,h,flush=True);c.close()
 b.close()
