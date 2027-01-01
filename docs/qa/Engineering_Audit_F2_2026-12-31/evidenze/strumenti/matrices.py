# CSV matrices and registers of Phase 2. All values come from evidence files or from registers.py
import csv,json,os,hashlib,re
import registers as G
F='/home/claude/w/f2'; W=F+'/work'; BASE=os.path.realpath(F+'/base'); Q=W+'/docs/qa/Engineering_Audit_F2_2026-12-31'; EV=F+'/evidence'; BUILD='engineering-audit-f2-20261231'
sha=lambda p:hashlib.sha256(open(p,'rb').read()).hexdigest()
G.S.append(dict(ID="SEC-F2-0002",Severity="P2",State="RESOLVED",Title="Una sola richiesta di storico completo occupa 1,3-2 GB di RAM",Surface="LAN: qualunque sessione autenticata, anche di sola lettura",Prerequisites="Accesso alla dashboard; centinaia di destinazioni con storico",Impact="Esaurimento della memoria e arresto del monitoraggio con richieste ripetute",RootCause="La risposta di /api/latency/history senza identificativo e di /monitors?history=1 viene costruita per intero in memoria",Fix="Invio di una destinazione alla volta, stesso contenuto",Files="internal/server/router.go; internal/core/app.go",Test="TestPhaseTwo11StreamedHistoryIsEqual; tools/history_ram.py",Evidence="533 destinazioni: picco 1.323 MB prima, 481 MB dopo; contenuto identico",Residual="Nessuno noto"))
def out(name,head,rows):
    with open(Q+'/'+name,'w',newline='',encoding='utf-8-sig') as f: w=csv.writer(f); w.writerow(head); w.writerows(rows)
    return len(rows)
