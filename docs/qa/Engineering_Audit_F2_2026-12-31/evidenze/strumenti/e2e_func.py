import sys,os,json,time,shutil,subprocess,re,secrets,glob
from playwright.sync_api import sync_playwright
v=sys.argv[1]; root=f"/tmp/fn_{v}"; src=f"/tmp/e2e_{v}_200"
shutil.rmtree(root,ignore_errors=True); shutil.copytree(src,root,ignore=shutil.ignore_patterns("out.log")); 
s=json.load(open(root+"/data/monitors.json"))[:30]; json.dump(s,open(root+"/data/monitors.json","w"))
pw_=secrets.token_urlsafe(14); port=23100+(1 if v=="work" else 0); R={}; errs=[]
def start(first):
    e=dict(os.environ,TMPDIR=root+"/tmp"); 
    if first: e["NOC_ADMIN_PASSWORD"]=pw_
    lg=open(root+"/out.log","a"); p=subprocess.Popen([root+"/noc","--no-browser","--lan","--lan-setup",f"--port={port}"] if first else [root+"/noc","--no-browser","--lan",f"--port={port}"],env=e,stdout=lg,stderr=lg); time.sleep(2.5); return p
def ok(k,c,d=""): R[k]=("PASS" if c else "FAIL")+(f" ({d})" if d!="" else "")
p=start(True); url=f"https://127.0.0.1:{port}/"; out=f"/home/claude/w/f2/evidence/func_{v}"; os.makedirs(out,exist_ok=True)
r2=subprocess.run([root+"/noc","--no-browser",f"--port={port+50}"],env=dict(os.environ,TMPDIR=root+"/tmp"),capture_output=True,text=True,timeout=20); ok("seconda istanza rifiutata",r2.returncode==0 and "gia in esecuzione" in r2.stdout)
with sync_playwright() as pw:
    b=pw.chromium.launch(executable_path="/usr/bin/google-chrome",args=["--no-sandbox","--ignore-certificate-errors"])
    c=b.new_context(ignore_https_errors=True,viewport=dict(width=1600,height=950)); g=c.new_page()
    g.on("pageerror",lambda e: errs.append(str(e)[:200])); g.goto(url); g.wait_for_timeout(1500)
    ok("login richiesto",g.is_visible("#loginOverlay"))
    ok("API senza sessione = 401",c.request.get(url+"api/latency/monitors").status==401)
    g.fill("#loginPassword","errata"); g.click("#loginBtn"); g.wait_for_timeout(1200); ok("password errata respinta",g.is_visible("#loginOverlay"))
    g.fill("#loginPassword",pw_); g.click("#loginBtn"); g.wait_for_timeout(3000); ok("login corretto",not g.is_visible("#loginOverlay"))
    cook=[x for x in c.cookies()]; ok("cookie Secure/HttpOnly/SameSite",all(x["secure"] and x["httpOnly"] and x["sameSite"] in("Strict","Lax") for x in cook),len(cook))
    def api(path,body=None,m=None):
        return g.evaluate("""async([u,b,m])=>{const r=await fetch(u,{method:m||(b?'POST':'GET'),credentials:'same-origin',headers:{'Content-Type':'application/json'},body:b?JSON.stringify(b):undefined});return [r.status,await r.text()]}""",[path,body,m])
    def mons(): 
        d=json.loads(api("/api/latency/monitors")[1]); return d if isinstance(d,list) else d["monitors"]
    api("/api/latency/start",{}); 
    a=api("/api/latency/monitors/add",dict(name="Prova È|Città",host="192.0.2.77",group="Test",useGlobalInterval=True,timeoutMs=1000,packetSize=32,mode="ipv4",enabled=True)); m=[x for x in mons() if x["host"]=="192.0.2.77" and x["group"]=="Test"]; ok("aggiunta destinazione",a[0]==200 and len(m)==1,a[1][:80] if not m else "")
    if m:
        x=dict(m[0]); u=api("/api/latency/monitors/update",dict(id=x["id"],name="Rinominata",host=x["host"],group="Test2",useGlobalInterval=True,timeoutMs=900,packetSize=32,mode="ipv4",enabled=True)); ok("modifica",u[0]==200 and any(y["name"]=="Rinominata" for y in mons()))
        n0=len(mons()); d=api("/api/latency/monitors/delete",dict(id=x["id"])); ok("eliminazione",d[0]==200 and len(mons())==n0-1)
    ok("HTML in un nome non eseguito",api("/api/latency/monitors/add",dict(name="<img src=x onerror=window.__xss=1>",host="192.0.2.99",group="X",useGlobalInterval=True,timeoutMs=1000,packetSize=32,mode="ipv4",enabled=True))[0]==200)
    for w in ["dashboard","latency","destinations","events"]:
        g.evaluate("v=>document.querySelector(`button.nav[data-view=\"${v}\"]`).click()",w); g.wait_for_timeout(1500)
    R["HTML in un nome non eseguito"]="PASS" if not g.evaluate("window.__xss") else "FAIL"
    for path in ["latency/export/csv","latency/export/json","latency/export/txt","latency/report/md","mtr/export/csv","mtr/export/json","incidents/export","targets/inventory/export/csv","targets/inventory/export/md","latency/history/export/csv?monitorId=m001&period=24h","latency/history/export/json?monitorId=m001&period=24h","reliability/export/csv","operations/report"]:
        r=api("/api/"+path); good=r[0]==200 and len(r[1])>2
        if "json" in path:
            try: json.loads(r[1])
            except Exception: good=False
        ok("export "+path.split("?")[0],good,f"{r[0]}, {len(r[1])} byte")
    for per in ["live","1h","24h","7d","30d"]:
        r=api(f"/api/latency/graph-data?monitorId=m001&period={per}"); ok("grafico "+per,r[0]==200 and len(r[1])>200,len(r[1]))
    g.evaluate("document.querySelector('button.nav[data-view=\"latency\"]').click()"); g.wait_for_timeout(2500)
    shots=lambda: sorted(glob.glob(root+"/data/exports/**/*.png",recursive=True)+glob.glob(root+"/exports/**/*.png",recursive=True))
    s0=len(shots()); g.click("#fullScreenshotBtn"); 
    for _ in range(40):
        g.wait_for_timeout(500)
        if len(shots())>s0: break
    ok("screenshot singolo",len(shots())==s0+1); 
    if len(shots())>s0: shutil.copy(shots()[-1],out+"/singolo.png")
    s0=len(shots()); g.click("#bulkScreenshotBtn"); g.wait_for_timeout(800); boxes=g.query_selector_all("#nocBulkOverlay .noc-bulk-target input"); 
    for q in boxes[:3]:
        if not q.is_checked(): q.click()
    g.wait_for_timeout(300); R["screenshot multipli, richiesti"]=g.inner_text("#nocBulkCount"); tot=g.evaluate("bulkScreenshotTotal()"); g.screenshot(path=out+"/multipli_dialog.png"); g.click("#nocBulkStart"); t=time.time()
    while time.time()-t<150:
        g.wait_for_timeout(1000)
        if not g.evaluate("bulkScreenshotBusy"): break
    ok("screenshot multipli",len(shots())-s0==tot,f"{len(shots())-s0}/{tot} in {time.time()-t:.0f}s")
    if len(shots())>s0: shutil.copy(shots()[-1],out+"/multiplo_ultimo.png")
    js="""()=>{const o=[];const W=innerWidth;if(document.documentElement.scrollWidth>W+1)o.push('overflow pagina '+document.documentElement.scrollWidth+'>'+W);
      document.querySelectorAll('main *').forEach(e=>{if(e.children.length||!e.textContent.trim())return;const r=e.getBoundingClientRect();if(!r.width||!r.height)return;const cs=getComputedStyle(e);if(cs.visibility==='hidden')return;
      if(/^[<\\d][\\d.,]*\\s?(ms|%)?$/.test(e.textContent.trim())&&(cs.overflowX!=='visible'&&e.scrollWidth>e.clientWidth+1))o.push('numero tagliato: '+e.className+' "'+e.textContent.trim()+'"')});return [...new Set(o)].slice(0,12)}"""
    st=c.storage_state()
    for nm,w,h,ds in [("tablet_verticale",800,1280,1.5),("tablet_orizzontale",1280,800,1.5),("telefono",390,844,3),("telefono_stretto",360,740,3)]:
        c2=b.new_context(ignore_https_errors=True,viewport=dict(width=w,height=h),device_scale_factor=ds,is_mobile=True,has_touch=True,storage_state=st,user_agent="Mozilla/5.0 (Linux; Android 16; SM-S938B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Mobile Safari/537.36"); q=c2.new_page(); q.on("pageerror",lambda e: errs.append(nm+": "+str(e)[:200])); q.goto(url); q.wait_for_timeout(2500); bad=[]
        for view in ["dashboard","latency","mtr","destinations"]:
            q.evaluate("v=>(document.querySelector(`button.nav[data-view=\"${v}\"]`)).click()",view); q.wait_for_timeout(1800); bad+=[view+": "+x for x in q.evaluate(js)]; q.screenshot(path=f"{out}/{nm}_{view}.png")
        ok("layout "+nm,not bad,"; ".join(bad)); c2.close()
    before=sorted((x["id"],x["name"]) for x in mons()); b.close()
