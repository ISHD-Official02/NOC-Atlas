import os,re,json,time,subprocess,shutil,ssl,urllib.request,socket,datetime,glob,http.cookiejar,signal
root="/tmp/soak"; shutil.rmtree(root,ignore_errors=True); shutil.copytree("/tmp/e2e_work_380",root,ignore=shutil.ignore_patterns("out.log"))
shutil.copy("/home/claude/w/e2e/f2work/noc",root+"/noc"); L=open("/home/claude/w/f2/evidence/soak.jsonl","w"); R={}
now=time.time(); iso=lambda t: datetime.datetime.fromtimestamp(t,datetime.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
for i in range(0,40):
    f=f"{root}/data/history/monitors/m{i:03d}_history.jsonl"; old=open(f).read()
    open(f,"w").write("".join(json.dumps(dict(time=iso(now-86400*40+k*60),sampleTimestamp=iso(now-86400*40+k*60),monitorId=f"m{i:03d}",latency=9,latencyExactMs=9,status="UP",loss=0,jitter=1,rawSampleVersion=2,icmpSent=True,icmpReceived=True,intervalSec=30))+"\n" for k in range(500))+old)
port=24777
def start():
    lg=open(root+"/out.log","w"); p=subprocess.Popen([root+"/noc","--no-browser",f"--port={port}"],env=dict(os.environ,TMPDIR=root+"/tmp"),stdout=lg,stderr=lg); time.sleep(5)
    tok=re.search(r"#token=(\S+)",open(root+"/out.log").read()).group(1); ctx=ssl.create_default_context(); ctx.check_hostname=False; ctx.verify_mode=ssl.CERT_NONE
    op=urllib.request.build_opener(urllib.request.ProxyHandler({}),urllib.request.HTTPSHandler(context=ctx),urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar())); op.open(urllib.request.Request(f"https://127.0.0.1:{port}/api/auth/bootstrap",data=b"{}",method="POST",headers={"X-NOC-Token":tok})).read(); return p,op,tok
def call(op,path,body=None,h={},m=None):
    try: r=op.open(urllib.request.Request(f"https://127.0.0.1:{port}{path}",data=None if body is None else json.dumps(body).encode(),method=m,headers={"Content-Type":"application/json",**h}),timeout=30); return r.status,r.read(),dict(r.headers)
    except urllib.error.HTTPError as e: return e.code,e.read(),dict(e.headers)
p,op,tok=start(); call(op,"/api/latency/start",{}); call(op,"/api/mtr/start-all",{})
# --- dynamic security checks, loopback only
anon=urllib.request.build_opener(urllib.request.ProxyHandler({}),urllib.request.HTTPSHandler(context=ssl._create_unverified_context()))
R["token riutilizzato"]=call(anon,"/api/auth/bootstrap",{},{"X-NOC-Token":tok})[0]
R["API anonima"]=call(anon,"/api/settings")[0]; R["POST cross-origin"]=call(op,"/api/latency/stop",{},{"Origin":"https://evil.example"})[0]; R["POST Origin null"]=call(op,"/api/latency/stop",{},{"Origin":"null"})[0]
R["GET su rotta di scrittura"]=call(op,"/api/latency/stop")[0]; R["path traversal"]=[call(op,u)[0] for u in("/../data/settings.json","/%2e%2e/data/settings.json","/api/screenshots/download?file=../../settings.json","/api/screenshots/download?path=..%2f..%2fsettings.json")]
s=json.loads(call(op,"/api/settings")[1]); R["segreti in /api/settings"]=[k for k,v in (s.get("settings",s)).items() if re.search("hash|salt|password",k,re.I) and v not in("",None,False)]
h=call(op,"/")[2]; R["header"]={k:h.get(k) for k in("Content-Security-Policy","X-Frame-Options","X-Content-Type-Options","Referrer-Policy","Strict-Transport-Security","Access-Control-Allow-Origin","Cache-Control")}
def tls(v):
    c=ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT); c.check_hostname=False; c.verify_mode=ssl.CERT_NONE
    try:
        c.set_ciphers("ALL:@SECLEVEL=0"); c.minimum_version=c.maximum_version=v
        with c.wrap_socket(socket.create_connection(("127.0.0.1",port))) as z: return z.version()
    except Exception as e: return "rifiutato: "+type(e).__name__+" "+str(e)[:50]
