# NOC Atlas v1.0.0 Stable Portable — Fase 1
## Audit tecnico: riscontri verificati e piano di intervento
**Data:** 28 novembre 2026 | **Baseline:** Smartphone GUI Refinement del 20 novembre 2026 | **Verdetto:** NON VALIDATA per una nuova promozione definitiva.

Questo report documenta l'audit eseguito nella sessione, non una certificazione esaustiva. Non sono stati modificati i pacchetti originali, né compilata una nuova applicazione. Sono stati eseguiti test su copie temporanee Linux, inclusi test diagnostici separati. L'inventario copre tutti i file, ma il riesame manuale riga per riga di tutti i sorgenti e documenti, il profiling Windows, il burn-in e la validazione dei dispositivi non sono stati completati. Non è stata effettuata alcuna operazione sulla VPS o sul mini PC.

## 1. Provenienza, integrità e copertura
- I due ZIP si aprono integralmente e tutti i 991 file (940 SOURCE, 51 EXE_ONLY; nessuna entry directory) hanno superato lettura e CRC. Tutti i 989 file elencati nei due manifest SHA256 corrispondono; i due manifest non si auto-elencano. Si veda inventario_file.csv, integrita.json e SHA256.txt. Tutti i 991 sono inventariati; copertura funzionale individuale: parziale, non 991 file validati. 64 file Go, 15 JS, 1 CSS, 1 HTML nel SOURCE; 819 documenti TXT/MD. I documenti storici non sono prova di test attuali.
- BUILD_INFO.txt identico nei pacchetti: data 20/11/2026, status dichiarato TEST CANDIDATE, toolchain Go 1.27.3, CGO_ENABLED=0, base Premium GUI DockFix. Il PE è GUI x64, versione Go verificata con `go version -m`, trimpath, GOAMD64=v1. Il timestamp PE è zero, quindi la data 20/11 proviene dai metadati dichiarati e non dal timestamp PE. Tabella import statica: kernel32.dll; DLL caricate dinamicamente (ad es. iphlpapi.dll) non sono tutte in tabella. Assenza di firma Authenticode nella Security Directory; non è di per sé una vulnerabilità, ma non si ha una firma di provenienza. DLL characteristics 0x8160. VERSIONINFO binario non verificato in dettaglio; risorsa .syso presente.
- EXE principale nei due ZIP identico: `0237b0ce94b7e2b425fff1159dece14dbfd8bbb2e3c1604fdd64cb9087c8b512`. Sei risorse web (app.js, style.css, index.html, sw.js, manifest, qrcode) presenti byte-per-byte nell'EXE. Questo non dimostra la corrispondenza binaria di ogni funzione Go: non è stata eseguita ricompilazione del prodotto in Fase 1. Anche NOCAtlas_DEBUG.exe è nel SOURCE; non è nella distribuzione EXE_ONLY. Da valutare rimozione del binario debug dal futuro sorgente solo se non necessario, mantenendo gli strumenti di build.
- Nessun file con estensione .pem/.key/.pfx/.p12/.jsonl nei due archivi; nessun marker PEM di chiave privata trovato nella scansione byte. Questo non equivale a un DLP completo: fotografie, documenti storici, JSON e credenziali in altri formati restano da controllare individualmente.
- Hash Go 1.27.3 e 1.27.4 coincidono con https://go.dev/dl/. Nessuna sostituzione della baseline. `go.mod` dichiara go 1.27.1, nessun require né go.sum; il modulo è autosufficiente per dipendenze Go esterne. Inventario standard library Windows in logs/dependencies-win.txt. QRCode locale di Kazuhiko Arase con avviso MIT (THIRD_PARTY_LICENSES.txt); revisione puntuale della provenienza e delle vulnerabilità di questo JS ancora necessaria.

