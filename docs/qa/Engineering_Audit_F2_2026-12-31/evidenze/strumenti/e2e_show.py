import json,sys
n=sys.argv[1]
for v in("base","work"):
    r=json.load(open(f"/home/claude/w/f2/evidence/e2e_{v}_{n}.json"))
    print("==",v,{k:(x if k!="loss_bad" else len(x)) for k,x in r.items() if k not in("views","api_ms_p50_max","errors","snapkeys")})
    for a,b in r["views"].items(): print("  ",a,b)
    print("  api",{k.replace("/api/",""):x[:2] for k,x in r["api_ms_p50_max"].items()}); print("  err",r["errors"])
