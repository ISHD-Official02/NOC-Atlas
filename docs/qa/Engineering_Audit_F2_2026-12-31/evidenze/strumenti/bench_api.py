# API and memory in normal use, 533 destinations, 5 repetitions, alternated.
import statistics,sys
from lab import *
n,reps=533,5; out={"base":[],"work":[]}; P=dict(changes="/api/latency/changes",light="/api/latency/monitors/light",summary="/api/status/summary",ops="/api/operations/summary",worst="/api/status/worst-destinations",inventory="/api/targets/inventory",mtr="/api/mtr/targets",analytics24h="/api/latency/monitor/analytics?id=m1&period=24h")
tpl={v:f"/tmp/hr_{v}/data" for v in out}
for k in range(reps):
    for j,v in enumerate(("base","work") if k%2==0 else ("work","base")):
        root=f"/tmp/ba_{v}"; shutil.rmtree(root,ignore_errors=True); shutil.copytree(tpl["base"],root+"/data"); a=App(v,25400+2*k+j,[mon(i,i%7==0) for i in range(n)],[path(0),path(1),path(2,True),path(3,True)],root=root,keep=True); a.post("/api/latency/start"); a.post("/api/mtr/start-all"); time.sleep(12); r={}
        for e,u in P.items():
            l=[]
            for _ in range(15): t=time.perf_counter(); a.raw(u); l.append((time.perf_counter()-t)*1000)
            r["api_"+e+"_ms"]=round(statistics.median(l),2)
        r["rss_picco_mb"]=int(re.search(r"VmHWM:\s+(\d+)",open(f"/proc/{a.p.pid}/status").read()).group(1))//1024; r["thread"]=a.threads(); r["handle"]=a.fds(); a.stop(); out[v].append(r)
print(f"{'metrica':24}{'baseline':>10}{'nuova':>10}   min-max")
for k in out["base"][0]: b,w=[x[k] for x in out["base"]],[x[k] for x in out["work"]]; print(f"{k:24}{statistics.median(b):>10}{statistics.median(w):>10}   {min(b)}-{max(b)} / {min(w)}-{max(w)}")
json.dump(out,open("/home/claude/w/f2/evidence/bench_api_533.json","w"),indent=1)
