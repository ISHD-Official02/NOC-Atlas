import sys,os,subprocess,re,time
from playwright.sync_api import sync_playwright
from PIL import Image
ims=[]
UAt="Mozilla/5.0 (Linux; Android 14; Tab E3) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36"
UAm=UAt.replace(" Safari"," Mobile Safari")
sizes=[(600,960),(700,1100),(768,1024),(800,1280),(834,1112),(900,1400),(1024,1366),(1280,800)] if len(sys.argv)<3 else eval(sys.argv[2])
for v in sys.argv[1].split(","):
    root=f"/tmp/fn_{v}"; import glob
    p=subprocess.Popen([root+"/noc","--no-browser","--access-mode=local","--bind=127.0.0.1","--port=23555"],env=dict(os.environ,TMPDIR=root+"/tmp"),stdout=open("/tmp/tab.log","w"),stderr=subprocess.STDOUT); time.sleep(3)
    url=re.search(r"https://127\S+#token=\S+",open("/tmp/tab.log").read()).group(0)
    with sync_playwright() as pw:
        b=pw.chromium.launch(executable_path="/usr/bin/google-chrome",args=["--no-sandbox"]); c0=b.new_context(ignore_https_errors=True); g=c0.new_page(); g.goto(url); g.wait_for_timeout(2500); st=c0.storage_state()
        for w,h in sizes:
            for touch,ua in [(True,UAt),(True,UAm),(False,None)]:
                c=b.new_context(ignore_https_errors=True,viewport=dict(width=w,height=h),is_mobile=touch,has_touch=touch,storage_state=st,**({"user_agent":ua} if ua else {})); q=c.new_page(); q.goto(url.split("#")[0]); q.wait_for_timeout(1500); q.evaluate("document.querySelector('button.nav[data-view=\"latency\"]').click()"); q.wait_for_timeout(1200)
                r=q.evaluate("(()=>{const r=e=>{const x=document.querySelector(e)?.getBoundingClientRect();return x?[x.x,x.y,x.width,x.height].map(Math.round):null};return {side:r('aside'),main:r('main'),view:r('#latency')||r('.view.active'),cls:document.documentElement.className+'|'+document.body.className}})()")
                n="tablet" if ua==UAt else "mobileUA" if ua else "desktop"
                print(v,w,h,n,{k:x for k,x in r.items() if k!="cls"}); 
                if n=="tablet": f=f"/tmp/tab_{v}_{w}.png"; q.screenshot(path=f)
                if w==sizes[0][0] and n=="tablet": print(r["cls"][:400])
                c.close()
        b.close()
    p.send_signal(2); p.wait(20)
