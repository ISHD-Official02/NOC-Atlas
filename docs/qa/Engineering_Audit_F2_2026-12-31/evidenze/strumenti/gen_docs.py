import os,shutil,json,csv,subprocess,statistics,sys
sys.path.insert(0,'/home/claude/w/f2/tools'); import matrices as M, gates as T, registers as G, report
F,W,Q,EV,sha,out,BASE=M.F,M.W,M.Q,M.EV,M.sha,M.out,M.BASE; REL=F+'/rel'; exe,dbg=sha(REL+'/b1/NOCAtlas.exe'),sha(REL+'/b1/NOCAtlas_DEBUG.exe'); size=os.path.getsize(REL+'/b1/NOCAtlas.exe')
assert exe==sha(REL+'/b2/NOCAtlas.exe') and dbg==sha(REL+'/b2/NOCAtlas_DEBUG.exe')
shutil.rmtree(Q,ignore_errors=True); os.makedirs(Q+'/evidenze/strumenti'); [shutil.copy(f'{REL}/b1/{x}',W) for x in("NOCAtlas.exe","NOCAtlas_DEBUG.exe")]
b0="c9eb5bacc767cf79f354a4489db76f6595947292eceaaff1f2077abe0eb83272"; ga="174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91"
info=f"""NOC Atlas v1.0.0 Stable Portable Windows x64 - Engineering Audit Phase 2
BUILD DATE: 2026-12-31
BUILD ID: {M.BUILD}
VERSION: 1.0.0-stable
STATUS: BUILD CANDIDATA - NOT EXECUTED ON WINDOWS - DOES NOT REPLACE THE BASELINE
BASE: engineering-audit-20261226, NOCAtlas.exe {b0}
TOOLCHAIN: Go 1.27.5 linux/amd64 -> windows/amd64; CGO_ENABLED=0; GOTOOLCHAIN=local; GOAMD64=v1; GOFLAGS, GOEXPERIMENT and build tags empty
GO ARCHIVE SHA256: {ga}
COMMAND: GOOS=windows GOARCH=amd64 CGO_ENABLED=0 GOTOOLCHAIN=local go build -trimpath -buildvcs=false -ldflags=-H=windowsgui -o NOCAtlas.exe .
DEPENDENCIES: standard library only (go.mod without require, no go.sum)
SHA256(NOCAtlas.exe)={exe}
SHA256(NOCAtlas_DEBUG.exe)={dbg}
Second independent GUI and DEBUG build: byte-for-byte identical.
Renderer segment and style.css unchanged.
Report: docs/qa/Engineering_Audit_F2_2026-12-31/REPORT.md
"""
os.makedirs(W+'/docs/release/history',exist_ok=True); shutil.copy(BASE+'/BUILD_INFO.txt',W+'/docs/release/history/BUILD_INFO_ENGINEERING_AUDIT_2026-12-26.txt')
for p in("BUILD_INFO.txt","reports/build/BUILD_INFO.txt","docs/BUILD_INFO.txt"): open(W+'/'+p,'w',newline='\n').write(info)
chg="# Fase 2 — 31/12/2026 — Build ID "+M.BUILD+"\n\nVersione invariata 1.0.0-stable. Build candidata: non eseguita su Windows, non sostituisce la baseline del 26/12/2026.\n\n"+"".join(f"- {x['ID']} ({x['Severity']}): {x['Title']}. {x['Fix']}\n" for x in G.B+G.S)+"\nCampi aggiunti alle API: `lossAvailable`, `latencyAvailable`, `responders`, `noReply`, `endToEndLostBeforeReply`, `endToEndPendingProbes`, `endToEndUnattributedProbes`. Nessun campo rimosso.\n\nInvariati: renderer Atlas Signal Master, `style.css`, `ping_windows.go`, script CMD, formati di configurazione e storico.\n"
open(Q+'/CHANGELOG.md','w').write(chg); old=open(BASE+'/CHANGELOG_v1.0.0_STABLE.txt',newline='').read(); open(W+'/CHANGELOG_v1.0.0_STABLE.txt','w',newline='').write(chg+"\n---\n\n"+old)
tp=open(BASE+'/TOOLCHAIN_POLICY.md').read(); cur=f"""# Toolchain Policy - NOC Atlas v1.0.0 Stable

## Build corrente: Go 1.27.5 - Fase 2, candidata 31/12/2026

- Compilatore: Go 1.27.5 linux/amd64, destinazione windows/amd64, `CGO_ENABLED=0`, invariato rispetto al 26/12/2026.
- Archivio Go SHA-256: `{ga}`
- `NOCAtlas.exe`: `{exe}`
- `NOCAtlas_DEBUG.exe`: `{dbg}`
- `go.mod` resta `go 1.27.1` come requisito minimo. Versione applicativa invariata.

"""; head="# Toolchain Policy - NOC Atlas v1.0.0 Stable\n\n"; assert tp.startswith(head); open(W+'/TOOLCHAIN_POLICY.md','w').write(cur+tp[len(head):].replace("## Build corrente: Go 1.27.5 - candidata 26/12/2026","## Storico: Go 1.27.5 - build del 26/12/2026",1))
note="NOTA 31/12/2026 — FASE 2, Go 1.27.5: BUILD CANDIDATA Windows x64, verificata in laboratorio su Linux e NON ancora eseguita su Windows. Non sostituisce la build del 26/12. Leggere docs/qa/Engineering_Audit_F2_2026-12-31/REPORT.md. Estrarre in una cartella nuova, verificare gli hash con tools\\VERIFY_SHA256.cmd e usare una COPIA di data. Il Loss di WinMTR verso il target può risultare più alto di prima: nella build precedente era sottostimato. Le note sottostanti sono storiche.\r\n\r\n"
prev=open(M.F+'/exe/LEGGIMI.txt','rb').read(); note=note if b"\r\n" in prev[:900] else note.replace("\r\n","\n"); open(W+'/docs/release/LEGGIMI_PORTABLE_AUDIT_F2_2026-12-31.txt','wb').write(note.encode()+prev)
s=open(W+'/scripts/package_audit_20261226.py').read().replace("2026-12-26 audit","2026-12-31 audit (phase 2)").replace("package_audit_20261226.py PREVIOUS","package_audit_20261231.py PREVIOUS").replace("Engineering_Audit_2026-12-26","Engineering_Audit_F2_2026-12-31").replace("LEGGIMI_PORTABLE_AUDIT_2026-12-26.txt","LEGGIMI_PORTABLE_AUDIT_F2_2026-12-31.txt").replace("BUILD_INFO_ROUTE_CLEAN_2026-12-13.txt","BUILD_INFO_ENGINEERING_AUDIT_2026-12-26.txt"); open(W+'/scripts/package_audit_20261231.py','w').write(s)
shutil.copy(F+'/docs/INVARIANTI_E_SOGLIE.md',Q)
# registers
k=["ID","Severity","State","Title","Component","Files","RootCause","Fix","Test","Before","After","Environment"]; out("REGISTRO_BUG.csv",k,[[x[c] for c in k] for x in G.B])
k=["ID","Severity","State","Title","Surface","Prerequisites","Impact","Evidence","RootCause","Fix","Files","Test","Residual"]; out("REGISTRO_VULNERABILITA.csv",k,[[x[c] for c in k] for x in G.S]); out("RESIDUI.csv",["ID","Severity","Area","Description","Reason","State"],G.R_)
out("REGISTRO_ANTIVIRUS.csv",["ID","Artifact","SHA256","Product","Detection","Status","Notes"],[["-","NOCAtlas.exe",exe,"-","-","NOT TESTED","Nessuna rilevazione investigata: nessuna scansione eseguita. Gli ID AV-F2 partono dalla prima rilevazione reale."]])
v=["Artifact","BuildID","SHA256","LookupStatus","AnalysisDate","Source","Engine","Detection","Category","Evidence","Assessment","BaselineComparison","Action","Retest","Notes"]; n="Consultazione non autorizzata: nessun hash e nessun file trasmesso"
out("VIRUSTOTAL_AUDIT.csv",v,[[a,b,h,"NON VERIFICATO","","","","","","","Nessuna valutazione possibile","Non disponibile","Richiedere autorizzazione all'utente","",n] for a,b,h in(("NOCAtlas.exe",M.BUILD,exe),("NOCAtlas_DEBUG.exe",M.BUILD,dbg),("NOCAtlas.exe (baseline)","engineering-audit-20261226",b0))])
out("TRACCIABILITA.csv",["ID","Severity","SourceFiles","Fix","Test","Result","BuildID","EXE_SHA256"],[[x["ID"],x["Severity"],x["Files"],x["Fix"],x["Test"],"PASS" if "NON VERIFICATO" not in x.get("Environment","") else "NOT TESTED in esecuzione",M.BUILD,exe] for x in G.B+G.S])
out("COMPATIBILITA_WINDOWS.csv",["Family","Edition","Build","Updates","Arch","EnvironmentType","HardwareNIC","IPv4_IPv6","Browsers","EXE","SHA256","Tests","Status","Limitations"],[[f,"","","","x64","","","","","NOCAtlas.exe",exe,"","NOT TESTED",M.NOWIN] for f in("Windows 10","Windows 11","Windows Server")])
rows=[]
for f,lab in(("bench_380_1.json","380 destinazioni, 1 browser"),("bench_533_4.json","533 destinazioni, 4 browser")):
    d=json.load(open(EV+'/'+f))["runs"]
    for m in("startup_s","cpu_dashboard_pct","cpu_latency_pct","probes_sent","elapsed_s","skips"): b,w=[x[m] for x in d["base"]],[x[m] for x in d["work"]]; rows.append([lab,m,statistics.median(b),min(b),max(b),statistics.median(w),min(w),max(w),len(b)])