## 2. Architettura e flusso
`main.go` (avvio, embed web, singola istanza, HTTPS) → `internal/core/app.go` (configurazione, scheduler paced, stato monitor, semafori distinti, statistiche, storico e WinMTR) → `internal/network/network.go` (risoluzione IP/cache) → `ping_windows.go` (API ICMP native) → applicazione risultati e code storico JSONL → `internal/server/router.go` (handler, autenticazione, API e file export) → `web/app.js`, `style.css`, `index.html` (dashboard, Canvas, navigazione, screenshot). `sw.js` gestisce cache versionata allowlist. Moduli core reliability/measurement/operations/health/inventory aggiungono diagnostica. Gli screenshot multipli sono orchestrati dal browser, non da un job server persistente.

## 3. Evidenze dagli screenshot (7 allegati)
| Allegato | Evidenza | Interpretazione |
|---|---|---|
| Immagine 2026-11-28 133131 | cartella portable con NOCAtlas.exe 10.738 KB, data, docs, script e manifest | coerente con distribuzione; il contenuto della cartella data operativa non è negli ZIP |
| 21_00_50 | Quad9 2620:fe::9: current 3,5 ms, max 258 ms, loss 0,6%, jitter 0,6 ms; asse Y fino a 40 ms; Test 3 evidenziato | scala relativa, mismatch selezione possibile, GUI-01/02 |
| 21_00_58 | Google 2001:4860:4860::8844: current 1,3 ms, max 367 ms, loss 0,7%, jitter 0,1 ms; asse Y 40 ms; Test 1 evidenziato | stessa famiglia di problemi, non prova che i valori raw siano errati |
| 21_01_11 | Quad9 2620:fe::fe: current 3,9 ms, max 228 ms, loss 0,5%, jitter 0,0 ms; asse Y 20 ms; Test 3 evidenziato | scala relativa; selezione coerente in questo screen |
| 21_01_16 | Cloudflare 2606:4700:4700::1111: current 1,2 ms, max 350 ms, loss 0,6%, jitter 0,3 ms; asse Y 10 ms; Test 2 evidenziato | scala relativa e mismatch selezione |
| 21_01_20 | MTR Google: 36h49m47s, 129823 cicli; hop 6: 129822/129675, hop 30: 5/2, 60% DEGRADED, Route Health 45, avg 13,4 ms, jitter 21,5 ms | difetto MTR-01 riprodotto; eventuali percorsi/campioni reali non ricostruibili dallo screen |
| 21_01_24 | MTR simultanei: valore 1 | comportamento riprodotto in MTR-03 con modalità affidabilità, anche profilo Custom |

I quattro grafici dichiarano 7d richiesti, circa 36h54m disponibili, 444→234 punti. A 36h54m, il bucket 7d base di 5 minuti produce circa 443–444 intervalli, coerente con `bucketDurationForAvailableSpan` (passa al minuto solo fino a 36h). Non sono 444 probe. Dati raw, log e configurazioni effettive VPS non allegati in questi ZIP: non certificabili i singoli valori RTT/loss/jitter. I dati mostrano attività IPv6 prolungata sulla VPS, non burn-in indipendente dell'audit, né prova del comportamento IPv4 o dual stack del mini PC.

## 4. Registro anomalie riprodotte (9 test diagnostici falliti)
Gli ID sotto sono univoci per difetto o requisito mancante; i rischi derivati non vengono ricontati. FAIL significa che il programma non soddisfa il risultato atteso, non errore di esecuzione del test.

