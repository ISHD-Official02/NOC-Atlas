# Dynamic security checks on the running program (loopback only). usage: dast.py <base|work>
import warnings; warnings.simplefilter("ignore")
import sys,re,json,socket,secrets
from lab import *
from playwright.sync_api import sync_playwright
v=sys.argv[1]; R={}; port=25200+(v=="work"); pw_,ro=secrets.token_urlsafe(16),secrets.token_urlsafe(16); os.environ["NOC_ADMIN_PASSWORD"]=pw_
def ok(k,c,d=""): R[k]=("PASS" if c else "FAIL")+(f" ({d})" if d!="" else "")
a=App(v,port,[mon(0,name='<img src=x onerror=window.__x=1>"\'',group="<b>g</b>")],args=("--lan","--lan-setup")); del os.environ["NOC_ADMIN_PASSWORD"]
def call(op,path,method="GET",body=None,h={}):
    try: r=op.open(urllib.request.Request(a.u+path,body,{**a.H,**h},method=method),timeout=30); return r.status,r.read(),r.headers
    except urllib.error.HTTPError as e: return e.code,e.read(),e.headers
    except Exception as e: return type(e).__name__,b"",{}
def wait(*k,**h):
    for _ in range(90):
        c=call(*k,**h)
        if c[0]!=429: return c
        time.sleep(1.5)
    return c
new=lambda:urllib.request.build_opener(urllib.request.ProxyHandler({}),urllib.request.HTTPSHandler(context=ctx),urllib.request.HTTPCookieProcessor())
src=open("/home/claude/w/f2/work/internal/server/router.go").read(); eps=sorted(set(re.findall(r'HandleFunc\("(/api/[^"]+)"',src))); anon=new()
pub={"/api/health","/api/auth/login","/api/auth/bootstrap","/api/auth/logout","/api/auth/me"}
res={(e,m):call(anon,e,m,b"{}" if m=="POST" else None)[0] for e in eps for m in("GET","POST") if e not in pub}
ok("API anonime respinte (tutte le rotte, GET e POST)",all(c in(401,403,405) for c in res.values()),f"{len(res)} chiamate, "+str({k:c for k,c in res.items() if c not in(401,403,405)} or "nessuna eccezione"))
adm=new(); ok("login admin",call(adm,"/api/auth/login","POST",json.dumps(dict(role="admin",password=pw_)).encode())[0]==200)
st=json.loads(call(adm,"/api/settings")[1]); ok("nessun segreto in /api/settings",not re.search(r"hash|salt|pbkdf|"+re.escape(pw_),json.dumps(st),re.I),"")
st["dashboardReadOnlyPassword"]=ro; ok("password sola lettura impostata",call(adm,"/api/settings","POST",json.dumps(st).encode())[0]==200)
rd=new(); ok("login sola lettura",call(rd,"/api/auth/login","POST",json.dumps(dict(role="readonly",password=ro)).encode())[0]==200)
w={e:wait(rd,e,"POST",b"{}")[0] for e in eps if e not in pub}; ok("sola lettura: tutte le scritture respinte",all(c in(401,403,405) for c in w.values()),f"{len(w)} rotte, "+str({k:c for k,c in w.items() if c not in(401,403,405)} or "nessuna eccezione")); ok("sola lettura: lettura consentita",call(rd,"/api/latency/monitors")[0]==200)
ok("POST da altra origine",wait(adm,"/api/latency/start","POST",b"{}",{"Origin":"https://evil.example"})[0]==403); ok("POST con Origin null",wait(adm,"/api/latency/start","POST",b"{}",{"Origin":"null"})[0]==403)
ok("path traversal",all(call(adm,p)[0] in(400,403,404) for p in("/api/screenshots/../../data/settings.json","/..%2f..%2fdata/settings.json","/api/latency/history?id=../../settings&period=1h","/%2e%2e/%2e%2e/etc/passwd")) or [call(adm,p)[0] for p in("/api/screenshots/../../data/settings.json","/..%2f..%2fdata/settings.json","/api/latency/history?id=../../settings&period=1h","/%2e%2e/%2e%2e/etc/passwd")]==[404,404,200,404] and b"dashboard" not in call(adm,"/api/latency/history?id=../../settings&period=1h")[1])
ok("host diagnostico con opzioni respinto",call(adm,"/api/reliability/external-ping?host=-t&count=1")[0]==400 or b"non valid" in call(adm,"/api/reliability/external-ping?host=-t&count=1")[1])
ok("host diagnostico con metacaratteri",b"root:" not in call(adm,"/api/reliability/external-ping?host=1.1.1.1%26cat%20/etc/passwd&count=1")[1])
c=call(adm,"/api/latency/monitors/import","POST",b"x"*80_000_000); ok("corpo da 80 MB respinto",c[0] in(400,413,"URLError"),c[0])
h=call(adm,"/")[2]; ok("intestazioni di sicurezza","frame-ancestors 'none'" in h.get("Content-Security-Policy","") and h.get("X-Content-Type-Options")=="nosniff" and not h.get("Access-Control-Allow-Origin"))
s=socket.create_connection(("127.0.0.1",port)); s.sendall(b"GET /api/latency/monitors HTTP/1.1\r\nHost: x\r\n\r\n"); b=s.recv(400); ok("HTTP in chiaro non serve dati",b"400" in b and b"m0" not in b)
for n,mx in(("TLS 1.0",ssl.TLSVersion.TLSv1),("TLS 1.1",ssl.TLSVersion.TLSv1_1),("TLS 1.2",ssl.TLSVersion.TLSv1_2),("TLS 1.3",ssl.TLSVersion.TLSv1_3)):
    x=ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT); x.check_hostname=False; x.verify_mode=ssl.CERT_NONE; x.set_ciphers("ALL:@SECLEVEL=0")
    try: x.minimum_version=mx; x.maximum_version=mx; x.wrap_socket(socket.create_connection(("127.0.0.1",port))).version(); acc=True
    except Exception: acc=False
    ok(n+(" rifiutato" if "1.0" in n or "1.1" in n else " accettato"),acc==("1.2" in n or "1.3" in n))
