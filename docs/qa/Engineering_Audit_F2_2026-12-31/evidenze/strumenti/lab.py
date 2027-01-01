# Common launcher for the lab binaries (synthetic network, real program).
import os,json,time,shutil,subprocess,re,urllib.request,ssl
ctx=ssl.create_default_context(); ctx.check_hostname=False; ctx.verify_mode=ssl.CERT_NONE
class App:
    def __init__(s,v,port,monitors=(),mtr=(),settings=None,root=None,keep=False,args=()):
        s.root=root or f"/tmp/lab_{v}_{port}"
        if not keep: shutil.rmtree(s.root,ignore_errors=True)
        os.makedirs(s.root+"/data",exist_ok=True); os.makedirs(s.root+"/tmp",exist_ok=True); shutil.copy(f"/home/claude/w/e2e/f2{v}/noc",s.root+"/noc")
        if monitors: json.dump(monitors,open(s.root+"/data/monitors.json","w"))
        if mtr: json.dump(mtr,open(s.root+"/data/mtr_targets.json","w"))
        if settings: json.dump(settings,open(s.root+"/data/settings.json","w"))
        s.port=port; s.u=f"https://127.0.0.1:{port}"; s.p=subprocess.Popen([s.root+"/noc","--no-browser",f"--port={port}",*args],env=dict(os.environ,TMPDIR=s.root+"/tmp"),stdout=open(s.root+"/out.log","w"),stderr=subprocess.STDOUT,cwd=s.root)
        s.op=urllib.request.build_opener(urllib.request.ProxyHandler({}),urllib.request.HTTPSHandler(context=ctx),urllib.request.HTTPCookieProcessor()); s.H={"Content-Type":"application/json","Origin":s.u}
        for _ in range(400):
            try: s.op.open(s.u+"/api/health",timeout=5).read(); break
            except Exception: time.sleep(.05)
        time.sleep(.4); s.log=open(s.root+"/out.log").read(); t=re.search(r"#token=(\S+)",s.log)
        if t: s.op.open(urllib.request.Request(s.u+"/api/auth/bootstrap",b"",{**s.H,"X-NOC-Token":t.group(1)})).read()
    def get(s,p): return json.loads(s.op.open(s.u+p,timeout=60).read())
    def raw(s,p): return s.op.open(s.u+p,timeout=60).read()
    def post(s,p,b={}): return json.loads(s.op.open(urllib.request.Request(s.u+p,json.dumps(b).encode(),s.H),timeout=60).read() or b"{}")
    def mons(s): a=s.get("/api/latency/monitors"); return a if isinstance(a,list) else a["monitors"]
    def cpu(s): return sum(map(int,open(f"/proc/{s.p.pid}/stat").read().rsplit(")",1)[1].split()[11:13]))/100
    def rss(s): return int(re.search(r"VmRSS:\s+(\d+)",open(f"/proc/{s.p.pid}/status").read()).group(1))//1024
    def fds(s): return len(os.listdir(f"/proc/{s.p.pid}/fd"))
    def threads(s): return int(re.search(r"Threads:\s+(\d+)",open(f"/proc/{s.p.pid}/status").read()).group(1))
    def stop(s): s.p.send_signal(2); s.p.wait(40); return s.p.returncode
def mon(i,v6=False,**k): return {**dict(id=f"m{i}",name=f"D{i}",host=f"2001:db8::{i+1:x}" if v6 else f"192.0.2.{i%250+1}",group="G"+str(i%8),intervalMs=30000,useGlobalInterval=True,timeoutMs=1000,packetSize=32,highLatencyMs=150,lossThreshold=20,mode="ipv6" if v6 else "ipv4",enabled=True),**k}
def path(i,v6=False): return dict(id=f"t{i}",name=f"P{i}",target=f"2001:db8:9::{i+1:x}" if v6 else f"198.51.100.{i+1}",group="WinMTR",intervalMs=1000,timeoutMs=1000,maxHops=30,resolveDNS=False,mode="auto",packetSize=64,enabled=True)