| ID | Gravità | Evidenza effettiva / causa | Intervento Fase 2 e criterio di accettazione |
|---|---|---|---|
| MTR-01 | Alta | `app.go:5889` applyMTRInterpretation mantiene l'ultima corrispondenza IP. Dataset dello screenshot: hop 30, loss 60%, confidenza Alta, anziché hop 6 (0,1132% dei probe di quell'hop). | Stato separato di Echo Reply finale, route corrente e storico, senza euristica ultima/prima IP; test ripetizioni IP, hop diversi, ECMP e route change. Non riscrivere retroattivamente dati. |
| MTR-02 | Alta | stesso interprete, fallback all'ultimo hop con contatori anche quando nessun target corrisponde. Test: finalHop=2, loss 100%, DEGRADED senza destinazione identificata. | Final hop sconosciuto, end-to-end N/D e campioni insufficienti; non attribuire perdita degli intermedi al target. |
| MTR-03 | Alta | `app.go:1980–2000` ReliabilityMode impone 1; test Custom+Reliability, 2 richiesto→1 dopo salvataggio→1 dopo Load. Profili 300+/500+/1000+/2000+ e runtime >=250 attivi (3779–3890) impongono anch'essi 1. | Distinguere limite desiderato, effettivo e throttling; preservare protezione ICMP senza sovrascrivere silenziosamente preferenze; 2/4/8 sessioni, restart, profili, code e cambio limite. |
| MTR-04 | Alta | `applyTargetHop:6713` e `applyHop:5796` usano res.IP (destinazione richiesta) quando manca ReplyIP e non è timeout. Test TTL expired senza ReplyIP→target inventato su hop 9. | Non sintetizzare responder; separare target e responder, normalizzare indirizzo, riconoscere tipo risposta. Test IPv4/IPv6 senza indirizzo. |
| MTR-05 | Alta | `StartMTRTarget`, `StopMTRTarget`, `mtrTargetLoop`, `applyTargetHop`: nessun token generazione per risultato tardivo; stop seguito da apply aggiorna contatori della sessione ferma (1/1 nel test). Anche vecchie callback DNS e ciclo possono interferire. | Generazione immutabile per sessione, invalidare cancellazioni e risultati precedenti, stop/start/update/delete ripetuti e isolamento statistiche. |
| DATA-01 | Alta | `appendLatencyHistoryBatch:1283`, `runHistoryFlush:1256`, `FlushLatencyHistory:1325`: se una destinazione successiva fallisce dopo che la prima è persistita, l'intero batch viene ritentato. Test con file z bloccato: a riceve 2 record invece di 1. | Commit per file/record, retry idempotente, gestione scrittura parziale, integrità JSONL. Test fault injection su ogni passaggio. |
| PNG-01 | Alta | `router.go:1258–1391` solo png.DecodeConfig; test PNG troncato prima di IEND, png.Decode fallisce, screenshotSave restituisce HTTP 200. | Validazione completa bounded del PNG, dimensioni/pixel limitati, scrittura atomica/exclusive, contatori solo dopo conferma. |
| PNG-02 | Alta (requisito) | `index.html:674`, `app.js:6190,6253`, `router.go:1222`: solo 7d/30d. Test server rifiuta 1h,3h,6h,12h,24h. Personalizzato non previsto; periodo backend non riconosciuto cade su 6h. | Unica allowlist coerente per tutti gli intervalli, range custom validati e riportati in metadata. Non perdere 7d/30d. Test conteggi, rifiuto range invalidi, nomi e sotto-directory. |
| GUI-01 | Alta | `web/app.js:2960–2995`: historyFetchInFlight scarta nuova richiesta; risposta precedente applicata senza controllo selezione/range. Test JS su funzione originale con Promise ritardata: selected=B, rendered=A, key=A:7d. | Request ID/AbortController, applicare solo risposta pertinente, accodare l'ultima richiesta; test cambio rapido destinazione e periodo, export e screenshot coerenti. |

## 5. Ulteriori riscontri statici e rischi da verificare
Classificazione distinta dai nove test sopra; non tutti sono difetti dinamicamente riprodotti.

