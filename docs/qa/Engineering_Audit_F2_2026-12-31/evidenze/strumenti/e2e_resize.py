import sys,os,json,time,shutil,subprocess,re
from playwright.sync_api import sync_playwright
v=sys.argv[1]; r=f"/tmp/rs_{v}"; shutil.rmtree(r,ignore_errors=True); shutil.copytree(f"/tmp/e2e_{v}_200",r); shutil.copy(f"/home/claude/w/e2e/f2{v}/noc",r+"/noc"); port=24010
if os.path.exists(r+"/out.log"): os.remove(r+"/out.log")
p=subprocess.Popen([r+"/noc","--no-browser",f"--port={port}"],env=dict(os.environ,TMPDIR=r+"/tmp"),stdout=open(r+"/out.log","w"),stderr=subprocess.STDOUT,cwd=r); time.sleep(3); url=re.search(r"https://127\S+#token=\S+",open(r+"/out.log").read()).group(0)
ids="['statHealth','statOnline','statOffline','statAvg','statOpenIncidents','statOnlineText'].map(i=>document.getElementById(i)?.textContent)"
with sync_playwright() as pw:
    b=pw.chromium.launch(executable_path="/usr/bin/google-chrome",args=["--no-sandbox","--ignore-certificate-errors"]); g=b.new_context(ignore_https_errors=True,viewport=dict(width=1600,height=950)).new_page(); g.goto(url); g.wait_for_timeout(3000); g.evaluate("async()=>{await fetch('/api/latency/start',{method:'POST',credentials:'same-origin',headers:{'Content-Type':'application/json'},body:'{}'})}"); g.wait_for_timeout(9000)
    a=g.evaluate(ids); g.route("**/api/**",lambda x:x.abort()); g.wait_for_timeout(300); g.set_viewport_size(dict(width=1400,height=900)); g.wait_for_timeout(700); z=g.evaluate(ids); print(v,"prima",a,"\n   dopo ridimensionamento",z,"PASS" if a==z else "FAIL"); b.close()
p.send_signal(2); p.wait(20)
