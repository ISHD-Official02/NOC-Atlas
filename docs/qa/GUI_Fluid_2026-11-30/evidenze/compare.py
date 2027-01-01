from pathlib import Path
from playwright.sync_api import sync_playwright
from bs4 import BeautifulSoup
import hashlib, json,base64
from PIL import Image
from io import BytesIO
root=Path(__file__).parent; p=Path(__import__('os').environ.get('ATLAS_SOURCE',str(next(root.glob('*SOURCE')))))/'web'; out=root/'evidence';out.mkdir(exist_ok=True)
exec((root/'capture_test.py').read_text().split('with sync_playwright() as pw:')[0])
basefixture=fixture
result=[]
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox']);
 for name,w,h,mobile in [('desktop',1440,900,False),('narrow',1180,800,False),('phone',384,832,True)]:
  previous=None
  for rev in ['r10','fluid']:
   f=basefixture
   if rev=='r10':
    orig=(Path(__import__('os').environ.get('ATLAS_R10_APP',str(root/'app.r10.js')))).read_text();orig=orig[:orig.index('window.selectMonitor=selectMonitor;')];f=f.replace(src,orig,1)
   f=f.replace('T.open();','''updatePrimaryLatencyCards(monitors[0],{latencySamples:30,avgLatencyExactMs:242.4,minLatencyExactMs:228,maxLatencyExactMs:12345.6,packetLossAvailable:true,lossPercent:0.2,avgJitterExactMs:3.4},rows);window.__metricIDs=['anaCurrent','anaAvg','anaMin','anaMax','anaLoss','anaJitter'];window.__fontProps=['font-family','font-size','font-weight','line-height','letter-spacing'];window.__liveMeta=()=>Object.fromEntries(__metricIDs.map(id=>[id,{text:document.getElementById(id).textContent,style:Object.fromEntries(__fontProps.map(k=>[k,getComputedStyle(document.getElementById(id)).getPropertyValue(k)]))}]));let origClone=cloneLivePageForScreenshot;cloneLivePageForScreenshot=(...args)=>{let r=origClone(...args);let root=r.root||r.node||r; if(root.querySelector)window.__cloneMeta=Object.fromEntries(__metricIDs.map(id=>{let e=root.querySelector('#'+id);return [id,e?{text:e.textContent,style:Object.fromEntries(__fontProps.map(k=>[k,e.style.getPropertyValue(k)]))}:null]}));return r;};''')
   ctx=b.new_context(viewport={'width':w,'height':h},screen={'width':w,'height':h},has_touch=mobile,is_mobile=mobile,user_agent='Mozilla/5.0 (Linux; Android 17; Mobile Test) AppleWebKit/537.36 Chrome/144.0.0.0 Safari/537.36' if mobile else 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 Chrome/144.0.0.0 Safari/537.36');page=ctx.new_page();page.set_content(html);page.add_style_tag(content=css);page.evaluate(f,{});page.wait_for_timeout(250)
   live=page.evaluate('__liveMeta()'); print(rev,name,[(k,v['text']) for k,v in live.items()],flush=True)
   chart=page.locator('#detailMetricChart').evaluate('(c)=>c.toDataURL()'); chartsha=hashlib.sha256(chart.encode()).hexdigest()
   if previous: print('chart identical',chartsha==previous,flush=True);assert chartsha==previous
   previous=chartsha
   grid=page.locator('#nocLiveLayout .latency-metric-cards').first
   if not grid.count(): grid=page.locator('.latency-metric-cards').first
   grid.screenshot(path=str(out/f'{name}_{rev}_gui.png'))
   page.evaluate('T.manual("full")');cap=page.evaluate('window.__captures.at(-1)');data=base64.b64decode(cap['imageData'].split(',',1)[1]);im=Image.open(BytesIO(data));im.load();(out/f'{name}_{rev}_full.png').write_bytes(data)
   clone=page.evaluate('window.__cloneMeta||null'); print('clone',clone,flush=True)
   result.append({'name':name,'rev':rev,'chart_sha256_dataurl':chartsha,'live':live,'clone':clone,'png':[im.width,im.height]});ctx.close()
 b.close()
(out/'comparison.json').write_text(json.dumps(result,indent=2))