| ID | Classe/priorità | Evidenza e piano |
|---|---|---|
| GUI-02 | Comportamento intenzionale con rischio informativo, alta | `buildSmartLatencyScale:4279`, `draw…:4612`: scala su valori medi, compressione degli estremi via p98, clamp Y. I picchi non possono essere interpretati direttamente dal livello grafico. Mostrare linea media e inviluppo min–max, frecce/etichette picchi fuori scala, vista completa opzionale; griglia pulita e nessuno sfondo dedicato come indirizzo grafico già approvato. Test picchi 228–367, timeout, range parziale, dark/hybrid, zoom, screenshot. Non affermare che il downsampling da solo è la causa. |
| ICMP-01 | Rischio misura, alta | `ping_windows.go:195–205,303–313` usa durata wall-clock della syscall (incluso overhead locale), RTT Windows solo fallback. Separare RTT API e misura ad alta risoluzione con semantica documentata, test confronto Windows. Non attribuire automaticamente i picchi al codice. |
| ICMP-02 | Limite tecnico, media | `network.go:82+` usa net.IP, senza gestione esplicita del zone ID IPv6 link-local; `ping_windows.go` sockaddr scope non compilato. Definire supporto scope ID, test IP mapped e family forcing; preservare indirizzi globali. |
| ICMP-03 | Rischio nativo, alta | strutture Windows packed, error codes, zero return e ReplyIP; controllare dimensioni/offset su Windows SDK, KeepAlive per opzioni passate tramite uintptr, matching risposta, codici unreachable/timeout e timeout/cancel. I test Windows del pacchetto non sono stati eseguiti. |
| MTR-06 | Rischio accuratezza, alta | `snapshotMTRStatusFromTargetLocked:6889` media non pesata delle medie di tutti gli hop e worst hop con loss intermedia; `updateMTRTargetCycle:6814` prende jitter massimo degli hop. Distinguerli da RTT/jitter end-to-end; soglie e confidenza con minimo campioni e stato final hop. |
| MTR-07 | Rischio concorrenza, alta | `UpdateSettings:5459`, `acquireMTR:6557`, `releaseMTR:6591`: limite sessioni vs capacità semaforo può differire; modifica durante run marcata pending. `StartAllMTRTargets:6502` itera map non ordinata e conta già attivi come successi; nessuna coda esplicita di sessioni rifiutate. Test riduzione/aumento, fairness, cancellazione e ordine. |
| DATA-02 | Rischio persistenza, alta | `Save:727` snapshot sotto RLock e scrittura dopo unlock senza mutex dedicato all'intera transazione; richieste concorrenti possono sovrascrivere stato più recente. `UpdateSettings` cambia RAM prima del Save; backup ignorato in handler. Serializzare revisioni e commit, gestione errori, backup recuperabile, non dichiarare fallimenti come successo. |
| DATA-03 | Rischio precisione, alta | `HistorySummary` ha campi integer; `summarizeBuckets:7549` usa media intera dei bucket pesata per Received, perde precisione sub-ms e arrotondamenti; frontend preferisce summary, fallback su snap. Conservare somme esatte, contatori, min/max e jitter e distinguere live/intervallo. Uptime summary è ratio Received/Sent, non durata misurata: documentare separatamente. |
| DATA-04 | Rischio integrità/efficienza, alta | `streamHistoryJSONL:7199` presuppone ordine cronologico, salta JSON malformati senza segnalarli; `LatencyHistory:7395` ignora errori lettura e dedup solo su max timestamp. Test clock regressivo/DST, coda tardiva, corruzione, compattazione, perdita dati, dimensioni grandi; indicare storico incompleto anziché silenzio. |
| PERF-01 | Ottimizzazione candidata | Lettura storico 7d/30d scansione reverse, possibile doppia scansione per span; app.js/Canvas con polling adattivo e CSS stratificato (~14.202 righe). Profilare before/after; non ridurre sampling o retention. Misurare p50/p95/p99, RAM/handle, ritardi e skip con 10–2000 destinazioni e carico misto. |
| PNG-03 | Rischio operativo | orchestrazione browser, switch monitor/range e snapshot live, non job persistente; cartella fissa `data/exports/Screenshot_Automatici`; controlli di coerenza esistono (app.js:6279), ma navigazione, perdita rete, background Android/iOS, spazio disco, ripresa, retry selettivo e WinMTR bulk non validati. Implementare scelte sicure e manifest acquisizioni; server path default preservato. |
| SEC-01 | Aggiornamento sicurezza, alta priorità | Go 1.27.4 10/11/2026 include fix net/http e toolchain. GO-2026-6859/CVE-2026-97054: MaxBytesReader con lettura body e scrittura header concorrenti. NOC Atlas usa MaxBytesReader; raggiungibilità delle condizioni specifiche non dimostrata. Non dichiarare exploit confermato. Proporre Go 1.27.4 (archivio ufficiale verificato) dopo autorizzazione, ripetere suite e govulncheck. |
| SEC-02 | Rischio risorse, alta priorità | screenshot accetta 80 MiB JSON / 50 MiB PNG, decode base64 in memoria; bulk non sottoposto retention manuale 200 file/500 MiB. Rate limiter esiste ma budget globale disco/RAM per bulk e limiti pixel da verificare. Preflight spazio e budget concorrenti, senza cancellare screenshot utente. |
| SEC-03 | Rischio accessi file, media | sanitizzazione nomi e check lessicale Abs/prefix; `os.Open` segue link. Verificare reparse point/junction/symlink e UNC nelle esportazioni su Windows; rischio condizionato a controllo locale filesystem, non traversal remoto confermato. |
| SEC-04 | Rischio trust, media | `trustedLoopbackProxy` accetta forwarding header da peer loopback, Origin atteso da Host/forwarded host. Verificare allowlist Host, DNS rebinding, reverse proxy esplicitamente configurato e MagicDNS; non disattivare autenticazione/CSRF. |
| SEC-05 | Rischio protezione dati, media | file JSON e backup scritti con permessi 0644, ACL Windows non dimostrate; verificare ACL TLS key e hash password, backup, token, log e ZIP distribuiti. PBKDF2 e migrazione legacy esistono; nessuna credenziale reale individuata nella scansione PEM. |
| SEC-06 | Rischio timeout, media | `normalizeMTRTarget:6175` ha min TimeoutMs, ma nessun max esplicito; cast DWORD timeout nel nativo. Limitare input e tempi, test valori estremi; verificare endpoint di import e quota destinazioni. |
| RESP-01 | Da approfondire, alta | CSS patch finale per portrait min 350 max 540 e landscape max-height 500, max-width 1060. 320px e altri rapporti richiedono verifica; mantenere tablet/desktop approvati, drawer a richiesta, altezza grafico, eliminare spazi e duplicati monitor/eventi, safe area. Browser automation bloccata dall'ambiente (ERR_BLOCKED_BY_ADMINISTRATOR), nessun PASS visuale nuovo. |

