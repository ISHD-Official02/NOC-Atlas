# Changelog completo — Atlas Signal Definitivo


=== 2026-11-28 — Atlas Signal Definitivo (signal-master-20261128-r6) ===
- Correzioni audit: hop finale WinMTR, loss end-to-end N/D se ignoto, responder reale, limite sessioni persistente, callback tardive isolate; retry storico per file e rollback append; PNG decodifica/limiti; otto intervalli screenshot; risposte API tardive rifiutate.
- ICMP: protezioni lifetime buffer, statistiche esatte, conservazione picchi, campioni tardivi memoria/disco; validazione nativa ancora necessaria.
- Sicurezza: Go 1.27.4, download radicato, protezioni percorsi, limiti PNG/timeout, permessi dove applicabili; HTTPS-only preservato. Backup configurazioni serializzato e controllato, fail closed nei percorsi API sensibili.
- Grafico unico Atlas Signal, palette e proporzioni adattive del riferimento, min-max, area opzionale, Focus, scala adattiva/completa, eventi distinti, legenda e picchi RAW.
- Live: eliminata animazione intermedia, aggiornamento solo a cambiamento dati API o operazione utente; niente demo o RAF temporale. Tooltip completo RAW/bucket e N/D, ultimo valido e contatori coerenti, overlay stabile a mouse fermo e contenuto nel viewport, nessun ridisegno Canvas per hover. Asset r6.
- Test: 4 package Go + race/vet, 13 script JS, 80/80 matrice Chromium, 12/12 interazioni, 5/5 Live/hover, 2/2 confronto dataset definitivo, PE e riproducibilità binaria. Windows nativo, burn-in e release gate aperti: vedere REPORT_FASE2.md.

# NOC Atlas v1.0.0 Stable Portable Windows x64 — Atlas Signal Definitivo

**Build ID: signal-master-20261128-r6 — CANDIDATA INTEGRATA, CON ULTERIORI TEST NECESSARI.**

Compilazione nuova e reale del 28 novembre 2026. Versione 1.0.0-stable invariata. Backend Go 1.27.4, Windows amd64 GUI, CGO=0. Modalità portable e HTTPS-only preservate nel codice. Nessuna installazione o modifica sulla VPS o sul mini PC. Partenza dalla baseline del 20/11 attraverso il ramo interno r5, effettivamente modificato; il ramo precedente non è la consegna. L'EXE è diverso da entrambi. Due compilazioni GUI identiche byte per byte nello stesso ambiente.

## Provenienza e hash
- Originale 20/11 EXE SHA-256: `0237b0ce94b7e2b425fff1159dece14dbfd8bbb2e3c1604fdd64cb9087c8b512`.
- Ramo interno r5 EXE SHA-256: `799fac925db20c25d69ee3e83f5c6cd16cd6c6de5c0609213a30aff4497f1243`.
- Nuovo EXE SHA-256: `db5bbc9ac08f22ff51a446cf18b5d756dc90c3115ecaa38a9bd42a4b0e656618`.
- DEBUG (solo SOURCE): `524d6a1b0843b0187827c34d2ade355f335ec04a80c09553ead072e90452b5a1`.
- RAR definitivo approvato: `NOC_Atlas_Signal_Prototipo_Definitivo_2026-11-28.rar`, SHA-256 `31dbeddb5ae996ca47e505e3c935a40bcd4f8646c0d91c0e81ef26be229b6fb6`. Sorgenti e test del prototipo conservati separatamente in SOURCE. Non è stato sostituito il frontend operativo con il prototipo e non è stato incorporato il dataset demo nel runtime.
- Toolchain Go 1.27.4 SHA-256 archivio: `7226736c2339719cda28fbf3a54d71aa63bcefe376e98cef00034268dab24840`.
- Due ZIP originali 20/11 verificati con SHA-256 della Fase 1, invariati. Nuovi ZIP hanno manifest autonomo e stesso EXE.

## Esito delle nove anomalie riprodotte in Fase 1
| ID | Intervento | Test attuale |
|---|---|---|
| MTR-01 | Hop finale identificato da Echo Reply e indirizzo responder, non ultima occorrenza IP | PASS (hop 6, 0,1132% su fixture hop 6/30) |
| MTR-02 | Nessun fallback end-to-end verso hop non confermato; N/D | PASS |
| MTR-03 | Limite sessioni persistente 1–16, non sovrascritto dal profilo | PASS Custom+Reliability, save/load; due slot concorrenti testati |
| MTR-04 | Nessun responder sintetizzato dal target richiesto | PASS |
| MTR-05 | Callback tardive annullate al termine sessione | PASS |
| DATA-01 | Retry per soli file non confermati; rollback append parziale | PASS |
| PNG-01 | Decodifica PNG completa, limiti pixel e concorrenza | PASS |
| PNG-02 | Intervalli 1h/3h/6h/12h/24h/7d/30d/custom | PASS sette periodi standard sul server; custom frontend/API implementato |
| GUI-01 | Request ID, verifica monitor/periodo, invalidazione del vecchio grafico | PASS test Promise concorrente e browser |