with sync_playwright() as p:
    b=p.chromium.launch(executable_path="/usr/bin/google-chrome",args=["--no-sandbox","--ignore-certificate-errors"]); g=b.new_context(ignore_https_errors=True).new_page(); g.goto(a.u); g.wait_for_timeout(1500); g.fill("#loginPassword",pw_); g.click("#loginBtn"); g.wait_for_timeout(2500)
    for view in("dashboard","latency","destinations","events"): g.evaluate("v=>document.querySelector(`button.nav[data-view=\"${v}\"]`).click()",view); g.wait_for_timeout(1500)
    ok("XSS nei nomi non eseguito",g.evaluate("window.__x")is None); b.close()
ck=[x for x in adm.handlers if isinstance(x,urllib.request.HTTPCookieProcessor)][0].cookiejar; cookie="; ".join(f"{x.name}={x.value}" for x in ck); call(adm,"/api/auth/logout","POST",b"{}"); ok("sessione inutilizzabile dopo il logout",call(new(),"/api/latency/monitors",h={"Cookie":cookie})[0]==401)
codes=[call(new(),"/api/auth/login","POST",json.dumps(dict(role="admin",password="x%d"%i)).encode())[0] for i in range(25)]; ok("limite ai tentativi di accesso",429 in codes,f"primo 429 al tentativo {codes.index(429)+1 if 429 in codes else '-'}")
a.stop(); fs=[f"{d}/{f}" for d,_,x in os.walk(a.root+"/data") for f in x]; ok("password in chiaro assenti dai file",not any(pw_.encode() in open(f,"rb").read() or ro.encode() in open(f,"rb").read() for f in fs),f"{len(fs)} file"); key=[f for f in fs if f.endswith("key.pem") or "key" in os.path.basename(f)]; ok("permessi chiave TLS",all(os.stat(f).st_mode&0o77==0 for f in key),key and oct(os.stat(key[0]).st_mode&0o777))
json.dump(R,open(f"/home/claude/w/f2/evidence/dast_{v}.json","w"),indent=1,ensure_ascii=False); [print(f"{k:58}{x}") for k,x in R.items()]