Nota: gravità esprime impatto tecnico nel contesto dell'uso NOC, non punteggio CVSS. Nessuna vulnerabilità applicativa critica sfruttabile è stata dimostrata; la copertura non permette di escluderla. Le protezioni esistenti (TLS minimo 1.2, HTTPS-only, sessioni HttpOnly/Secure, ruolo readonly/admin, verifica Origin/Fetch Metadata, rate limiting, PBKDF2, validazione metodi, allowlist cache) hanno riscontri nel codice e test inclusi, non costituiscono certificazione completa. Nessun test invasivo su servizi esterni o invio dei sorgenti a scanner pubblici.

## 6. Test effettivi e limiti
| Test | Ambiente/metodo | Esito |
|---|---|---|
| A01 CRC, manifest, hash | Python ZIP, confronto file | PASS 991 CRC, 989 hash |
| A02 versione/PE | go version -m, file, objdump | PASS per architettura/metadati verificati; versione risorsa Windows parziale |
| A03 risorse embed | confronto bytes | PASS 6/6 |
| G01 `go test ./...` | Linux x64, Go 1.27.3 | PASS 4 package; tempi registrati: root 0,037 s, core 10,794 s, network 0,017 s, server 2,641 s |
| G02 `go test -race ./...` | Linux, Go 1.27.3 | PASS 4 package; core 30,892 s; non prova assenza race Windows o gare logiche |
| G03 `go vet ./...` | Linux | PASS |
| G04 `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...` | analisi statica Windows | PASS, non esecuzione |
| G05 `gofmt -l` | 64 file Go | PASS, nessun file segnalato |
| G06 `go mod verify` | locale, offline | PASS; nessun modulo esterno dichiarato |
| J01 `node --check app.js/sw.js` | Node v22.16.0 | PASS sintassi |
| J02 12 `web/*test.js` | Node, principalmente assert/statici | PASS 12/12; non browser end-to-end |
| D01–D06 test core separati | Go, dataset sintetici | FAIL 6/6, riproduzione dei difetti |
| D07–D08 test server separati | httptest, PNG sintetico, periodi | FAIL 2/2 |
| D09 test async frontend | Node VM, funzione estratta senza modifiche | FAIL 1/1 |
| B01 Chromium viewport | Playwright/Chromium 144, mock API locale previsto | BLOCKED navigazione ERR_BLOCKED_BY_ADMINISTRATOR, nessun risultato layout |
| S01 database advisory | Go release e Go vulnerability DB | PARZIALE verifica ufficiale, govulncheck/gosec non disponibili |
| W01 motore Windows reale | Windows 10/11/Server 2025 | BLOCKED, Linux stub non Windows restituisce UNSUPPORTED |
| W02 TLS LAN/Tailscale/MagicDNS reale | rete privata utente | NOT TESTED |
| W03 burn-in 24/48/72 h, 600+ probe reali, benchmark | Windows reale | NOT TESTED |
| W04 screenshot 300–3000 PNG con rendering reale | browser con backend Windows | NOT TESTED |
| W05 Firefox/Safari/Edge/Samsung Internet, iPhone/iPad/Android/tablet, rotazioni e DPR | dispositivi fisici | NOT TESTED |
| W06 autostart, istanza, ACL, recovery Windows, upgrade/rollback | Windows reale e copia data | NOT TESTED |
| W07 fuzzing sistematico, revisione completa tutte le righe/script | ambiente isolato | NOT TESTED / copertura parziale |

