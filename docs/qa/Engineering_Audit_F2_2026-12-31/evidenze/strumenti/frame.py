# Frame intervals in Chrome (software rendering) with 533 destinations, same data on both builds.
from lab import *
from playwright.sync_api import sync_playwright
import statistics
O={}
for j,v in enumerate(("base","work")):
    a=App(v,25600+j,[mon(i,i%7==0) for i in range(533)],[path(0),path(1,True)]); url=re.search(r"https://127\S+#token=\S+",a.log).group(0); a.post("/api/latency/start"); a.post("/api/mtr/start-all"); a.stop(); a=App(v,25610+j,root=a.root,keep=True); O[v]={}
    with sync_playwright() as p:
        b=p.chromium.launch(executable_path="/usr/bin/google-chrome",args=["--no-sandbox","--ignore-certificate-errors"]); c=b.new_context(ignore_https_errors=True,viewport=dict(width=1600,height=950)); g=c.new_page(); ck=[x for x in a.op.handlers if isinstance(x,urllib.request.HTTPCookieProcessor)][0].cookiejar; c.add_cookies([dict(name=x.name,value=x.value,url=a.u,secure=True) for x in ck]); g.goto(a.u); a.post("/api/latency/start"); a.post("/api/mtr/start-all"); g.wait_for_timeout(4000)
        for view in("dashboard","latency","mtr","destinations"):
            g.evaluate("v=>document.querySelector(`button.nav[data-view=\"${v}\"]`).click()",view); g.wait_for_timeout(2500)
            d=g.evaluate("""()=>new Promise(r=>{const t=[];let l=performance.now(),s=l;const f=n=>{t.push(n-l);l=n;if(n-s<12000)requestAnimationFrame(f);else r(t)};requestAnimationFrame(f)})"""); d=sorted(d[1:]); O[v][view]=dict(fotogrammi=len(d),mediana_ms=round(statistics.median(d),1),p95_ms=round(d[int(len(d)*.95)],1),p99_ms=round(d[int(len(d)*.99)],1),max_ms=round(d[-1],1),oltre_50ms=sum(x>50 for x in d))
        b.close()
    a.stop()
for view in O["base"]: print(view,"\n  baseline",O["base"][view],"\n  nuova   ",O["work"][view])
json.dump(O,open("/home/claude/w/f2/evidence/frame.json","w"),indent=1,ensure_ascii=False)
