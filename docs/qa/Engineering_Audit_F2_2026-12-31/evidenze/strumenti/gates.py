# 23 gates: every sub-control has its own state; the gate state is derived, never written by hand.
P,B,N="PASS","BLOCKED","NOT TESTED"
W="nessun Windows disponibile e nessuna autorizzazione a usare il PC dell'utente"
GATES=[("QG-01","Integrità e provenienza baseline",[("Hash di ZIP, EXE e archivi Go",P,"identici alla consegna del 26/12"),("Ricompilazione della baseline",P,"EXE identico byte per byte")]),
("QG-02","Inventario e audit file-by-file",[("Inventario completo",P,"FILE_AUDIT.csv"),("Logica Go e app.js",P,"letti per intero nelle due fasi"),("CSS regola per regola",N,"solo struttura: file protetto da 957 KB"),("Script storici di packaging",N,"non usati e non distribuiti nell'EXE")]),
("QG-03","Architettura e copertura SOURCE",[("Percorso motore-API-GUI-storico",P,"capitolo 4"),("Riferimenti fra HTML, JS e API",P,"nessun endpoint o handler mancante"),("Copertura CSS completa",N,"vedi QG-02")]),
("QG-04","Advanced Bug Hunting e correzioni",[("Riproduzione prima della correzione",P,"registro bug: 19 su 21 riprodotti, 2 accertati dal codice"),("Regressioni permanenti",P,"16 test Go e 12 JavaScript nuovi"),("Causa radice e priorità",P,"REGISTRO_BUG.csv")]),
("QG-05","Security Assessment e Remediation",[("Prove dinamiche in loopback",P,"dast_work.json"),("Vulnerabilità trovate e corrette",P,"SEC-F2-0001 e 0002"),("Permessi NTFS, DLL e firewall reali",B,W)]),
("QG-06","ICMP IPv4 - Full Engine Validation",[("Logica, 17 fasi su 18",P,"NETWORK_TEST_MATRIX.csv"),("Routing e interfaccia",N,"richiede interfacce reali"),("EXE finale su Windows",B,W)]),
("QG-07","ICMP IPv6 - Full Engine Validation",[("Logica, 17 fasi su 18",P,"NETWORK_TEST_MATRIX.csv"),("Routing, link-local e zone",N,"RES-F2-01"),("EXE finale su Windows",B,W)]),
("QG-08","WinMTR IPv4 - Full Engine Validation",[("Logica, 17 fasi su 18",P,"NETWORK_TEST_MATRIX.csv"),("Routing e interfaccia",N,"richiede interfacce reali"),("EXE finale su Windows",B,W)]),
("QG-09","WinMTR IPv6 - Full Engine & Advanced Validation",[("Logica, 17 fasi su 18",P,"NETWORK_TEST_MATRIX.csv"),("Matrice specialistica, parte simulabile",P,"WINMTR_IPV6_TEST_MATRIX.csv"),("EXE finale su Windows e tracert -6",B,W)]),
("QG-10","Zero Data Manipulation",[("Conservazione delle perdite e perdite minime",P,"TestEngines*"),("Contatori a 64 bit",P,"TestEnginesCounterLimits"),("Percentuali, 0 distinto da valore piccolo",P,"J01, TestPhaseTwo08"),("Integrità fino alla GUI e allo storico",P,"J01-J12, rollback, kill -9"),("RTT nativo su Windows reale",B,W)]),
("QG-11","Backend, API, scheduler e concorrenza",[("Contratti API",P,"0 incompatibilità su 98 endpoint"),("Scheduler",P,"0 sonde saltate, frequenza corretta"),("Race detector",P,"nessuna corsa critica")]),
("QG-12","Frontend e GUI responsive",[("38 controlli in Chrome, desktop",P,"func_work.json"),("Telefono e tablet emulati, confronto visivo",P,"schermate"),("Dispositivi reali, Edge e Firefox",N,"non disponibili")]),
("QG-13","Grafici, screenshot ed esportazioni",[("Renderer identico",P,"SHA-256"),("Screenshot singoli e multipli",P,"func_work.json"),("Esportazioni",P,"func_work.json")]),
("QG-14","Storico e configurazioni",[("Lettura nei due versi",P,"rollback.json"),("Durata di conservazione",P,"J12")]),
("QG-15","Integrità dati, recovery e rollback",[("Arresto brusco",P,"soak_final.json"),("Nuova, baseline, nuova",P,"rollback.json")]),
("QG-16","Autenticazione, autorizzazioni e HTTPS",[("234 chiamate anonime respinte",P,"dast_work.json"),("Sola lettura: 117 rotte di scrittura respinte",P,"dast_work.json"),("TLS 1.2/1.3 soltanto, nessun dato in HTTP",P,"dast_work.json"),("Limite ai tentativi",P,"dal sesto")]),
("QG-17","Vulnerabilità, dipendenze, antivirus, VirusTotal, supply chain",[("Dipendenze e toolchain",P,"nessun modulo esterno; Go verificato"),("Scansione CVE con govulncheck",B,"strumento non installabile senza rete"),("Defender e SmartScreen",B,W),("VirusTotal",N,"facoltativo: consultazione non autorizzata")]),
("QG-18","CPU, RAM e risorse native",[("CPU, RAM, avvio e API",P,"entro le soglie"),("Prova prolungata",P,"soak.jsonl"),("Handle e thread di Windows",B,W)]),
("QG-19","Fluidità, lag e microstuttering",[("Fotogrammi in Chrome",P,"frame.json"),("GPU e refresh rate reali",N,"rendering software")]),
("QG-20","Compatibilità Windows e hardware",[("Formato PE x64",P,"build.txt"),("Esecuzione su Windows 10 e 11",B,W)]),
("QG-21","Stress test e stabilità prolungata",[("200/380/533 destinazioni, 1 e 4 browser",P,"bench.txt"),("Durata in laboratorio",P,"soak_final.json"),("24 ore su Windows",B,W)]),
("QG-22","Zero Regression e componenti protetti",[("Renderer e style.css",P,"SHA-256 identici"),("Invarianti INV-01...INV-16",P,"capitolo 2"),("Regressioni incrociate dei motori",P,"IPv4 e IPv6 insieme"),("Confronto con la baseline su Windows",B,W)]),
("QG-23","Coerenza SOURCE/EXE, packaging ed esecuzione finale",[("Due build indipendenti identiche",P,"build.txt"),("Ricompilazione dallo ZIP estratto",P,"verifica dopo la creazione degli ZIP; manifest esterno"),("Manifest interni ed esterni",P,"verifica_archivi.txt"),("Avvio dell'EXE distribuito",B,W)])]
def state(s):
    x=[a[1] for a in s]; return "FAIL" if "FAIL" in x else B if B in x else N if N in x else P