I log includono anche l'errore Chromium. Non usare i precedenti report inclusi nel SOURCE come nuovi PASS. I test diagnostici sono volutamente rossi, perché verificano il comportamento desiderato contro i difetti esistenti. I tempi Go sono tempi riportati dai package, non benchmark di prodotto.

## 7. Piano Fase 2, unica build (non autorizzata in questo documento)
1. Preservare originale e copia dati; congelare hash. Adottare Go 1.27.4 se autorizzato, confermare advisory e completare scansione dipendenze.
2. Correggere motore WinMTR legacy e multi-target in modo condiviso: responder effettivo e tipo di risposta, route corrente/versionata, final hop, perdita end-to-end, confidenza, jitter, generazioni e stop, concorrenza e protezione ICMP. Test deterministici IPv4/IPv6, 2/4/8 sessioni e carico.
3. ICMP: verifica nativa Windows di RTT, struct, errori, scope, cancellation, scheduler e no-sample. Mantenere precisione sub-ms e non falsificare statistiche.
4. Persistenza: atomicità e revisioni, idempotenza JSONL, timestamp e diagnostica corruzione, statistiche esatte e backup. Migrazione solo se indispensabile e backward compatibility provata.
5. GUI: applicare solo risposta pertinente; grafico coerente con dati raw/aggregati, layout già approvato Atlas Clean + Min–Max + Dual Scale. Implementare CSS responsiva senza alterare tablet/desktop funzionanti. Non usare immagini finte in sostituzione del grafico reale. Il restyling deve essere confrontato con mockup approvati nelle conversazioni precedenti; i mockup esatti non sono negli allegati di questa sessione.
6. Screenshot: tutti gli intervalli, scelta destinazione sicura, qualità WYSIWYG e compatibilità WinMTR, validazione PNG bounded, manifest di job, stop/retry, isolamento selezione, 300/600/900/1500/3000 test controllati. Non rimuovere file già creati. Proteggere quota disco e preservare default.
7. Sicurezza: threat model locale/LAN/VPN, verifica Host/Origin/sessione/CSRF/ACL/junction/CORS/CSV; limiti richieste e risorse, verifica credenziali e dipendenze. Ripetere audit senza regressioni e con HTTPS-only.
8. Prestazioni: benchmark prima/dopo in equivalenti condizioni. Raccogliere CPU processo, working set/private bytes, heap alloc/inuse, goroutine, handle, code, delay e drop, rate effettivo, disco, API p50/p95/p99, screenshot e fluidità. Non ridurre campionamento né qualità. Burn-in reale 24/48/72 h sulla VPS e Windows, family IPv4/IPv6/mixed, comparare ping/tracert con ICMP native.
9. Test completi: suite ordinaria e diagnostica, race, vet Windows e Linux, test Windows reali, test browser viewport 320–3840, touch/keyboard/zoom, recupero disconnessione, cambio rete/orientamento, storage pieno e crash, aggiornamento su copia data. Autostart 5 min poi ICMP e dopo 120 s WinMTR se abilitato; singola istanza, niente Native Service, niente Electron/UPX/console.
10. Compilare e confezionare soltanto dopo autorizzazione. Un'unica v1.0.0 Stable Portable Windows x64, build ID/data e changelog; EXE_ONLY + SOURCE realmente coerenti, SHA256 nuovi, preservazione originali, test di regressione, release gate, istruzioni upgrade/rollback. Non dichiarare rollback senza perdita se formati incompatibili.

