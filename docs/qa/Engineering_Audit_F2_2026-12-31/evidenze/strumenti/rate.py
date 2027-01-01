import sys,os,json,time,shutil,subprocess,re,urllib.request,ssl
n,secs=int(sys.argv[1]),int(sys.argv[2]); ctx=ssl.create_default_context(); ctx.check_hostname=False; ctx.verify_mode=ssl.CERT_NONE; ps={}
for j,v in enumerate(("base","work")):
    r=f"/tmp/rate_{v}"; shutil.rmtree(r,ignore_errors=True); os.makedirs(r+"/data"); os.makedirs(r+"/tmp"); shutil.copy(f"/home/claude/w/e2e/f2{v}/noc",r+"/noc")
    mixed=len(sys.argv)>3; json.dump([dict(id=f"m{i}",name=f"D{i}",host=f"192.0.2.{i%250}",group="g",intervalMs=[5000,7000,12000,30000][i%4] if mixed else 30000,useGlobalInterval=not mixed,timeoutMs=1000,packetSize=32,highLatencyMs=150,lossThreshold=20,mode="ipv4",enabled=True) for i in range(n)],open(r+"/data/monitors.json","w"))
    port=23000+j; p=subprocess.Popen([r+"/noc","--no-browser",f"--port={port}"],env=dict(os.environ,TMPDIR=r+"/tmp"),stdout=open(r+"/o","w"),stderr=subprocess.STDOUT,cwd=r); time.sleep(2)
    jar=urllib.request.HTTPCookieProcessor(); op=urllib.request.build_opener(urllib.request.ProxyHandler({}),urllib.request.HTTPSHandler(context=ctx),jar); u=f"https://127.0.0.1:{port}"; tok=re.search(r"#token=(\S+)",open(r+"/o").read()).group(1)
    H={"Content-Type":"application/json","X-NOC-Request":"1","X-Requested-With":"XMLHttpRequest","Origin":u}
    op.open(urllib.request.Request(u+"/api/auth/bootstrap",b"",{**H,"X-NOC-Token":tok})).read(); op.open(urllib.request.Request(u+"/api/latency/start",b"{}",H)).read(); ps[v]=(p,op,u)
t=time.time(); rows=[]
while time.time()-t<secs:
    time.sleep(10); row=[round(time.time()-t)]
    for v,(p,op,u) in ps.items():
        a=json.loads(op.open(u+"/api/latency/monitors").read()); a=a if isinstance(a,list) else a["monitors"]; row+=[sum(m["sent"] for m in a),sum(m.get("schedulerSkipCount",0)+m.get("noSampleCount",0) for m in a)]
    rows.append(row); print("t=%ds baseline inviate=%d saltate=%d | nuova inviate=%d saltate=%d"%tuple(row),flush=True)
for p,_,_ in ps.values(): p.send_signal(2); p.wait(30)
