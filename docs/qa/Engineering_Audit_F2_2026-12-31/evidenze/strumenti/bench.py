# bench.py <n> <clients> <reps> <secs> : baseline and new build alternate, same data and load.
import sys,os,json,time,shutil,subprocess,re,urllib.request,ssl,statistics
sys.argv,args=[ 'x' ],sys.argv[1:]
from playwright.sync_api import sync_playwright
n,clients,reps,secs=map(int,args[:4]); import random,datetime
T=f"/tmp/bench_{n}"; shutil.rmtree(T,ignore_errors=True); os.makedirs(T+"/tpl/data/history/monitors"); rnd=random.Random(5); now=time.time()
iso=lambda t: datetime.datetime.fromtimestamp(t,datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%S.%f")+"Z"; mons=[]
for i in range(n):
    host=f"192.0.2.{i%250}" if i%7 else f"2001:db8::{i:x}"
    mons.append(dict(id=f"m{i:03d}",name=f"Destinazione {i:03d}",host=host,group=f"Gruppo {i%12:02d}",tags="",notes="",intervalMs=30000,useGlobalInterval=True,timeoutMs=1000,packetSize=32,highLatencyMs=150,lossThreshold=20,mode="ipv6" if i%7==0 else "ipv4",enabled=True))
    with open(f"{T}/tpl/data/history/monitors/m{i:03d}_history.jsonl","w") as f:
        for k in range(2880):
            t=now-(2880-k)*30-5; lost=rnd.random()<.01; v=5+i%60+rnd.random()*5
            f.write(json.dumps(dict(time=iso(t),sampleTimestamp=iso(t),monitorId=f"m{i:03d}",monitorName=f"Destinazione {i:03d}",host=host,latency=-1 if lost else round(v),latencyExactMs=-1 if lost else round(v,3),status="TIMEOUT" if lost else "UP",loss=1,jitter=-1 if lost else 1,jitterExactMs=-1 if lost else 1.2,rawSampleVersion=2,icmpSent=True,icmpReceived=not lost,timeoutAfterSend=lost,intervalSec=30),separators=(",",":"))+"\n")
json.dump(mons,open(T+"/tpl/data/monitors.json","w"))
json.dump([dict(id=f"t{i}",name=f"Percorso {i}",target=f"198.51.100.{i+1}" if i%2==0 else f"2001:db8:9::{i+1}",group="WinMTR",intervalMs=1000,timeoutMs=1000,maxHops=30,resolveDNS=False,mode="auto",packetSize=64,enabled=True) for i in range(4)],open(T+"/tpl/data/mtr_targets.json","w"))
ctx=ssl.create_default_context(); ctx.check_hostname=False; ctx.verify_mode=ssl.CERT_NONE
op=urllib.request.build_opener(urllib.request.ProxyHandler({}),urllib.request.HTTPSHandler(context=ctx)); out={"base":[],"work":[]}
def one(v,port):
    r=f"{T}/{v}"; shutil.rmtree(r,ignore_errors=True); shutil.copytree(T+"/tpl",r); os.makedirs(r+"/tmp"); shutil.copy(f"/home/claude/w/e2e/f2{v}/noc",r+"/noc"); os.sync(); log=open(r+"/out.log","w"); t0=time.time()
    p=subprocess.Popen([r+"/noc","--no-browser",f"--port={port}"],env=dict(os.environ,TMPDIR=r+"/tmp"),stdout=log,stderr=log,cwd=r)
    while True:
        try: op.open(f"https://127.0.0.1:{port}/api/health",timeout=5).read(); break
        except Exception:
            if time.time()-t0>120: raise
            time.sleep(.02)
    res=dict(startup_s=round(time.time()-t0,3)); cpu=lambda:sum(map(int,open(f"/proc/{p.pid}/stat").read().rsplit(")",1)[1].split()[11:13]))/100
    kb=lambda k:int(re.search(k+r":\s+(\d+)",open(f"/proc/{p.pid}/status").read()).group(1))/1024
    time.sleep(.5); url=re.search(r"https://127\S+#token=\S+",open(r+"/out.log").read()).group(0); base=url.split("#")[0]
    with sync_playwright() as pw:
        b=pw.chromium.launch(executable_path="/usr/bin/google-chrome",args=["--no-sandbox","--ignore-certificate-errors"]); c=b.new_context(ignore_https_errors=True,viewport=dict(width=1600,height=950)); pg=c.new_page(); pg.goto(url); pg.wait_for_timeout(3000)
        post="async u=>{await fetch(u,{method:'POST',credentials:'same-origin',headers:{'Content-Type':'application/json','X-NOC-Request':'1','X-Requested-With':'XMLHttpRequest'},body:'{}'})}"
        pg.evaluate(post,"/api/latency/start"); pg.evaluate(post,"/api/mtr/start-all"); others=[]
        for _ in range(clients-1): q=c.new_page(); q.goto(base); others.append(q)
        pg.bring_to_front(); pg.wait_for_timeout(3000)
        get="async u=>{const t=performance.now();const r=await fetch(u,{credentials:'same-origin'});await r.text();return performance.now()-t}"
        for view in ("dashboard","latency"):
            pg.evaluate("v=>document.querySelector(`button.nav[data-view=\"${v}\"]`).click()",view); pg.wait_for_timeout(2500); a,t=cpu(),time.time(); pg.wait_for_timeout(secs*1000); res[f"cpu_{view}_pct"]=round(100*(cpu()-a)/(time.time()-t),2)
        for name,u in dict(changes="/api/latency/changes",status="/api/status",mtr="/api/mtr/targets",ops="/api/operations/intelligence",history="/api/latency/history?id=m001&period=24h").items(): res[f"api_{name}_ms"]=round(statistics.median(pg.evaluate(get,u) for _ in range(9)),2)
        arr=json.loads(pg.evaluate("async()=>await (await fetch('/api/latency/monitors',{credentials:'same-origin'})).text()")); arr=arr if isinstance(arr,list) else arr["monitors"]
        res["probes_sent"]=sum(m["sent"] for m in arr); res["elapsed_s"]=round(time.time()-t0,1); res["skips"]=sum(m.get("schedulerSkipCount",0) for m in arr); b.close()
    res["rss_peak_mb"]=round(kb("VmHWM"),1); p.send_signal(2); p.wait(30); res["exit"]=p.returncode; return res
for k in range(reps):
    for j,v in enumerate(("base","work") if k%2==0 else ("work","base")): r=one(v,21000+k*2+j); out[v].append(r); print(v,json.dumps(r),flush=True)
med=lambda v,k:statistics.median(x[k] for x in out[v]); print(f"{'metrica':22}{'baseline':>10}{'nuova':>10}{'diff':>9}   min-max base / nuova")
for k in out["base"][0]: 
    b,w=med("base",k),med("work",k); print(f"{k:22}{b:>10}{w:>10}{w-b:>+9.2f}   {min(x[k] for x in out['base'])}-{max(x[k] for x in out['base'])} / {min(x[k] for x in out['work'])}-{max(x[k] for x in out['work'])}")
json.dump(dict(n=n,clients=clients,reps=reps,secs=secs,runs=out),open(f"/home/claude/w/f2/evidence/bench_{n}_{clients}.json","w"),indent=1); shutil.rmtree(T)