## 8. Matrice di tracciabilità e release gate
| Gate | Requisiti / ID / test | Stato attuale |
|---|---|---|
| 1 Provenienza | A01–03; identità EXE, integrità, non riproduzione completa | PARZIALE |
| 2 Accuratezza | MTR-01/02/04/06, ICMP-01/02/03, D01/02/04, W01 | FAIL |
| 3 Scheduler/concorrenza | MTR-03/05/07, D03/05, G02, W03 | FAIL |
| 4 Dati/eventi | DATA-01–04, GUI-01, D06/D09, W06 | FAIL |
| 5 Screenshot/export | PNG-01–03, D07/08, W04 | FAIL |
| 6 GUI/browser | GUI-01/02, RESP-01, J02, B01, W05 | FAIL/BLOCKED |
| 7 Prestazioni/stabilità | PERF-01, W03/W04/W06 | NOT TESTED per baseline reale |
| 8 Sicurezza | SEC-01–06, S01, G01/G04 | PARZIALE; non superato |
| 9 HTTPS/TLS/accessi | W02; test server inclusi | PARZIALE |
| 10 Portable/dati | W06, DATA-01/02 | FAIL/BLOCKED |
| 11 Build/packaging | A01–03, prodotto non ricompilato per vincolo Fase 1 | PARZIALE |
| 12 Regressione/documentazione | G01–06, J01/J02, D01–09 | FAIL |

## 9. Procedura di validazione reale per la seconda fase
Su Windows isolato, duplicare cartella portable e data (a programma fermo per consistenza) prima di ogni test, registrare hash e impostazioni; non alterare l'installazione di produzione. Avviare dataset sintetici controllati, 4 destinazioni IPv6, IPv4 e misto, riprodurre hop 6/30, target irraggiungibile, throttling e variazione route. Log timestamp per sessione, hop, tipo risposta, inviati/ricevuti. Confrontare RTT ICMP con ping nativo senza assumere identità al singolo campione. Salvare 2/4/8, ricaricare, riavviare, avvia tutti, stop singoli, cambio limite, rimuovere e riaggiungere. Registrare tutte le metriche diagnostiche a intervalli costanti. Acquisire screenshot con manifest target/range/hash. Test storage fault su copia e verifica record unici. Ripetere in browser reali e rotazione, conservando layout e funzioni. Eseguire sessioni 24/48/72 ore effettive e valutare assenza di crescita anomala, contatori coerenti, scheduler operativo e nessuna perdita dati. Non usare il solo stato RUNNING come prova.