Non si tratta di certificazione delle API native Windows; i test usano dati e condizioni controllate. Ulteriori dettagli delle correzioni già integrate e testate nuovamente:

- MTR-01/02/04: identificazione finale mediante Echo Reply e IP normalizzato del responder; nessuna attribuzione all'ultimo hop per default. Hop oltre il finale marcati storici. Timeout con indirizzo nullo/non specificato non invalida da solo l'evidenza precedente. End-to-end sconosciuto segnalato in UI. Test sintetici IPv4/IPv6 e riproduzione hop 6/30 superati; non provato con API native Windows reali.
- MTR-03: persistenza limite richiesto 1–16 indipendente dai profili, rimozione sovrascritture implicite. Distinzione limite sessioni e limite probe; nei profili Large Scale in Reliability i probe restano serializzati a 1 per proteggere ICMP, senza riscrivere il valore salvato. Cambio limite probe durante runtime, start-all in ordine deterministico. Non implementata coda FIFO di sessioni oltre il limite; esse vengono rifiutate. Non verificati 2/4/8 flussi Windows simultanei reali.
- MTR-05: invalidazione callback e aggiornamenti tramite contesto di cancellazione, guardia stop, reset della sessione quando avviata. Test risultato tardivo superato; non dimostrati tutti i race stop/start/delete/ECMP.
- MTR-06/07 parziali: riepilogo latenza finale e jitter finale per punti storici; peggior hop rimane indicatore distinto. Diagnostica limite desiderato/effettivo. Non completo versionamento dei percorsi o fairness FIFO, né eliminazione di ogni possibile bias dei campioni.
- DATA-01: commit per singolo file, rimozione dei file già confermati dal batch da ritentare, truncate/Sync in caso di errore di append. Test con file z bloccato e retry superato. Un tail incompleto preesistente viene rifiutato, non cancellato: richiede recupero manuale; non dimostrata idempotenza dopo crash/power loss o rollback fallito.
- DATA-02/03 parziali: Save serializzato e backup controllato, file config mode 0600 su sistemi che supportano tale semantica; miglioramento campi esatti di summary ponderati e distinzione campioni validi/timeout. Non transazione atomica multi-file, ACL Windows e rollback configurazioni dopo errore ancora da verificare.
- PNG-01/SEC-02: decode PNG completo, limite 32 milioni pixel e dimensioni, lock anche prima del parsing per limitare memoria concorrente, limiti payload esistenti; nessuna cancellazione bulk aggiunta. File bulk esclusivo e Sync con cleanup su errore; non è una commit atomica crash-safe né quota globale disco.
- PNG-02: 1h, 3h, 6h, 12h, 24h, 7d, 30d e personalizzato (max 30 giorni, token timestamp validato), server/cartella e UI bulk. Supporto frontend/backend intervalli e date. Non provati flussi reali bulk 300–3000 PNG, retry selettivo, export WinMTR bulk e ripresa dopo chiusura del browser. Il percorso resta data/exports: nessun salvataggio arbitrario introdotto.
- GUI-01: request ID, controllo destinazione/periodo e scarto risposta tardiva; test JS con Promise ritardata superato.
- ICMP-03 parziale: KeepAlive per buffer/parametri nativi; non modificato algoritmo RTT, non confermati offset Windows SDK, scope ID link-local e comportamento nativo. ICMP-01/02 ancora aperti per validazione reale.
- SEC-01: Go 1.27.4 aggiornato, script e CI aggiornati, go mod verify eseguito. Govulncheck non disponibile: nessuna affermazione di assenza CVE.
- SEC-03: verifica percorsi e link, download radicato con os.OpenRoot; root data resta confine di fiducia amministratore locale; junction/reparse point Windows e TOCTOU da validare.
- SEC-05: modalità file config più restrittiva dove applicabile; ACL e certificati Windows non certificati.
- SEC-06: timeout MTR normalizzato entro 30s.