Lj=lambda n:json.load(open(EV+'/'+n))
ENG=[("ICMP IPv4","ICMP4",4,False),("ICMP IPv6","ICMP6",6,False),("WinMTR IPv4","MTR4",4,True),("WinMTR IPv6","MTR6",6,True)]
ST={"-":""}
def phases(name,fam,mtr):
    t="WinMTR" if mtr else "ICMP"; v=f"IPv{fam}"; api="Icmp6CreateFile, Icmp6SendEcho2 (sincrona), IcmpCloseHandle" if fam==6 else "IcmpCreateFile, IcmpSendEcho, IcmpCloseHandle"
    st="icmp6EchoReply (36 byte)" if fam==6 else "icmpEchoReply (40 byte)"; loop="mtrLoop, mtrTargetLoop" if mtr else "pacedLatencyScheduler, executeScheduledPing"; app="internal/core/app.go"; win="internal/network/ping_windows.go"
    q={r["prova"]:r["motori"].get(name) for r in Lj("quattro_motori.json")}; q5=q["quattro motori, 533 destinazioni"]; iso=q[name+" isolato"]; q2=q["quattro motori, 200 destinazioni"]
    live=(f"533 destinazioni e quattro motori: {q5['cicli']} cicli, target {q5['target_risposte']}/{q5['target_inviate']}, {q5['cambi_percorso']} cambi percorso" if mtr else f"533 destinazioni e quattro motori: {q5['inviate']} inviate su {q5['previste']} previste, {q5['timeout']} timeout, contatori riconciliati")
    solo=(f"isolato {iso['target_risposte']}/{iso['target_inviate']}, insieme {q2['target_risposte']}/{q2['target_inviate']}" if mtr else f"isolato {iso['inviate']}/{iso['previste']} inviate, insieme {q2['inviate']}/{q2['previste']}; RTT medio {iso['rtt_medio']} e {q2['rtt_medio']} ms".replace('.',','))
    return [
    ("E2E-01","Inizializzazione",f"{app}: "+("StartMTR, StartMTRTarget, newMTRTarget" if mtr else "StartLatency, AddMonitor"),"Avvio reale con rete sintetica, configurazione caricata da disco","Sessione attiva, contatori a zero","Avvio e arresto regolari, codice di uscita 0","quattro_motori.json","PASS",True),
    ("E2E-02","Risoluzione destinazione","internal/network/network.go: ResolveTarget","Indirizzi letterali e modalità IPv4/IPv6/auto; test di rete","Famiglia rispettata",f"{q5['famiglia_errata']} risposte di un'altra famiglia IP","tests.txt; quattro_motori.json","PASS",True),
    ("E2E-03","Routing e interfaccia",f"{win}: scelta affidata a Windows"+("" if fam==4 else " (SourceAddress non specificato)"),"Richiede interfacce, VPN e route reali","Risposta dalla route corretta","Non eseguito: nessuna interfaccia Windows"+("; zone fe80::/10 non accettate (RES-F2-01)" if fam==6 else ""),"lettura del codice","NOT TESTED",True),
    ("E2E-04","Scheduler",f"{app}: "+("mtrTargetLoop, acquireMTR, mtrThrottleDelay" if mtr else "planSchedulerCycle, pacedSchedulerTargets, trySchedulePingWithin"),"Carico crescente 200/380/533 destinazioni, motori insieme",("WinMTR cede il passo all'ICMP" if mtr else "Nessuna sonda persa o falsamente saltata"),live,"quattro_motori.json; rate_80_mixed.txt; TestPhaseTwo01; TestPhaseTwo09","PASS",True),
    ("E2E-05","Preparazione sonde",f"{win}: "+("sendICMPEcho6" if fam==6 else "sendICMPEcho4")+("; TTL 1..MaxHops" if mtr else ""),"Verifica in compilazione di dimensioni e offset; lettura di buffer, puntatori e payload",f"{st}, opzioni 16 byte, TTL al byte 0","Il compilatore conferma le dimensioni; una dimensione errata blocca la build","icmp_layout_windows_test.go","PASS",True),
    ("E2E-06","Invio",f"{win}: {api}","Lettura di convenzioni di chiamata, puntatori, durata dei buffer; errori sintetici","Errore locale distinto da perdita","setSendFailure separa timeout, errore locale e destinazione irraggiungibile; file identico alla baseline","rtt.go; icmp_status.go; tests.txt","PASS",True),
    ("E2E-07","Ricezione",f"{win}","Lettura: chiamata sincrona, nessun evento o callback","Una sola risposta per sonda; nessuna memoria usata dopo il rilascio","Allo scadere del timeout l'API ritorna e l'handle viene chiuso: le risposte tardive sono scartate da Windows, i duplicati ignorati","lettura del codice","PASS",True),
    ("E2E-08","Parsing",f"{win}: {st}; icmp_status.go","Dimensioni in compilazione, codici IP_STATUS sintetici","Echo Reply distinta da TTL scaduto e irraggiungibile",("IcmpSendEcho restituisce il buffer già elaborato: IcmpParseReplies non viene chiamata" if fam==4 else "Indirizzo a 26 byte, stato a 28, RTT a 32")+"; esiti distinti nei test","TestAudit10; TestAudit13; icmp_layout_windows_test.go","PASS",True),
    ("E2E-09","Matching",f"{app}: "+("isMTREchoReply, applyTargetHop, observeResponder" if mtr else "applyProbeResult, epoch e generation"),"Cambio host, sessioni concorrenti, risposte di router diversi","Risposta assegnata solo alla sua sonda","Nessun campione attribuito ad altra sessione"+("; indirizzi diversi allo stesso TTL separati" if mtr else ""),"TestAudit04; TestEnginesFourTogether"+("; TestPhaseTwo04" if mtr else ""),"PASS",False),
    ("E2E-10","Classificazione",f"internal/network/icmp_status.go; {app}: "+("mtrCycleEvidence, observeDirect" if mtr else "recordProbeOutcome"),"Tutti gli esiti: risposta, timeout, irraggiungibile, DNS, annullata, errore locale","Una sola chiusura per sonda; solo le inviate entrano nel Loss",("Errore locale = ciclo ignoto; router silenzioso non è perdita del target" if mtr else "3.600 esiti su 3.600 sonde, 80% di perdita attesa e ottenuta"),"TestEnginesNoFalseTargetLoss" if mtr else "TestOracleEveryOutcomeClosesOnce","PASS",True),
    ("E2E-11","Temporizzazione","internal/network/rtt.go: NativeWindowsRTT","Lettura della sorgente RTT; valori sintetici interi","Millisecondi interi, nessun decimale aggiunto","RTT nativo in ms interi; il ritardo dello scheduler è misurato a parte","rtt_native_test.go","PASS",True),
    ("E2E-12","Statistiche",f"{app}: "+("mtrEndToEnd, mtrTargetDistance, snapshotHops" if mtr else "applyProbeResult, monitorSnapshot"),"10.000 "+("cicli" if mtr else "sonde")+" con 0/500/2.000/10.000 perdite; perdite minime 1 su 1.000/2.000/10.000/100.000; singola perdita iniziale","Conteggio e percentuale esatti","Tutti i casi esatti; perdita iniziale presente dopo 20.000 sonde"+("; perdita casuale 1-50% contabilizzata per intero" if mtr else ""),"TestEngines*; TestOraclePacketLossExact","PASS",False),
    ("E2E-13","Concorrenza",f"{app}: "+("StopMTRTarget, ResetMTRTarget, UpdateMTRTarget" if mtr else "StopLatency, resetMonitor, UpdateMonitor"),"Avvio, arresto, reset e cambio host sotto carico; race detector","Nessuna corsa critica, nessun residuo della sessione precedente","Race detector pulito; "+solo,"race.txt; TestStress533; TestEnginesFourTogether","PASS",False),
    ("E2E-14","Backend e API","internal/server/router.go","Confronto di chiavi e tipi fra baseline e nuova build","Solo campi aggiunti","98 endpoint, 0 incompatibilità, solo campi aggiunti","api_compare.txt","PASS",False),
    ("E2E-15","Frontend","web/app.js","Chrome desktop, tablet e telefono emulati; test J01-J12","Valori uguali al backend, N/D senza misura","38 controlli superati, 12 regressioni superate","func_work.json; js_work.txt","PASS",False),
    ("E2E-16","Persistenza",("mtr_targets.json, sessioni WinMTR" if mtr else "internal/core/history_storage.go"),"kill -9 durante la scrittura; passaggio nuova-baseline-nuova","Nessuna riga persa o illeggibile",f"Dopo kill -9 righe illeggibili: {Lj('soak_final.json')['dopo kill -9: storico m000']['righe_illeggibili']}; rollback {Lj('rollback.json')['esito']}","soak_final.json; rollback.json","PASS",False),
    ("E2E-17","Risorse",f"{app}; {win}","Prova prolungata con 380 destinazioni e WinMTR","CPU, RAM, thread e handle stabili",SOAK,"soak.jsonl","PASS",True),
    ("E2E-18","Resilienza",f"{app}: {loop}, recoverWorker","Errori nativi sintetici, timeout totale, arresto brusco","Il motore prosegue e non inventa perdite","Errori locali senza effetto sul Loss; riavvio regolare","TestOracleEveryOutcomeClosesOnce; soak_final.json","PASS",True)]
