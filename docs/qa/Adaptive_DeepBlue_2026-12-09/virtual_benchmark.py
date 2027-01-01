from pathlib import Path
import json, statistics, os
from playwright.sync_api import sync_playwright
root=Path(__file__).parent
base=(Path(os.environ['ATLAS_BASE_SOURCE'])/'web/app.js').read_text()
new=(Path(os.environ['ATLAS_SOURCE'])/'web/app.js').read_text()
# Run original functions in a real browser DOM; deterministic synthetic card builder.
fixture='''(code)=>{const src=code;const setup=()=>{}; const list=document.querySelector('#list');const state={rowHeight:86,scrollTop:0};let rows=0;let items=[];const card=m=>{rows++;return `<article data-id="${m.id}"><input type="checkbox"><b>${m.name}</b><span>${m.rtt}</span></article>`};
const api=eval(src+';({renderVirtualMonitorCards,bindVirtualMonitorScroll})');
const render=(listItems=items)=>api.renderVirtualMonitorCards(list,listItems,state,card,'<div>empty</div>','<footer>count</footer>',render);
window.T={init(n){items=Array.from({length:n},(_,i)=>({id:i,name:`Target ${i}`,rtt:10+i%100}));render();},render,scroll(y){state.scrollTop=y;list.scrollTop=y;render();},set(n,v){items[n].rtt=v;render();},rows:()=>rows,list,items};}'''
def extract(s):return s[s.index('function bindVirtualMonitorScroll('):s.index('function miniStatusSegments(')]
results=[]
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path='/usr/bin/chromium',headless=True,args=['--no-sandbox'])
 for n in [100,200,300,533,1000,2000]:
  for rev,src in [('GUI Fluid',base),('Adaptive',new)]:
   p=b.new_page(viewport={'width':1200,'height':900});p.set_content('<style>#list{height:520px;overflow:auto;width:500px;position:relative}.sentinel-virtual-spacer{position:relative}.sentinel-virtual-window{position:absolute;width:100%;top:0}article{height:86px;box-sizing:border-box;display:flex;align-items:center;gap:10px}</style><div id="list"></div>');p.evaluate(fixture,extract(src));p.evaluate('(n)=>T.init(n)',n)
   res=p.evaluate('''async()=>{const el=T.list; const row=el.querySelector('article');const observer=new MutationObserver(()=>{});observer.observe(el,{childList:true,subtree:true});let samples=[],added=0,removed=0;const take=()=>{for(const r of observer.takeRecords()){added+=r.addedNodes.length;removed+=r.removedNodes.length}};for(let i=0;i<30;i++){const t=performance.now();T.scroll(i);void el.offsetHeight;samples.push(performance.now()-t);take()};let same=row.isConnected;const stable=el.querySelector('article[data-id="0"]');T.set(0,777);take();const changed=el.querySelector('article[data-id="0"]').textContent.includes('777');const unaffected=el.querySelector('article[data-id="1"]');T.set(0,778);const unaffectedStable=unaffected.isConnected;observer.disconnect();let tail=true;if(T.items.length>=120){T.scroll(T.items.length*86);tail=!!el.querySelector(`article[data-id="${T.items.length-1}"]`)};return {samples,added,removed,same,changed,unaffectedStable,tail,count:el.querySelectorAll('article').length}}''');res.update(n=n,revision=rev,median=statistics.median(res['samples']),p95=sorted(res['samples'])[28]);assert res['changed'] and res['tail'],res
   if rev=='Adaptive':assert res['same'] and res['unaffectedStable'],res
   results.append(res);print(n,rev,{k:v for k,v in res.items() if k!='samples'},flush=True);p.close()
 b.close()
(root/'virtual_results.json').write_text(json.dumps(results,indent=2));print('PASS virtual DOM comparison 6 loads',flush=True)
