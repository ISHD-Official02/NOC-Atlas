# Four engines in the real program: isolated runs, then all together under growing load.
import json,time,sys
from lab import *
SET=dict(maxConcurrentMtr=4,maxConcurrentPings=64,defaultLatencyIntervalSec=5,performanceProfile="Custom",saveLatencyHistory=True,historyRetentionDays=30,reliabilityMode=True)
def run(name,m4,m6,t4,t6,secs,port):
    a=App("work",port,[mon(i,useGlobalInterval=False,intervalMs=5000) for i in range(m4)]+[mon(1000+i,True,useGlobalInterval=False,intervalMs=5000) for i in range(m6)],[path(i) for i in range(t4)]+[path(50+i,True) for i in range(t6)],SET); base=a.get("/api/settings"); a.post("/api/settings",{**base,**SET}); c0,t0=a.cpu(),time.time()
    if m4+m6: a.post("/api/latency/start")
    if t4+t6: a.post("/api/mtr/start-all")
    time.sleep(secs); el=time.time()-t0; cpu=round(100*(a.cpu()-c0)/el,1); d=a.get("/api/scheduler/diagnostics") if False else {}
    out=dict(prova=name,secondi=round(el),cpu_pct=cpu,rss_mb=a.rss(),handle=a.fds(),thread=a.threads(),motori={})
    ms=a.mons()
    for e,f in (("ICMP IPv4","IPv4"),("ICMP IPv6","IPv6")):
        x=[m for m in ms if (":" in m["host"])==(f=="IPv6")]
        if not x: continue
        S=sum(m["sent"] for m in x); R=sum(m["received"] for m in x)
        out["motori"][e]=dict(destinazioni=len(x),previste=round(len(x)*el/5),inviate=S,risposte=R,timeout=sum(m.get("timeoutCount",0) for m in x),loss_pct=round((S-R)*100/max(1,S),4),errori_dns=sum(m.get("dnsErrorCount",0) for m in x),saltate=sum(m.get("schedulerSkipCount",0) for m in x),backpressure=sum(m.get("backpressureSkipCount",0) for m in x),senza_campione=sum(m.get("noSampleCount",0) for m in x),in_corso=sum(1 for m in x if m.get("inFlight")),ritardo_max_ms=max(m.get("maxSchedulerDelayMs",0) for m in x),rtt_medio=round(sum(m.get("avgLatencyExactMs",0) or 0 for m in x)/len(x),2),famiglia_errata=sum(1 for m in x if m["received"] and m.get("ipFamily")!=f),riconciliati=all(m["sent"]-m["received"]==m.get("timeoutCount",0) for m in x))
    if t4+t6:
        ts=a.get("/api/mtr/targets"); ts=ts if isinstance(ts,list) else ts["targets"]
        for e,six in (("WinMTR IPv4",False),("WinMTR IPv6",True)):
            x=[t["status"] for t in ts if (":" in t["target"])==six]
            if x: out["motori"][e]=dict(sessioni=len(x),cicli=sum(t["cycle"] for t in x),target_inviate=sum(t.get("finalHopSent",0) for t in x),target_risposte=sum(t.get("finalHopReceived",0) for t in x),perse_prima_della_risposta=sum(t.get("endToEndLostBeforeReply",0) for t in x),in_attesa=sum(t.get("endToEndPendingProbes",0) for t in x),cicli_ignoti=sum(t.get("endToEndUnknownCycles",0) for t in x),cambi_percorso=sum(t.get("routeChanges",0) for t in x),hop=[len(t["hops"]) for t in x],famiglia_errata=sum(1 for t in x for h in t["hops"] if h["ip"] and (":" in h["ip"])!=six),hop_contigui=all([h["hop"] for h in t["hops"]]==list(range(1,len(t["hops"])+1)) for t in x))
    out["exit"]=a.stop(); print(json.dumps(out,ensure_ascii=False),flush=True); return out
S=int(sys.argv[1]) if len(sys.argv)>1 else 60; R=[]
for i,(n,*k) in enumerate((("ICMP IPv4 isolato",100,0,0,0),("ICMP IPv6 isolato",0,100,0,0),("WinMTR IPv4 isolato",0,0,2,0),("WinMTR IPv6 isolato",0,0,0,2),("quattro motori, 200 destinazioni",100,100,2,2),("quattro motori, 380 destinazioni",190,190,2,2),("quattro motori, 533 destinazioni",267,266,2,2))): R.append(run(n,*k,S,25000+i))
json.dump(R,open("/home/claude/w/f2/evidence/quattro_motori.json","w"),indent=1,ensure_ascii=False)