p.send_signal(2); p.wait(30); ok("chiusura pulita",p.returncode==0); p=start(False)
with sync_playwright() as pw:
    b=pw.chromium.launch(executable_path="/usr/bin/google-chrome",args=["--no-sandbox"]); c=b.new_context(ignore_https_errors=True); g=c.new_page(); g.goto(url); g.wait_for_timeout(1500); g.fill("#loginPassword",pw_); g.click("#loginBtn"); g.wait_for_timeout(2500)
    d=g.evaluate("async()=>await (await fetch('/api/latency/monitors',{credentials:'same-origin'})).json()"); d=d if isinstance(d,list) else d["monitors"]; ok("configurazione e password dopo il riavvio",sorted((x["id"],x["name"]) for x in d)==before,len(d)); b.close()
p.send_signal(2); p.wait(30)
import urllib.request
ok("password mai scritta in chiaro",not any(pw_.encode() in open(f,"rb").read() for f in glob.glob(root+"/**/*",recursive=True) if os.path.isfile(f)))
ok("errori JavaScript",not errs,"; ".join(errs[:5])); json.dump(R,open(f"/home/claude/w/f2/evidence/func_{v}.json","w"),indent=1,ensure_ascii=False)
for k,x in R.items(): print(f"{k:48} {x}")