d=json.load(open(EV+'/bench_api_533.json'))
for m in d["base"][0]: b,w=[x[m] for x in d["base"]],[x[m] for x in d["work"]]; rows.append(["533 destinazioni, API",m,statistics.median(b),min(b),max(b),statistics.median(w),min(w),max(w),len(b)])
out("BENCHMARK.csv",["Scenario","Metric","BaselineMedian","BaselineMin","BaselineMax","NewMedian","NewMin","NewMax","Repetitions"],rows)
json.dump({f:json.load(open(EV+'/'+f)) for f in("bench_380_1.json","bench_533_4.json","bench_api_533.json","frame.json","quattro_motori.json")},open(Q+'/BENCHMARK.json','w'),indent=1,ensure_ascii=False)
t=[l.rstrip() for l in open(EV+'/tests.txt')]; R=[]
for l in t:
    if l.startswith("PASS ") and "/" in l: R.append(["JavaScript",l[5:],"PASS","Linux, Node","SIMULATO"])
    elif "--- " in l: z=l.strip()[4:]; R.append(["Go",z.split(": ")[1].split(" (")[0],z.split(":")[0],"Linux, rete sintetica","SIMULATO"])
    elif l.startswith("test Windows compilato"): R.append(["Go, solo Windows",l.split()[-1],"COMPILATO, NOT TESTED","windows/amd64","NON VERIFICATO"])