## Correzioni aggiuntive nella revisione r6
- Backup configurazioni serializzato con Save, file temporaneo univoco 0600, verifica errori apertura/lettura/scrittura ZIP/close/Sync/rename e rimozione temporanei su errore. Un errore non produce un backup indicato come valido. Test Go dedicato per due backup e guasto I/O.
- Cinque percorsi API sensibili (impostazioni, rimozione monitor, import, reset/rimozione gruppo, reset grafico) rifiutano l'operazione se il backup preliminare fallisce. La migrazione non marca erroneamente il backup come riuscito. Non equivale a transazione atomica multi-file, non risolve ACL Windows o power loss.

## Grafico Atlas Signal unico definitivo — r6
- Un solo renderer Signal: palette Dark/Light, griglia, assi 1/2/5, fascia Min–Max, spessore curva 1,75, area opzionale, scala adattiva/completa, soglie, timestamp RAW dei picchi, eventi distinti, legenda RAW/medio e Focus. Nessun selettore di varianti. Layout operativo con controlli e sidebar preservati; non è promessa di pixel identici per l'intera dashboard.
- **Nessuna animazione artificiale dell'asse o della curva.** Eliminato il loop RAF temporale presente nel ramo interno r5. Aggiornamento da payload reali di storico e snapshot: confronto firma dati, non orologio server. Polling originale preservato, nessun dato sintetico, nessuna accelerazione 10× in produzione. Range personalizzato fisso. Un nuovo dato causa ridisegno; polling invariato e hover non muovono il grafico. Resize, cambio scala, periodo o tema causano ridisegno necessario.
- Tooltip completo su RAW e bucket: Bucket, Campioni totali/validi, Media, Min/Max, Ultimo valido, Packet Loss RAW, più dati RAW/eventi/timestamp picco e jitter quando disponibili. Dati mancanti N/D; nessuna latenza zero inventata. Riferimento al bucket realmente disegnato; contatori aggregati e ultimo valido da dati esistenti, media ponderata. Aggregazione di bucket interi, senza suddivisione artificiale dei campioni server. Precisezza limitata alla granularità disponibile dal backend.
- Crosshair, selezione picco e tooltip persistente con puntatore fermo all'arrivo di nuovi dati, senza transizioni CSS. Overlay fisso agganciato al body (o al dialog Focus), non intercetta il mouse e viene contenuto nel viewport; modalità mobile compatta. Ritorno al body all'uscita Focus; Escape e uscita puntatore; touch e tastiera preservati. Controllo stale request al cambio monitor/intervallo.
- Cache asset/SW revisionata a signal-master-r6, versione pubblica invariata.
- Confronto con dataset del RAR definitivo: 121 campioni e massimo 367 ms conservati in entrambi i temi; screenshot a supporto. Non è confronto pixel identico tra dashboard operativa e prototipo.

## Test effettivamente eseguiti su r6
| Test | Esito |
|---|---|
| Go test -count=1 ./... | PASS 4 package Linux |
| Go test -race -count=1 ./... | PASS 4 package Linux |
| Go vet Linux / Windows x64 | PASS analisi statica |
| Go mod verify | PASS |
| gofmt -l | PASS |
| Script JavaScript di regressione | PASS 13 script |
| Chromium, temi / viewport / intervalli | PASS 80/80 |
| Chromium, controlli responsive e interattivi | PASS 12/12 |
| Chromium, Live/hover con timer e API simulate | PASS 5/5 viewport |
| Verifica Live: campioni invariati, polling senza ridisegno, nuovo campione, hover persistente, campi bucket, posizione tooltip, Escape | PASS nei cinque scenari |
| Confronto con dataset del prototipo definitivo | PASS 2/2 temi: numero e massimo |
| Cross-compilazione Windows x64 GUI + debug | PASS |
| Riproducibilità GUI, seconda compilazione | PASS byte identici |
| PE/asset web incorporati | PASS 5 asset: index.html, app.js, style.css, sw.js, manifest.webmanifest |
| ZIP CRC e SHA-256 manifest | verificati in packaging |

I test browser usano il frontend effettivo con API sintetiche, non il motore nativo della VPS. Non equivalgono a prove Windows reali. Lo script di confronto usa il dataset del prototipo, non misure reali. Gli script, log, JSON e PNG QA sono forniti per riproducibilità. I report di vecchie versioni nella baseline non sono nuovi PASS.