## 10. Valutazione tecnica (provvisoria, non certificazione)
Voti prudenziali solo ove esistono evidenze; N/V=non valutabile con i test disponibili. Non sono confronti prima/dopo né punteggi ufficiali.
| Area | Voto / stato e motivazione |
|---|---|
| Codice sorgente / architettura | 6,5 / 7: componenti e suite presenti, difetti confermati di interpretazione e persistenza; revisione non esaustiva |
| Eseguibile / portable | 8 per integrità/PE; N/V per runtime Windows |
| Stabilità generale | N/V: nessun burn-in indipendente |
| ICMP IPv4 / IPv6 | N/V runtime; screenshot IPv6 mostrano attività, precisione da validare |
| WinMTR IPv4 / IPv6 | 5/10 logica condivisa; 4/10 per caso IPv6 riprodotto, runtime reale non validato |
| Monitoraggio simultaneo | 4/10: setting forzato e sessioni non isolate |
| Scheduler / concorrenza | 6/10 provvisorio: test Go passano, limite e stale session da correggere |
| Accuratezza / statistiche | 5,5/10: final hop e precisione storico, dati reali mancanti |
| Continuità storico / persistenza | 5/10: duplicazione riprodotta e rischi commit |
| Eventi | N/V: nessuna verifica completa |
| Screenshot singoli / multipli | 6/10 / 5/10: PNG incompleto accettato e range limitati |
| Prestazioni / CPU / RAM / risorse / scalabilità | N/V: benchmark Windows e sessioni reali assenti |
| Backend / API | 6,5/10: test inclusi pass, ma bug nel comportamento e persistenza |
| Frontend | 6/10: race asincrona riprodotta, molte correzioni CSS stratificate |
| Desktop / smartphone portrait / landscape / tablet portrait / landscape | N/V per validazione fisica, screenshot desktop utili ma insufficienti |
| Adattabilità universale / Android / iOS / iPadOS / browser / accessibilità | N/V: non dimostrate in questa sessione |
| Sicurezza codice/API | 6/10 provvisorio: misure concrete, PNG/risorse e trust da approfondire |
| Dipendenze / HTTPS/TLS | 6,5/10 / 7/10 statico; aggiornamento sicurezza proposto, test reali necessari |
| Protezione dati / errori / recupero crash | 5/10 / 5,5/10 / N/V: retry duplicante, errori e atomicità da verificare |
| Autostart / compatibilità dati | N/V: test su Windows/copia data indispensabili |
| Packaging | 9/10 integrità; provenienza binaria completa, firma e pulizia residui non certificate |
| Affidabilità complessiva | **6/10 provvisorio**, valutazione qualitativa dei componenti verificati, non media matematica; non promuovere a VALIDATA |

**Recap:** 9 difetti/requisiti mancanti riprodotti, ulteriori rischi statici separati, 991 file inventariati, 989 hash confermati, test ordinari Go e JS verdi ma nuovi test mirati rossi. Nessuna build prodotta. I gate essenziali rimangono non superati. L'audit è parziale rispetto al mandato di analisi riga per riga e a tutti i test richiesti: completare la copertura mancante prima della promozione definitiva.

## Fonti ufficiali consultate
- Go release history, Go 1.27.4: https://go.dev/doc/devel/release#go1.27.4
- Hash ufficiali: https://go.dev/dl/
- GO-2026-6859 / CVE-2026-97054: https://pkg.go.dev/vuln/GO-2026-6859
- Go vulnerability database: https://go.dev/doc/security/vuln/database
- Microsoft Icmp6SendEcho2: https://learn.microsoft.com/en-us/windows/win32/api/icmpapi/nf-icmpapi-icmp6sendecho2
- Microsoft Icmp6ParseReplies: https://learn.microsoft.com/en-us/windows/win32/api/icmpapi/nf-icmpapi-icmp6parsereplies
- Microsoft ICMP_ECHO_REPLY: https://learn.microsoft.com/en-us/windows/win32/api/ipexport/ns-ipexport-icmp_echo_reply

Fine della Fase 1 documentata. Nessuna autorizzazione alla Fase 2 è presunta.