for f in("func_work.json","dast_work.json"):
    for a,b in json.load(open(EV+'/'+f)).items(): R.append([f.split("_")[0],a,b.split(" (")[0] if isinstance(b,str) else str(b),"Programma reale, Chrome o loopback","VERIFICATO"])
nt=out("MATRICE_TEST.csv",["Suite","Test","Result","Environment","Level"],R); assert not [x for x in R if x[2].startswith("FAIL")],[x for x in R if x[2].startswith("FAIL")]
proc={"PASS":"Prove automatiche, lettura del codice e controllo dei risultati"}
out("QUALITY_GATE.csv",["Gate","Requirement","SubControl","Environment","Procedure","Expected","Observed","Evidence","Limitations","Status","GateStatus"],[[g,r,a,"Windows nativo" if d==T.W else "Laboratorio Linux, rete sintetica, Chrome","Esecuzione dell'EXE finale" if d==T.W else proc["PASS"],"Superato",{"PASS":"Superato","BLOCKED":"Non eseguibile","NOT TESTED":"Non eseguito"}[s],d if s=="PASS" else "","" if s=="PASS" else d,s,T.state(x)] for g,r,x in T.GATES for a,s,d in x])
json.dump({"bomFormat":"CycloneDX","specVersion":"1.5","version":1,"metadata":{"timestamp":"2026-12-31T18:00:00Z","component":{"type":"application","name":"NOC Atlas","version":"1.0.0-stable","hashes":[{"alg":"SHA-256","content":exe}]}},"components":[{"type":"platform","name":"go","version":"1.27.5","hashes":[{"alg":"SHA-256","content":ga}]},{"type":"library","name":"qrcode-local.js","version":"vendored","hashes":[{"alg":"SHA-256","content":sha(W+"/web/vendor/qrcode-local.js")}]}]},open(Q+'/SBOM.cdx.json','w'),indent=1)
_,net=M.network(); M.ipv6(); print("rete:",len(net),"righe; FAIL:",sum(r[8]=="FAIL" for r in net))
# evidence
for f in sorted(os.listdir(EV)):
    if os.path.isfile(EV+'/'+f): shutil.copy(EV+'/'+f,Q+'/evidenze/')
for v in("base","work"):
    for f in("telefono_latency","tablet_verticale_mtr"): shutil.copy(f"{EV}/func_{v}/{f}.png",f"{Q}/evidenze/{f}_{'baseline' if v=='base' else 'nuova'}.png")
    shutil.copy(f"{EV}/gui_{v}_200/mtr.png",f"{Q}/evidenze/desktop_mtr_{'baseline' if v=='base' else 'nuova'}.png")
for f in os.listdir(F+'/tools'):
    if f.endswith('.py'): shutil.copy(F+'/tools/'+f,Q+'/evidenze/strumenti/')
shutil.copy('/home/claude/w/e2e/ping_synth.go',Q+'/evidenze/strumenti/ping_synth.go.txt')
nf,cov,nm=M.files(); print("file",nf,dict(cov),"modificati",nm)
md=report.build(exe,dbg,size,cov,nf,nm); open(Q+'/REPORT.md','w').write(md); print("report",len(md.split()),"parole; test",nt)
fs=sorted(os.path.relpath(os.path.join(d,f),W) for d,_,x in os.walk(W) for f in x if f!="SHA256SUMS.txt"); open(W+'/SHA256SUMS.txt','w',newline='\n').write("".join(f"{sha(W+'/'+f)}  {f}\n" for f in fs)); print("SOURCE",len(fs)+1,"file")