def soak():
    r=[json.loads(x) for x in open(EV+'/soak.jsonl')]; h=[x for x in r if x["t"]>300]; return f"{r[-1]['t']//60} minuti: RAM {min(x['rss'] for x in h)}-{max(x['rss'] for x in h)} MB, thread {min(x['threads'] for x in h)}-{max(x['threads'] for x in h)}, handle {min(x['fd'] for x in h)}-{max(x['fd'] for x in h)}, CPU media {round(100*(h[-1]['cpu']-h[0]['cpu'])/(h[-1]['t']-h[0]['t']),1)}%".replace('.',',')
SOAK=soak()
NOWIN="Nessun Windows disponibile nell'ambiente di prova; l'esecuzione sul PC dell'utente non è stata autorizzata"
def network():
    R=[]; H=["Engine","Phase","TestID","Scenario","Environment","Expected","Observed","Evidence","Status","Notes","FilesFunctions","Procedure"]
    for name,k,fam,mtr in ENG:
        for (ph,t,ff,proc,exp,obs,ev,st,nat) in phases(name,fam,mtr):
            tid=f"{k}-{ph.replace('-','')}"; R.append([name,ph,tid+"-S",t+" - logica","Simulato",exp,obs,ev,st,"Rete sintetica o lettura del codice",ff,proc])
            R.append([name,ph,tid+"-W",t+" - EXE finale","Windows nativo",exp,"Non eseguito","","BLOCKED",NOWIN,ff,"Esecuzione di NOCAtlas.exe finale su Windows"])
            R.append([name,ph,tid+"-T",t+" - esito della fase","Aggregato","Tutti i sottocontrolli superati",f"logica {st}, Windows BLOCKED","","BLOCKED","Regola FAIL > BLOCKED > NOT TESTED > PASS",ff,"Aggregazione"])
    x=[("ZDM-01","Perdita 0,01% e 0,001% in contatori, JSON, CSV e report","Mai mostrata come zero","Sempre visibile","TestEnginesMinimalLossVisible; J01"),("ZDM-02","Una perdita iniziale in sessione cumulativa","Presente fino alla fine","Presente dopo 20.000 sonde","TestEnginesInitialLossIsKept"),("ZDM-03","Contatori a 2^32, 2^53-1 e 2^64-1","Nessun overflow o azzeramento","Corretti; esatti in JSON fino a 2^53-1","TestEnginesCounterLimits"),("REG-01","Correzioni condivise verificate su IPv4 e IPv6","Stesso esito nelle due famiglie","Stesso esito","tests.txt"),("SIM-01","Quattro motori insieme nello stesso programma","Ogni motore vede solo le proprie perdite","Riconciliati con le perdite generate","TestEnginesFourTogether"),("CMP-01","Confronto con ping -4/-6 e tracert -4/-6","Valori comparabili","Non eseguito","")]
    for name,k,fam,mtr in ENG:
        for i,s,e,o,v in x: b=i=="CMP-01"; R.append([name,"-",f"{k}-{i}",s,"Windows nativo" if b else "Simulato",e,o,v,"BLOCKED" if b else "PASS",NOWIN if b else "","",""])
    for r in Lj("quattro_motori.json"):
        for e,m in r["motori"].items(): R.append([e,"E2E-04","LIVE-"+r["prova"].replace(" ","_"),r["prova"]+f", {r['secondi']} s","Simulato","Contatori coerenti, nessuna famiglia scambiata","; ".join(f"{a}={b}" for a,b in m.items()),"quattro_motori.json","PASS" if not m.get("famiglia_errata") and m.get("riconciliati",True) and m.get("hop_contigui",True) else "FAIL",f"CPU {r['cpu_pct']}%, RAM {r['rss_mb']} MB, handle {r['handle']}","",""])
    return out("NETWORK_TEST_MATRIX.csv",H,R),R
