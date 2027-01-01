from pathlib import Path
from playwright.sync_api import sync_playwright
import json,shutil,os,hashlib,rarfile,sys
root=Path(__file__).resolve().parents[1];r=rarfile.RarFile(sys.argv[1] if len(sys.argv)>1 else str(root.parent/'NOC_Atlas_Signal_Master_Unico_2026-11-28.rar')); base={k:r.read('prototipo/'+k).decode() for k in ('app.js','style.css','index.html')};new={k:(root/'prototipo'/k).read_text() for k in base};results=[]
def load(p,src,query):
 js=src['app.js'].replace('new URLSearchParams(location.search)','new URLSearchParams('+json.dumps(query)+')');p.set_content(src['index.html'].replace('<link rel="stylesheet" href="style.css">','<style>'+src['style.css']+'</style>').replace('<script src="app.js"></script>','<script>'+js+'</script>'));p.wait_for_function('!!window.__preview');p.evaluate('()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r)))')
def snapshot(p):
 a=p.evaluate('''()=>{let c=document.querySelector('#plot');return {canvas:c.toDataURL(),stats:__preview.stats,rect:[c.getBoundingClientRect().width,c.getBoundingClientRect().height],overflow:document.documentElement.scrollWidth>innerWidth}}''');a['canvas']=hashlib.sha256(a['canvas'].encode()).hexdigest();return a
with sync_playwright() as pw:
 b=pw.chromium.launch(executable_path=os.environ.get('CHROMIUM_PATH') or shutil.which('chromium'),args=['--no-sandbox','--disable-dev-shm-usage']); print(b.version,flush=True)
 for w,h in [(1486,1024),(390,844),(844,390),(834,1194),(1194,834)]:
  p1=b.new_page(viewport={'width':w,'height':h},timezone_id='Europe/Rome');p2=b.new_page(viewport={'width':w,'height':h},timezone_id='Europe/Rome');load(p1,base,'?live=0');load(p2,new,'?live=0')
  for theme in ['dark','light']:
   for period in ['1h','3h','6h','12h','24h','7d','30d','custom']:
    for p in (p1,p2):p.evaluate('([t,p])=>__preview.set(0,t,p)',[theme,period]);p.evaluate('()=>new Promise(r=>requestAnimationFrame(r))')
    a,c=snapshot(p1),snapshot(p2);row={'viewport':[w,h],'theme':theme,'period':period,'pixels_identical':a['canvas']==c['canvas'],'stats_identical':a['stats']==c['stats'],'dimensions_identical':a['rect']==c['rect'],'no_overflow':not c['overflow']};results.append(row);assert all(row[k] for k in ('pixels_identical','stats_identical','dimensions_identical','no_overflow')),row
  p1.close();p2.close();print(w,h,'PASS',flush=True)
 b.close()
(root/'qa'/'parita_canvas_80.json').write_text(json.dumps(results,indent=2));print('PASS',len(results))
