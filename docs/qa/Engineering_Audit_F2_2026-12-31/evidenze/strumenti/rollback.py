# new -> baseline -> new on the same data folder.
from lab import *
import glob
root="/tmp/rb_test"; shutil.rmtree(root,ignore_errors=True); T=[]; R={}
def state(a):
    m={x["id"]:(x["name"],x["host"],x["group"],x["intervalMs"],x["useGlobalInterval"],x["enabled"]) for x in a.mons()}; t=a.get("/api/mtr/targets"); t=t if isinstance(t,list) else t["targets"]; s=a.get("/api/settings"); return m,sorted((x["name"],x["target"]) for x in t),{k:s.get(k) for k in("historyRetentionDays","saveLatencyHistory","highLatencyMs","mtrTableLayout","uiTheme")}
lines=lambda:sum(1 for f in glob.glob(root+"/data/history/monitors/*.jsonl") for _ in open(f)); bad=lambda:sum(1 for f in glob.glob(root+"/data/history/monitors/*.jsonl") for l in open(f) if not l.startswith("{") or not l.rstrip().endswith("}"))
a=App("work",25500,[mon(i,i%2==1,useGlobalInterval=False,intervalMs=2000) for i in range(12)],[path(0),path(1,True)],root=root,keep=True); s=a.get("/api/settings"); a.post("/api/settings",{**s,"historyRetentionDays":90,"highLatencyMs":222,"uiTheme":"dark","mtrTableLayout":"compact"}); a.post("/api/latency/monitors/add",dict(name="Città È",host="192.0.2.200",group="Nuovo",useGlobalInterval=True,timeoutMs=1000,packetSize=32,mode="ipv4",enabled=True)); a.post("/api/latency/start"); a.post("/api/mtr/start-all"); time.sleep(15); ref=state(a); a.stop(); T.append(("nuova",lines(),bad(),True))
for k,v in enumerate(("base","work")):
    a=App(v,25501+k,root=root,keep=True); same=state(a)==ref; h=json.loads(a.raw("/api/latency/monitor/analytics?id=m1&period=1h")); n=len(h.get("history",[])); a.post("/api/latency/start"); time.sleep(12); same=same and state(a)==ref; a.stop(); T.append(({"base":"baseline","work":"nuova di nuovo"}[v],lines(),bad(),same,f"grafico 1h: {n} bucket"))
R=dict(passaggi=T,esito="PASS" if all(t[3] for t in T) and all(t[2]==0 for t in T) and T[0][1]<T[1][1]<T[2][1] else "FAIL"); print(json.dumps(R,ensure_ascii=False,indent=1)); json.dump(R,open("/home/claude/w/f2/evidence/rollback.json","w"),ensure_ascii=False,indent=1)