R["TLS"]={v.name:tls(v) for v in(ssl.TLSVersion.TLSv1,ssl.TLSVersion.TLSv1_1,ssl.TLSVersion.TLSv1_2,ssl.TLSVersion.TLSv1_3)}
z=socket.create_connection(("127.0.0.1",port)); z.sendall(b"GET /api/settings HTTP/1.1\r\nHost: x\r\n\r\n"); R["HTTP in chiaro"]=z.recv(200).decode("latin1").split("\r\n")[0]; z.close()
R["corpo da 80 MB"]=None
try: R["corpo da 80 MB"]=call(op,"/api/latency/monitors/import",{"content":"x"*80_000_000})[0]
except Exception as e: R["corpo da 80 MB"]="connessione chiusa ("+type(e).__name__+")"
json.dump(R,open("/home/claude/w/f2/evidence/dast.json","w"),indent=1,ensure_ascii=False)
def st():
    a=open(f"/proc/{p.pid}/stat").read().rsplit(")",1)[1].split(); s=open(f"/proc/{p.pid}/status").read(); return dict(t=round(time.time()-now),cpu=(int(a[11])+int(a[12]))/100,rss=int(re.search(r"VmRSS:\s+(\d+)",s).group(1))//1024,threads=int(re.search(r"Threads:\s+(\d+)",s).group(1)),fd=len(os.listdir(f"/proc/{p.pid}/fd")))
end=time.time()+int(os.environ.get("SOAK","840")); nxt=0
while time.time()<end:
    for u in("/api/status/summary","/api/operations/summary","/api/status/worst-destinations","/api/latency/monitors/light","/api/mtr/targets","/api/latency/graph-data?monitorId=m001&period=24h"): call(op,u)
    if time.time()>nxt: L.write(json.dumps(st())+"\n"); L.flush(); nxt=time.time()+30
    time.sleep(2.5)
ms=json.loads(call(op,"/api/latency/monitors")[1]); ms=ms if isinstance(ms,list) else ms["monitors"]
F={"sonde":sum(m["sent"] for m in ms),"min/max per destinazione":[min(m["sent"] for m in ms),max(m["sent"] for m in ms)],"incoerenti":sum(m["sent"]-m["received"]!=m.get("timeoutCount",0) for m in ms)}
F["archivio ritenzione"]=[len(glob.glob(root+"/data/history/archive/**/*",recursive=True)),os.path.exists(root+"/data/history/.retention_archive_done")]
f=root+"/data/history/monitors/m000_history.jsonl"; F["record scaduti rimasti in m000"]=sum(1 for l in open(f) if json.loads(l)["time"]<iso(now-86400*31))
ar=[x for x in glob.glob(root+"/data/history/archive/**/*",recursive=True) if "m000" in x and os.path.isfile(x)]; F["record di m000 in archivio"]=sum(1 for x in ar for _ in open(x))
n0=sum(1 for _ in open(f)); os.kill(p.pid,signal.SIGKILL); p.wait(); open(f,"a").write('{"time":"2026-12-26T1'); p,op,tok=start()
ms=json.loads(call(op,"/api/latency/monitors")[1]); ms=ms if isinstance(ms,list) else ms["monitors"]; F["dopo kill -9: destinazioni"]=len(ms)
call(op,"/api/latency/start",{}); time.sleep(45); bad=0; n=0
for l in open(f):
    n+=1
    try: json.loads(l)
    except Exception: bad+=1
F["dopo kill -9: storico m000"]=dict(prima=n0,ora=n,righe_illeggibili=bad); p.send_signal(2); p.wait(40); F["uscita"]=p.returncode
json.dump(F,open("/home/claude/w/f2/evidence/soak_final.json","w"),indent=1,ensure_ascii=False)
