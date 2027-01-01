import sys,random,datetime
from lab import *
n=533; T="/tmp/hr"; iso=lambda t: datetime.datetime.fromtimestamp(t,datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%S.%f")+"Z"; out={}
for j,v in enumerate(("base","work")):
    root=f"{T}_{v}"; shutil.rmtree(root,ignore_errors=True); os.makedirs(root+"/data/history/monitors"); rnd=random.Random(5); now=1767190000 if False else time.time()//86400*86400
    for i in range(n):
        with open(f"{root}/data/history/monitors/m{i}_history.jsonl","w") as f:
            for k in range(1200): t=now-(1200-k)*30; x=5+rnd.random()*50; f.write(json.dumps(dict(time=iso(t),sampleTimestamp=iso(t),monitorId=f"m{i}",monitorName=f"D{i}",host="x",latency=round(x),latencyExactMs=round(x),status="UP",loss=0,jitter=1,jitterExactMs=1,rawSampleVersion=2,icmpSent=True,icmpReceived=True,intervalSec=30))+"\n")
    a=App(v,25300+j,[mon(i) for i in range(n)],root=root,keep=True); r0=a.rss(); t=time.time(); d=a.raw("/api/latency/history"); el=time.time()-t; import hashlib
    j_=json.loads(d); [m.pop(k,None) for m in j_ for k in("currentDuration","stateSince","nextCheck","lastCheck","healthIssue","downtime")]; out[v]=json.dumps(j_,sort_keys=True); pk=int(re.search(r"VmHWM:\s+(\d+)",open(f"/proc/{a.p.pid}/status").read()).group(1))//1024
    print(v,"RAM prima",r0,"MB, picco",pk,"MB, risposta",len(d)//1000000,"MB in",round(el,2),"s",flush=True); a.stop()
print("stesso contenuto:",out["base"]==out["work"],len(out["base"]))