## Gate ancora aperti / limiti da rispettare
- **Windows nativo BLOCKED**: ICMPv4/v6, API native, scope ID link-local, precisione RTT, WinMTR 2/4/8 sessioni reali, cambi route/ECMP, autostart, istanza e arresto effettivi. ICMP-01/02/03 e MTR-06/07 sono parzialmente risolti o da validare. Non sostituire RTT Windows con un valore inventato. Nessuna coda FIFO completa oltre limite.
- **Persistenza**: DATA-04 scansione inversa con record fuori ordine e malformed, duplicati su disco, crash/power loss e transazione multi-file non completamente risolti. Backup e migrazione reali non provati; nessuna garanzia di rollback bidirezionale.
- **Sicurezza**: SEC-04 trust proxy/Host/Origin e rebinding non chiusi; ACL Windows/reparse points, govulncheck e fuzz sistematico non completati. Go aggiornato, audit non certifica assenza vulnerabilità. Limiti PNG e root applicati, ma budget globale disco e atomicità crash-safe non completi.
- **Screenshot**: 8 periodi implementati, test server per 7 standard, custom nella GUI. Bulk 300–3000 end-to-end, selezione percorso arbitrario, WinMTR bulk, resume/retry selettivo e comportamento background non chiusi; resta il percorso data/exports. Nessun test automatico deve sovrascrivere la produzione.
- **Responsive/browser**: Chromium emulato, 5 viewport per matrice, 6 per interazioni, Light/Dark. Safari, Firefox, Samsung Internet, dispositivi fisici, 4K e tutti i DPR/orientamenti intermedi non verificati. Non certificati i controlli avanzati asse manuale e motion precedenti; la grafica Signal usa scala adattiva/completa. La fedeltà pixel-per-pixel del layout completo non è certificata.
- **Stabilità/scalabilità**: burn-in 24/48/72h, RAM/CPU/handle/storage, benchmark 10–2000 destinazioni e p95/p99 API, backup/upgrade/rollback su copia reale non eseguiti. Nessuna promessa di assenza assoluta di regressioni.
- Non tutte le voci del prompt di audit esteso sono chiuse, né l'analisi di ogni riga è stata completata. Verdetto non è VALIDATA. Tutti gli interventi presenti confluiscono in questo unico artefatto, non in build separate.

Precisazione r6: gestione backup migliorata come sopra; crash safety multi-file ancora aperta. Non è stata svolta la revisione manuale completa di tutte le righe. Le misurazioni del prototipo non equivalgono a benchmark di CPU/RAM di produzione. Non tutti i requisiti dell'audit esteso sono chiusi: stato candidato, non VALIDATA.

## Aggiornamento e ripristino prudente
1. Non sostituire la build in produzione durante la prova. Conservare EXE, cartella data, certificati e impostazioni con backup a processo fermo. Nessuna condivisione della cartella data tra due processi.
2. Estrarre EXE_ONLY in una directory separata; verificare SHA256SUMS con VERIFY_SHA256.cmd; avviare NOCAtlas.exe. Testare inizialmente con copia dei dati o configurazione separata; evitare conflitto porta/istanza/autostart. Se l'istanza esistente è in funzione, non avviare due copie sulla stessa macchina.
3. Verificare ICMP IPv4/IPv6, WinMTR hop finale e 2/4/8 sessioni, persistenza dopo riavvio, grafico Live (15m, 1h, 7d), hover, scala, Focus, PNG singoli e automatici, storico e accesso LAN/Tailscale HTTPS. Fare burn-in 24/48/72h e test di carico sul sistema reale prima di promuovere a produzione.
4. Rollback: arrestare candidata, conservare copia dei dati generati nel frattempo, ripristinare insieme EXE e backup originale; dati acquisiti successivamente non automaticamente recuperabili. Non cancellare lo storico originale.

## Riproduzione QA e build
- Sorgente completo: eseguire BUILD_WINDOWS_X64.cmd con Go 1.27.4 oppure comando documentato in BUILD_INFO.txt. Il test di riproducibilità è stato eseguito su Linux con cross-compilazione, non garantito con toolchain o flag diversi.
- Da root sorgente: go test -count=1 ./...; go test -race -count=1 ./...; go vet ./...; GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...; go mod verify.
- JavaScript: eseguire ogni web/*test.js con Node. Per browser: Python Playwright, Chromium (/usr/bin/chromium), impostare NOC_WEB al percorso assoluto web e NOC_QA_OUT a directory esterna di output; eseguire interval_matrix.py, browser.py, definitive_live.py. Il confronto compare_approved.py richiede il RAR definitivo al percorso indicato nello script. Non usare dati di produzione.
