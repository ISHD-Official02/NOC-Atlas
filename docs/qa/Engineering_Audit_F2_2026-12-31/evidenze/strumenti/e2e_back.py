import os,re,json,time,subprocess,shutil,ssl,urllib.request,http.cookiejar,signal,hashlib,socket,secrets
R={}; ctx=ssl._create_unverified_context()
def opener(): return urllib.request.build_opener(urllib.request.ProxyHandler({}),urllib.request.HTTPSHandler(context=ctx),urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))
def run(bin_,root,port,args=(),env={}):
    lg=open(root+"/o.log","w"); p=subprocess.Popen([bin_,"--no-browser",f"--port={port}",*args],env=dict(os.environ,TMPDIR=root+"/tmp",**env),stdout=lg,stderr=lg); time.sleep(4); return p,open(root+"/o.log").read()
def req(o,u,b=None,h={}):
    try: r=o.open(urllib.request.Request(u,data=None if b is None else json.dumps(b).encode(),headers={"Content-Type":"application/json",**h}),timeout=30); return r.status,r.read()
    except urllib.error.HTTPError as e: return e.code,e.read()
def mons(o,u): d=json.loads(req(o,u+"/api/latency/monitors")[1]); return d if isinstance(d,list) else d["monitors"]
# new -> old rollback on the same data
root="/tmp/roll"; shutil.rmtree(root,ignore_errors=True); shutil.copytree("/tmp/fn_work",root); 
def boot(v,port):
    shutil.copy(f"/home/claude/w/e2e/f2{v}/noc",root+"/noc"); p,l=run(root+"/noc",root,port,("--access-mode=local","--bind=127.0.0.1")); o=opener(); t=re.search(r"#token=(\S+)",l).group(1); u=f"https://127.0.0.1:{port}"; req(o,u+"/api/auth/bootstrap",{},{"X-NOC-Token":t})
    m=sorted((x["id"],x["name"],x["host"],x["intervalMs"]) for x in mons(o,u)); g=json.loads(req(o,u+"/api/latency/graph-data?monitorId=m001&period=7d")[1])["points"]; n=sum(x["sampleCount"] for x in g); req(o,u+"/api/latency/start",{}); time.sleep(3); p.send_signal(2); p.wait(20); return m,n
a=boot("work",24901); b=boot("base",24902); c=boot("work",24903)
R["nuova->vecchia->nuova: configurazione identica"]=a[0]==b[0]==c[0]; R["campioni 7g visti"]=[a[1],b[1],c[1]]
# access through the network address
R["indirizzo pubblico: accesso"]=0; pub=[x for x in subprocess.run(["hostname","-I"],capture_output=True,text=True).stdout.split() if "." in x and not x.startswith("192.168.")][0]; ip="192.168.77.5"; pw=secrets.token_urlsafe(12)
shutil.copy("/home/claude/w/e2e/f2work/noc",root+"/noc")
p,l=run(root+"/noc",root,24904,("--lan","--lan-setup","--lan-ip=192.168.77.5"),{"NOC_ADMIN_PASSWORD":pw}); o=opener(); u=f"https://{ip}:24904"
import ipaddress; R["indirizzo del laboratorio privato"]=ipaddress.ip_address(pub).is_private; R["indirizzo pubblico: accesso"]=req(opener(),f"https://{pub}:24904/api/health")[0]
R["rete: API anonima"]=req(o,u+"/api/latency/monitors")[0]; z=req(o,u+"/api/auth/login",{"role":"admin","password":pw}); R["rete: login"]=z[0]; R["rete: monitor dopo login"]=len(mons(o,u))
pem=ssl.get_server_certificate((ip,24904)); open("/tmp/c.pem","w").write(pem); t=subprocess.run("openssl x509 -in /tmp/c.pem -noout -text",shell=True,capture_output=True,text=True).stdout
R["certificato"]=dict(chiave=re.search(r"Public-Key: \((.*?)\)",t).group(1),firma=re.search(r"Signature Algorithm: (.*)",t).group(1),validita=re.findall(r"Not (?:Before|After) ?: (.*)",t),IP_nel_SAN=ip in t)
R["login errati"]=[req(o,u+"/api/auth/login",{"role":"admin","password":"x"})[0] for _ in range(7)]
R["permessi chiave TLS"]=[oct(os.stat(os.path.join(d,f)).st_mode&0o777) for d,_,fs in os.walk(root+"/data") for f in fs if "key" in f.lower()]
p.send_signal(2); p.wait(20); print(json.dumps(R,indent=1,ensure_ascii=False)); json.dump(R,open("/home/claude/w/f2/evidence/rollback_lan.json","w"),indent=1,ensure_ascii=False)