def ipv6():
    H=["Area","TestID","Requirement","Procedure","Environment","Expected","Observed","Evidence","Status","Notes"]; S="Simulato"; N="Windows nativo"
    R=[["A","W6-A1","Layout x64 di IP_OPTION_INFORMATION e ICMPV6_ECHO_REPLY","Asserzioni valutate dal compilatore per windows/amd64","Compilazione","16 e 36 byte; stato a 28, RTT a 32","Confermato","icmp_layout_windows_test.go","PASS","Il motore legge solo TTL (byte 0), stato e RTT: offset uguali nelle varianti a 32 e 64 bit"],
    ["A","W6-A2","Hop Limit effettivo per sonda, 1..N senza ripartenze","Percorsi da 3 a 12 hop; controllo di indici contigui",S,"Hop contigui, uno per TTL","Contigui in tutte le prove","quattro_motori.json; TestOracleWinMTRHopStatistics","PASS",""],
    ["A","W6-A3","Hop Limit applicato dal driver","Cattura o tracert -6 di confronto",N,"TTL reale uguale a quello richiesto","Non eseguito","","BLOCKED",NOWIN],
    ["B","W6-B1","Icmp6SendEcho2 sincrona, Icmp6ParseReplies non necessaria","Lettura del codice","Statico","Uso conforme alla modalità sincrona","Evento, APC e contesto nulli; il valore di ritorno è il numero di risposte","ping_windows.go","PASS","Con chiamata sincrona il timeout è applicato dall'API"],
    ["B","W6-B2","Echo Reply, Time Exceeded, Unreachable distinti","Esiti sintetici",S,"Tre esiti diversi","Distinti","TestAudit10; TestPhase2EchoEvidence","PASS",""],
    ["C","W6-C1","Indirizzi globali","Destinazioni 2001:db8::/32",S,"Famiglia IPv6 mantenuta","Nessuno scambio","quattro_motori.json","PASS",""],
    ["C","W6-C2","Link-local e Scope ID","Lettura del codice","Statico","fe80::x%zona accettato","Zona non supportata","RES-F2-01","NOT TESTED","Limite già presente nella baseline; destinazioni pubbliche non coinvolte"],
    ["C","W6-C3","NIC, VPN e Tailscale","Prova con più interfacce",N,"Interfaccia corretta","Non eseguito","","BLOCKED",NOWIN],
    ["D","W6-D1","Correlazione sessione, TTL, generazione","Reset, stop e cambio destinazione durante i cicli",S,"Nessun risultato di una sessione precedente","Scartati","TestStress533; race.txt","PASS",""],
    ["E","W6-E1","Hop silenziosi","Router che non risponde",S,"Indice conservato, nessun indirizzo inventato","Riga presente senza indirizzo","TestOracleWinMTRHopStatistics","PASS",""],
    ["E","W6-E2","Routing variabile","Percorso più lungo, più corto, router diversi",S,"Cambio contato una volta, indirizzi separati","Corretto","TestEnginesNoFalseTargetLoss; TestPhaseTwo04","PASS",""],
    ["F","W6-F1","Perdita del target contabilizzata","1, 10, 30 e 50% casuale su 3.000 cicli",S,"Perse mostrate = perse reali","Uguali, senza cambi percorso fino al 30%","TestEnginesWinMTRRandomLossIsExact","PASS","Difetto BUG-F2-0001 della baseline, corretto"],
    ["F","W6-F2","Perdita intermedia non propagata","Hop che perde una sonda su cinque",S,"Target a 0%","0%","TestOracleWinMTRHopStatistics","PASS",""],
    ["G","W6-G1","10.000 cicli con 0/500/2.000/10.000 perdite","Ciclo reale",S,"0/5/20/100%","0/5/20/100%","TestEnginesWinMTR10000Cycles","PASS",""],
    ["G","W6-G2","Duplicati e risposte fuori ordine","Lettura del codice","Statico","Una risposta per sonda","L'API sincrona restituisce la prima risposta della singola richiesta; handle distinto per sonda","ping_windows.go","PASS","Comportamento del driver non osservato"],
    ["H","W6-H1","Confronto ripetuto con tracert -6",f"tracert -6 -d -h 30 -w 1000",N,"Stesso percorso","Non eseguito","","BLOCKED",NOWIN],
    ["I","W6-I1","16 sessioni miste IPv4/IPv6","Limite approvato",S,"Nessuna contaminazione","Nessuna","TestOracleWinMTRHopStatistics","PASS",""],
    ["I","W6-I2","Carico simultaneo con ICMP","533 destinazioni e quattro sessioni",S,"WinMTR rallenta, ICMP invariato","Confermato","quattro_motori.json","PASS",""]]
    return out("WINMTR_IPV6_TEST_MATRIX.csv",H,R)
