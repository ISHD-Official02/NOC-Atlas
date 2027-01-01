from pathlib import Path
from playwright.sync_api import sync_playwright
from bs4 import BeautifulSoup
import json,re
root=Path(__file__).parent; p=root/'work/web'; js=(p/'app.js').read_text()
def part(a,b):return js[js.index(a):js.index(b,js.index(a))]
funcs=part('function firstFiniteNumber(', 'function summarizeLatencyRows(')+part('function rowTimestampRaw(','function pointTimeMs(')+part('function makeBucketSummaryRow(','function summarizeLongRangeLatency(')+part('function normalizeLatencyHistoryRows(','function effectiveHistoryPointLimit(')+part('/* Phase 7 —','function wirePrecision(')
# The production renderer uses a real CanvasRenderingContext2D; only networking, app boot, and unrelated globals stubbed.
fixture='''(cfg)=>{const $=s=>document.querySelector(s),settings={language:'it',highLatencyMs:150};const storage=new Map(),localStorage={get length(){return storage.size},key(i){return [...storage.keys()][i]},getItem(k){return storage.get(k)??null},setItem(k,v){storage.set(k,String(v));},removeItem(k){storage.delete(k)}};let selectedMonitor='mel',lastChartGeometry,lastChartPoints;const chartPalette=()=>({}),cleanCanvasState=()=>{},chartYAxisMode=()=> 'auto',periodDurationMs=()=>3600000,selectedMonitorIntervalSec=()=>30,ms=v=>v.toFixed(1)+' ms';const canvas=$('#detailMetricChart');const base=Date.parse('2026-11-29T00:00:00Z');function rows(vals){return vals.map((z,i)=>({start:new Date(base+i*30000).toISOString(),end:new Date(base+i*30000).toISOString(),avgLatencyExactMs:z,minLatencyExactMs:z,maxLatencyExactMs:z,received:1,sent:1,status:z>=150?'HIGH LATENCY':'UP',lossPercent:0}))};const snap=id=>({id,host:id+'.example',mode:'auto',highLatencyMs:150});const stable=(n,z)=>Array.from({length:n},(_,i)=>z+(i%5-2));document.body.classList.add('theme-'+cfg.theme);localStorage.setItem('nocPrecisionFull',cfg.full?'1':'0');
'''+funcs+'''
function sample(id,data,max){selectedMonitor=id;drawPrecisionChart(canvas,data,'1h',{maxLatencyExactMs:max},snap(id));const c=canvas.getContext('2d');const pixels=lastChartGeometry.peakMarkers.map(p=>{const x=Math.round(p.x*canvas.width/canvas.getBoundingClientRect().width),y=Math.round(p.y*canvas.height/canvas.getBoundingClientRect().height);const around=[];for(let dy=-2;dy<=2;dy++)for(let dx=-2;dx<=2;dx++)around.push([...c.getImageData(x+dx,y+dy,1,1).data]);return {value:p.value,rgba:[...c.getImageData(x,y,1,1).data],around}});return {w:canvas.width,h:canvas.height,threshold:lastChartGeometry.rttThresholds,peaks:pixels,meta:$('#precisionThresholds').textContent,metaTitle:$('#precisionThresholds').title,max:$('#precisionPeaks').textContent};}
const mel=sample('mel',rows([...stable(30,306),325]),325);const den=sample('den',rows([...stable(30,227),262,324,227]),324);return {mel,den};}'''
soup=BeautifulSoup((p/'index.html').read_text(),'html.parser');shell=soup.select_one('.chart-shell.pro-latency-chart');assert shell
# Use actual chart shell with actual production CSS, no backend or other app surfaces.
html='<!doctype html><html><head><meta name="viewport" content="width=device-width, initial-scale=1"></head><body><main id="view-latency"><div id="nocLiveLayout">'+str(shell)+'</div></main></body></html>'
with sync_playwright() as pw:
 browser=pw.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox']);print('Chromium',browser.version,flush=True);out=[]
 for w,h in [(360,740),(832,384),(1440,900)]:
  for theme in ['hybrid','light']:
   for full in [False,True]:
    page=browser.new_page(viewport={'width':w,'height':h});page.set_content(html);page.add_style_tag(content=(p/'style.css').read_text());page.add_style_tag(content=f'body{{margin:0}} #view-latency{{display:block!important}} #nocLiveLayout{{display:block!important; width:100%!important;max-width:100%!important}} #detailMetricChart{{width:{min(w-24,900)}px!important;height:300px!important;display:block!important}}');r=page.evaluate(fixture,{'theme':theme,'full':full});
    assert r['mel']['threshold']['baseline']==306 and not r['mel']['peaks'],r
    assert r['mel']['threshold']['warn']==343 and '343 ms' in r['mel']['metaTitle'],r
    assert {x['value'] for x in r['den']['peaks']}=={262,324},r
    assert r['den']['threshold']['crit']==296 and '324.0 ms' in r['den']['max'],r
    # A sampled marker center should have the correct RGB, not just threshold metadata.
    expected={262:[246,181,75] if theme=='hybrid' else [152,96,0],324:[255,107,107] if theme=='hybrid' else [189,38,57]}
    for px in r['den']['peaks']:
     assert any(all(abs(a-b)<=8 for a,b in zip(pixel[:3],expected[px['value']])) for pixel in px['around']),(w,theme,full,px)
    out.append(dict(w=w,h=h,theme=theme,full=full,**r));print('PASS',w,theme,'full' if full else 'adaptive','canvas',r['den']['w'],r['den']['h'],flush=True);page.close()
 browser.close();(root/'render_results.json').write_text(json.dumps(out,indent=2));print('PASS 12 real Canvas scenarios (offline fixtures)',flush=True)
