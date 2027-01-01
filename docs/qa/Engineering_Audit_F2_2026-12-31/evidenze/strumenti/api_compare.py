# Same data on both builds: every GET endpoint, keys and types. Only additions are allowed.
import re,json
from lab import *
src=open("/home/claude/w/f2/work/internal/server/router.go").read(); eps=sorted(set(re.findall(r'HandleFunc\("(/api/[^"]+)"',src)))
def shape(x,p=""):
    if isinstance(x,dict):
        o={}
        for k,v in x.items(): o.update(shape(v,p+"."+(k if not re.fullmatch(r"[mt]\d+|G\d|\d+",k) else "*")))
        return o or {p:"obj"}
    if isinstance(x,list):
        o={p:"list"}
        for v in x[:60]: o.update(shape(v,p+"[]"))
        return o
    return {p:"num" if isinstance(x,(int,float)) and not isinstance(x,bool) else type(x).__name__}
S={}
for j,v in enumerate(("base","work")):
    a=App(v,25100+j,[mon(i,i%2==1) for i in range(20)],[path(0),path(1,True)]); a.post("/api/latency/start"); a.post("/api/mtr/start-all"); time.sleep(45); S[v]={}
    for e in eps:
        if any(w in e for w in("shutdown","logout","/start","/stop","/reset","delete","suspend-all","/resume")): continue
        try:
            r=a.op.open(a.u+e+"?id=m0&host=192.0.2.1&period=1h&range=1h",timeout=60); b=r.read(); S[v][e]=(r.status,shape(json.loads(b)) if "json" in r.headers.get("content-type","") else {"":r.headers.get("content-type","")})
        except urllib.error.HTTPError as x: S[v][e]=(x.code,{})
        except Exception as x: S[v][e]=(type(x).__name__,{})
    a.stop()
bad=0; add=set()
for e in S["base"]:
    (c1,s1),(c2,s2)=S["base"][e],S["work"][e]
    if c1!=c2: bad+=1; print("STATO",e,c1,c2)
    for k,t in s1.items():
        if k not in s2: print("MANCA",e,k); bad+=1
        elif s2[k]!=t and "NoneType" not in (t,s2[k]): print("TIPO",e,k,t,s2[k]); bad+=1
    add|={e+k for k in s2 if k not in s1}
print("endpoint confrontati",len(S["base"]),"con 200:",sum(1 for c,_ in S["base"].values() if c==200),"differenze incompatibili",bad); print("aggiunte:",len(add)); [print("  +",x) for x in sorted(add)]