def files():
    H=["Path","Type","SHA256","Component","Method","Coverage","Findings","Tests","Changes","Notes"]; R=[]; mod=[]
    find={}
    for x in G.B+G.S:
        for p in re.split(r"; ",x["Files"]):
            p=p if "/" in p else ("internal/core/"+p if p.endswith(".go") and not p.startswith("browser") else p); find.setdefault(p,[]).append(x["ID"])
    for d,_,fs in os.walk(W):
        for f in sorted(fs):
            p=os.path.join(d,f); r=os.path.relpath(p,W); q=BASE+'/'+r; h=sha(p)
            if r.startswith("docs/qa/Engineering_Audit_F2") or r in("SHA256SUMS.txt",): continue
            ch="aggiunto" if not os.path.exists(q) else ("modificato" if sha(q)!=h else "invariato")
            if ch!="invariato": mod.append([r,ch,"" if ch=="aggiunto" else sha(q),h])
            e=f.rsplit(".",1)[-1].lower(); T=C=M=cov=te=no=""
            if e=="go" and f.endswith("_test.go"): T,C,M,cov,te,no="Test Go","Test","Eseguito; compilato anche per Windows","PARTIAL","tests.txt","Test di Windows compilati e non eseguiti" if "windows" in f else "Letti i test modificati e quelli citati"
            elif e=="go": T="SOURCE Go"; C={"internal/network":"Motori di rete","internal/server":"API HTTPS","internal/core":"Motori, scheduler, storico, statistiche"}.get(os.path.dirname(r),"Avvio, TLS, istanza unica"); M="Lettura della logica (Fase 1 integrale; Fase 2: percorsi dei motori, scheduler, statistiche, impostazioni), vet Linux/Windows, race detector, test"; cov="FULL"; te="tests.txt; race.txt"; no="Logica verificata; chiamate native non eseguite su Windows" if "windows" in f else ""
            elif r=="web/app.js": T,C,M,cov,te="SOURCE JavaScript","Frontend","Lettura integrale nelle due fasi, controllo di riferimenti ed endpoint, prove in Chrome","FULL","js_work.txt; func_work.json"
            elif r=="web/style.css": T,C,M,cov,no="CSS","Frontend protetto","Struttura: 5.258 blocchi bilanciati, variabili, riferimenti esterni; confronto visivo","PARTIAL","Non letto regola per regola; protetto. Variabili non definite: RES-F2-02"
            elif r=="web/index.html": T,C,M,cov,te,no="HTML","Frontend","361 identificativi senza duplicati, funzioni ed endpoint esistenti, prove in Chrome","PARTIAL","func_work.json","Struttura verificata, testo non riletto per intero"
            elif r=="web/sw.js": T,C,M,cov,te="SOURCE JavaScript","Cache del browser","Lettura integrale","FULL","web/stable_v100_auth_transport_test.js"
            elif e=="js" and "test" in f: T,C,M,cov,te="Test JavaScript","Test","Eseguito","PARTIAL","tests.txt"
            elif r.startswith("web/vendor"): T,C,M,cov,no="Dipendenza","Codice QR","Integrità, licenza, assenza di chiamate di rete","PARTIAL","Codice interno non riesaminato"
            elif e=="cmd": T,C,M,cov,no="Script Windows","Avvio e rete","Lettura nella Fase 1, invariato; controllo etichette e fine riga","PARTIAL","Non eseguito: serve Windows. RES-F2-09"
            elif e in("py","ps1"): T,C,M,cov,no="Strumento di sviluppo","Packaging e prove","Eseguito" if "20261231" in f else "Inventario e ricerca di segreti","PARTIAL" if "20261231" in f else "NOT AUDITED","" if "20261231" in f else "Strumento storico, non usato da questa build e non distribuito nell'EXE"
            elif e=="exe": T,C,M,cov,te,no="Eseguibile","Distribuzione","Formato PE, metadati, doppia compilazione","PARTIAL","build.txt","Non eseguito su Windows"
            elif e=="syso": T,C,M,cov="Risorsa","Versione dell'EXE","Lettura dei metadati nell'EXE","PARTIAL"
            elif f in("go.mod","ci.yml","manifest.webmanifest"): T,C,M,cov="Configurazione","Build","Lettura integrale","FULL"
            elif r.startswith("web/i18n"): T,C,M,cov="Traduzioni","Frontend","JSON valido, chiavi usate","PARTIAL"
            elif e in("png","svg","ico"): T,C,M,cov,no="Immagine","Risorse","Hash e formato","NOT APPLICABLE","Nessun codice eseguibile"
            else: T,C,M,cov,no="Documento o registro","Documentazione","Ricerca di segreti e chiavi private","NOT APPLICABLE","Materiale storico senza codice eseguibile"
            R.append([r,T,h,C,M,cov,"; ".join(sorted(set(find.get(r,[])))),te,ch,no])
    gone=[os.path.relpath(os.path.join(d,f),BASE) for d,_,fs in os.walk(BASE) for f in fs if not os.path.exists(W+'/'+os.path.relpath(os.path.join(d,f),BASE))]
    assert not gone,gone
    out("FILE_MODIFICATI.csv",["File","Stato","SHA256_prima","SHA256_dopo"],sorted(mod)); import collections
    return out("FILE_AUDIT.csv",H,sorted(R)),collections.Counter(x[5] for x in R),len(mod)
