import sys,os,json,time,random,shutil,subprocess,re,datetime,urllib.request,ssl,threading,statistics
from playwright.sync_api import sync_playwright
variant,n,secs,clients=sys.argv[1],int(sys.argv[2]),int(sys.argv[3]),int(sys.argv[4])
root=f"/tmp/e2e_{variant}_{n}"; shutil.rmtree(root,ignore_errors=True); os.makedirs(root+"/tmp"); os.makedirs(root+"/data/history/monitors")
shutil.copy(f"/home/claude/w/e2e/f2{variant}/noc",root+"/noc")
rnd=random.Random(5); now=time.time()
def iso(t): return datetime.datetime.fromtimestamp(t,datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%S.%f")+"Z"
mons=[];
for i in range(n):
    host=f"192.0.2.{i%250}" if i%7 else f"2001:db8::{i:x}"
    mons.append(dict(id=f"m{i:03d}",name=f"Destinazione {i:03d}",host=host,group=f"Gruppo {i%12:02d}",tags="",notes="",intervalMs=30000,useGlobalInterval=True,timeoutMs=1000,packetSize=32,highLatencyMs=150,lossThreshold=20,mode="ipv6" if i%7==0 else "ipv4",enabled=True))
    with open(f"{root}/data/history/monitors/m{i:03d}_history.jsonl","w") as f:
        for k in range(2880):
            t=now-(2880-k)*30-5; lost=rnd.random()<.01; v=5+i%60+rnd.random()*5
            r=dict(time=iso(t),sampleTimestamp=iso(t),monitorId=f"m{i:03d}",monitorName=f"Destinazione {i:03d}",host=host,latency=-1 if lost else round(v),latencyExactMs=-1 if lost else round(v,3),status="TIMEOUT" if lost else "UP",loss=1,jitter=-1 if lost else 1,jitterExactMs=-1 if lost else 1.2,rawSampleVersion=2,icmpSent=True,icmpReceived=not lost,timeoutAfterSend=lost,intervalSec=30)
            f.write(json.dumps(r,separators=(",",":"))+"\n")
json.dump(mons,open(root+"/data/monitors.json","w"))
json.dump([dict(id=f"t{i}",name=f"Percorso {i}",target=f"198.51.100.{i+1}" if i%2==0 else f"2001:db8:9::{i+1}",group="WinMTR",intervalMs=1000,timeoutMs=1000,maxHops=30,resolveDNS=False,mode="auto",packetSize=64,enabled=True) for i in range(4)],open(root+"/data/mtr_targets.json","w"))
env=dict(os.environ,TMPDIR=root+"/tmp"); port=20000+n+(5000 if variant=="work" else 0)
log=open(root+"/out.log","w"); t0=time.time()
p=subprocess.Popen([root+"/noc","--no-browser",f"--port={port}"],env=env,stdout=log,stderr=log,cwd=root)
ctx=ssl.create_default_context(); ctx.check_hostname=False; ctx.verify_mode=ssl.CERT_NONE
op=urllib.request.build_opener(urllib.request.ProxyHandler({}),urllib.request.HTTPSHandler(context=ctx))
while True:
    try: op.open(f"https://127.0.0.1:{port}/api/health",timeout=5).read(); break
    except Exception as e:
        if time.time()-t0>120: raise
        time.sleep(.05)
res=dict(variant=variant,n=n,startup_s=round(time.time()-t0,2))
def cpu(): 
    a=open(f"/proc/{p.pid}/stat").read().rsplit(")",1)[1].split(); return (int(a[11])+int(a[12]))/100
def rss(k="VmRSS"): return int(re.search(k+r":\s+(\d+)",open(f"/proc/{p.pid}/status").read()).group(1))//1024
time.sleep(.5); url=re.search(r"https://127\S+#token=\S+",open(root+"/out.log").read()).group(0)
base=url.split("#")[0]; out=f"/home/claude/w/f2/evidence/gui_{variant}_{n}"; os.makedirs(out,exist_ok=True); errs=[]
lat={}
with sync_playwright() as pw:
    b=pw.chromium.launch(executable_path="/usr/bin/google-chrome",args=["--no-sandbox","--ignore-certificate-errors"])
    c=b.new_context(ignore_https_errors=True,viewport=dict(width=1600,height=950)); pg=c.new_page()
    pg.on("console",lambda m: errs.append(m.type+": "+m.text[:200]+" @"+str(m.location.get("url",""))) if m.type in("error","warning") else None); pg.on("pageerror",lambda e: errs.append("pageerror: "+str(e)[:300]))
    pg.on("requestfinished",lambda r: lat.setdefault(re.sub(r"\?.*","",r.url.replace(base,"/")),[]).append(r.timing["responseEnd"]))
    pg.on("response",lambda r: errs.append(f"HTTP {r.status} {r.url[:120]}") if r.status>=400 else None)
    pg.add_init_script("window.__lt=[];new PerformanceObserver(l=>l.getEntries().forEach(e=>__lt.push(e.duration))).observe({entryTypes:['longtask']})")
    pg.goto(url); pg.wait_for_timeout(4000)
    api=lambda path,method="GET",body=None: pg.evaluate("""async([u,m,b])=>{const o={method:m,credentials:'same-origin',headers:{'Content-Type':'application/json','X-NOC-Request':'1','X-Requested-With':'XMLHttpRequest'}};if(b)o.body=JSON.stringify(b);const r=await fetch(u,o);const t=await r.text();return [r.status,t.length,t.slice(0,300)]}""",[path,method,body])
    print(api("/api/latency/start","POST",{}),api("/api/mtr/start-all","POST",{}),file=sys.stderr)
    others=[]
    for k in range(clients-1):
        q=c.new_page(); q.goto(base); others.append(q)
    cdp=c.new_cdp_session(pg); cdp.send("Performance.enable")
    met=lambda:{m["name"]:m["value"] for m in cdp.send("Performance.getMetrics")["metrics"]}
    pg.bring_to_front(); res["views"]={}
    for view in ["dashboard","latency","mtr","destinations","events"]:
        pg.evaluate("v=>(document.querySelector(`button.nav[data-view=\"${v}\"]`)).click()",view); pg.wait_for_timeout(2500)
        pg.evaluate("__lt.length=0"); a,ca,ta=met(),cpu(),time.time(); pg.wait_for_timeout(secs*1000); z,cz,tz=met(),cpu(),time.time(); d=tz-ta
        lt=pg.evaluate("__lt")
        res["views"][view]=dict(server_cpu_pct=round(100*(cz-ca)/d,1),browser_task_pct=round(100*(z["TaskDuration"]-a["TaskDuration"])/d,1),script_pct=round(100*(z["ScriptDuration"]-a["ScriptDuration"])/d,1),heap_mb=round(z["JSHeapUsedSize"]/1e6,1),nodes=int(z["Nodes"]),longtasks=len(lt),longtask_max_ms=round(max(lt or [0])),rss_mb=rss())
        pg.screenshot(path=f"{out}/{view}.png")
    res["dup_ids"]=pg.evaluate("(()=>{const m={};document.querySelectorAll('[id]').forEach(e=>m[e.id]=(m[e.id]||0)+1);return Object.keys(m).filter(k=>m[k]>1)})()")
    res["rss_peak_mb"]=rss("VmHWM")
    st=json.loads(pg.evaluate("async()=>await (await fetch('/api/latency/monitors',{credentials:'same-origin'})).text()"))
    arr=st if isinstance(st,list) else st.get("monitors",[])
    res["sent_min_max"]=[min(m["sent"] for m in arr),max(m["sent"] for m in arr)]; res["loss_bad"]=[m["id"] for m in arr if m["sent"]-m["received"]!=(m.get("timeouts",m.get("timeoutCount",0)))]; res["snapkeys"]=[k for k in arr[0] if "imeout" in k or "oss" in k]
    res["api_ms_p50_max"]={k:[round(statistics.median(v)),round(max(v)),len(v)] for k,v in lat.items() if "/api/" in k and len(v)>1}
    b.close()
res["errors"]=sorted(set(errs)); res["error_count"]=len(errs)
p.send_signal(2); t1=time.time(); p.wait(30); res["shutdown_s"]=round(time.time()-t1,2); res["exit"]=p.returncode
print(json.dumps(res,indent=1)); json.dump(res,open(f"/home/claude/w/f2/evidence/e2e_{variant}_{n}.json","w"),indent=1)
