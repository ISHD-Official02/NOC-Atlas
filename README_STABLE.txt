NOTA 13/12/2026 — RTT NATIVE / ROUTE CLEAN: candidata Windows x64, compilata e verificata in laboratorio. Leggere docs/qa/RTT_Native_Route_Clean_2026-12-13/REPORT.md e CHANGELOG.md. Conservare la RTT Native originale e una copia completa dei dati. Arrestare il programma, estrarre in una cartella nuova, verificare gli hash prima di copiare data. Non sovrascrivere la build originale. Testare Windows e browser/dispositivi reali prima dell’adozione. Le note sottostanti sono storiche.

NOTA 30/11/2026 — R10: consultare BUILD_INFO.txt, CHANGELOG_R10_2026-11-30.md e docs/qa/Responsive_Capture_r10_2026-11-30/REPORT_R10.md. Le indicazioni R9 seguenti sono storiche.
NOTA 30/11/2026 — R9: il testo seguente e storico. Per la candidata corrente consultare BUILD_INFO.txt, CHANGELOG_R9_2026-11-30.md, LEGGIMI_R9_SCREENSHOT_RTT.txt e i report QA r9. Nel pacchetto EXE_ONLY tali documenti sono in docs/release, docs/guide e docs/qa.

NOC ATLAS v1.0.0 STABLE - SECURITY TOOLCHAIN REFRESH 2026-10-23
=================================================================
STATO DEL PACCHETTO: CANDIDATA DI TEST (non convalidata su Windows nativo).
Versione applicativa invariata: 1.0.0-stable / v1.0.0 Stable.
Compiler reale: Go 1.27.3 linux/amd64, target Windows/amd64, CGO_ENABLED=0.
Go ufficiale SHA-256 (linux/amd64): 65efbc80fdc1fa2cd2631cad5b481777a68e8725f34e89f50fc6ac714e379b40
GUI NOCAtlas.exe SHA-256: 40e3b7c671c7ad4e99a537f3b2314a2cd9717e67d1c74993dcda3c2b31b3756c
DEBUG NOCAtlas_DEBUG.exe SHA-256: 02651adda300e1d2a3bb0d4cea7fc8ec4c90560e55f185c6991a924347d4ecc4 (solo Source)
Build: go build -buildvcs=false -trimpath -ldflags="-H=windowsgui" -o NOCAtlas.exe .
DEBUG: go build -buildvcs=false -trimpath -o NOCAtlas_DEBUG.exe .
Entrambe le build sono risultate identiche in due compilazioni indipendenti.
Nessuna modifica ai file Go applicativi, alla UI HTML/CSS/JS, ai launcher operativi,
ai motori ICMP/WinMTR o ai dati e percorsi di produzione.
Adattati SOLTANTO i riferimenti operativi del compilatore in build script, CI e check script,
oltre alla documentazione tecnica di questo refresh. go.mod rimane go 1.27.1 come requisito minimo
del codice; la build di sicurezza richiede esplicitamente Go 1.27.3 tramite script/CI.
Il codice non include Windows Native Service. Modalita Portable soltanto.
Non sono stati aggiunti CSV, target preconfigurati, servizi o strumenti di telemetria.
Sicurezza libreria standard: correttivi Go 1.27.2/1.27.3 integrati nella compilazione;
vulnerabilita applicative indipendenti non possono essere dichiarate tutte risolte.
Validazioni: Go vet/test/race (Linux), Go vet cross-Windows, regressioni JS;
Windows 10, ICMP nativo, LAN, Tailscale, Android e burn-in 72 ore da testare realmente.
AVVERTENZA: NON sovrascrivere i dati esistenti. Testare in cartella isolata;
conservare sempre EXE + Source originali del 25/09/2026 per il rollback.
LICENZA: NOC Atlas adotta la GNU GPL versione 3 (GPL-3.0-only);
i componenti di terze parti conservano le rispettive licenze (THIRD_PARTY_LICENSES.txt).
Le sezioni riportate dopo questo avviso descrivono il percorso storico fino al 25/09/2026
e possono contenere hash/versioni riferiti a release precedenti, non al binario corrente.
=================================================================

DOCUMENTAZIONE STORICA CONSERVATA (FINO AL 25/09/2026)

NOC Atlas v1.0.0 Stable
=======================

Prima release stabile di NOC Atlas per Windows x64.
Base tecnica: linea NOC Material Pro Network Suite v10.0.95, sottoposta a un audit
completo di stabilizzazione prima del passaggio a NOC Atlas v1.0.0.

Punti principali della Stable
-----------------------------
- Packet Loss RAW basato soltanto su ICMP realmente tentati.
- DNS error, CANCELLED, UNSUPPORTED, errori locali ICMP/ICMPv6 e scheduler no-sample
  non vengono trasformati in packet loss remoto.
- I timeout ICMP reali restano correttamente conteggiati come perdita.
- WinMTR usa la stessa classificazione anti-fake-loss.
- Downtime runtime e storico sono sample-based: pause, DNS, backpressure e no-sample
  non fanno crescere artificialmente il tempo di indisponibilita.
- Storico 24h/7d/30d con aggregazione temporale e downsampling adattivo.
- Test sintetico permanente su circa 30 giorni / oltre 86.000 campioni.
- Preservati i fix Android cross-browser, portrait/landscape, full-width e Y-axis gutter.
- Hardening di persistenza, salvataggio, token/sessioni e concorrenza scheduler/WinMTR.
- Stop globale e stop dell'ultimo target invalidano ora la generazione scheduler corrente:
  un risultato ICMP tardivo non puo piu cambiare PAUSED in WARNING ne aggiungere storico post-stop.

Avvio
-----
- AVVIA_LOCALE.cmd: accesso soltanto dal PC locale.
- AVVIA_LAN_PRODUZIONE.cmd: accesso LAN per PC/smartphone/tablet con autenticazione.
- NOCAtlas.exe: eseguibile Windows x64 di produzione.

Compatibilita upgrade
----------------------
La directory dati legacy "NOCMaterialProSuite" e l'identificatore interno del modulo Go
"nocmaterialpro.local/suite" restano intenzionalmente invariati nella v1 per evitare
perdita dello storico/configurazione e rotture degli import sorgenti. Non sono branding visibile.

Per il dettaglio dei test vedere docs\release\STABLE_RELEASE_VERIFICATION.txt.

Chiusura scroll Android unificata - 13/09/2026
-----------------------------------------------
La versione applicazione resta esattamente v1.0.0 / 1.0.0-stable. La build
Screenshot Local Save + CSV-Clean First Run rimane la base. Dal 14/09/2026 il
pulsante Screenshot conserva una sola copia automatica in data/exports/screenshots
nella cartella dati del programma; non avvia piu un secondo download del browser.
Restano confermati zero CSV inclusi o generati al primo avvio.

Sono stati reinseriti i layer Android v1096/v1097 omessi dalla precedente
fusione: Chrome, Chrome Beta, Microsoft Edge, Firefox e Samsung Internet usano
ora lo stesso percorso di scroll orizzontale nativo a un dito. Il workspace
principale e le tabelle larghe, compresa WinMTR, mantengono scrollport distinti.
Non e stato aggiunto alcun trascinamento JavaScript e non sono stati modificati
backend, ICMP, Packet Loss RAW, scheduler, WinMTR engine, HTTPS/Tailscale,
autenticazione, storico o persistenza.

Per i dettagli vedere docs\qa\ANDROID_UNIFIED_HORIZONTAL_SCROLL_QA_CLOSURE_2026-09-13.txt.

Manutenzione Stable 07/09/2026
------------------------------
La versione applicazione resta esattamente 1.0.0-stable. La procedura LAN di prima
configurazione e stata irrobustita per evitare reinterpretazioni della Password Admin da
parte di cmd.exe. Sono stati completati i file di repository/licenza e i third-party notices.

La micro-correzione runtime del 07/09/2026 modifica esclusivamente i confini di Stop del
Central Paced Scheduler: StopLatency() e lo stop dell'ultimo monitor incrementano la
schedulerGeneration per invalidare ping gia in-flight. Un risultato tardivo viene quindi
scartato come stale/no-sample senza modificare stato PAUSED, history, Packet Loss RAW o downtime.

Gli eseguibili inclusi sono stati realmente ricompilati dalla sorgente corretta con la stessa
toolchain della Stable originale, Go 1.23.2, per evitare di mescolare la fix runtime con un
cambio di compilatore. Il target per una futura validazione/refresh toolchain resta Go 1.27.1.

Manutenzione Stable 08/09/2026
------------------------------
Versione invariata: 1.0.0-stable. Gli export CSV sono stati uniformati contro
spreadsheet formula injection; il CSV del grafico usa ora encoding/csv per un escaping
corretto. La CI GitHub usa commit SHA immutabili per le Actions ufficiali.
AVVIA_LAN_PRODUZIONE.cmd e stato ripristinato byte-per-byte alla variante Stable del 07/09
nota come funzionante su Windows; non contiene piu il layer di validazione IPv4 aggiunto l'08/09.
La gestione firewall separata resta resa piu selettiva.
La pagina diagnostica /connect non bypassa piu il confine LAN: resta disponibile senza token
solo a localhost, LAN privata o VPN privata; un client con IP pubblico riceve HTTP 403.
I test /connect, CSV e Stop Generation Safety sono stati ripetuti 100 volte con esito PASS.
I binari inclusi sono stati ricompilati dalla sorgente aggiornata.
Gli ID dei nuovi Monitor e target WinMTR sono ora di proprieta del server: un ID inviato
dal client durante CREATE viene ignorato, le collisioni vengono rifiutate senza sovrascritture
e UPDATE richiede un ID esistente. Il token di avvio non e piu una credenziale API generica: viene usato solo una volta per creare la sessione HttpOnly; le normali API usano la sessione autenticata.
La Final Closure successiva elimina il token in query anche dagli export/download, che usano
fetch + Blob; il backend rifiuta ?token= su tutte le API. Regression test dedicati: PASS.

Final Closure / refresh Go 1.27.1 - 08/09/2026
------------------------------------------------
Versione applicazione invariata: 1.0.0-stable. La toolchain effettiva dei binari correnti e
Go 1.27.1 linux/amd64, con go.mod aggiornato a go 1.27.1 e CGO disabilitato per Windows x64.
Il pacchetto ufficiale Go utilizzato e stato verificato tramite SHA-256 prima dell'estrazione.

La Final Closure completa il lifecycle ID Monitor/WinMTR (CREATE/UPDATE/DUPLICATE/import),
impedisce overwrite/collisioni stale e mantiene compatibilita con gli ID persistiti. Il rate
limiter non e piu aggirabile con path arbitrari e mantiene cardinalita bounded. Il token non
viene piu accettato nelle query API/export; i download autenticati usano fetch + Blob. Il token di bootstrap viene passato esclusivamente nel fragment #token= (mai nella query HTTP), viene scambiato una sola volta con una sessione HttpOnly SameSite=Lax e non viene accettato come bearer sulle normali API. Il Service Worker usa una allowlist statica e non memorizza URL con query.

Go 1.27.1 ha inoltre fatto emergere e correggere due usi di format string dinamiche nei log e
una flakiness di cleanup in un test di import. gofmt, go vet, test, race detector, 10 cicli
shuffled, stress Final Closure count=100 e regressioni JavaScript risultano PASS. Due rebuild
Windows indipendenti sono byte-per-byte identici.

NOCAtlas.exe SHA-256: 74f99ba51d946b4f6747d6b8850ca2a9b5d6971115c2ee7d57aeb877b4980d1b
NOCAtlas_DEBUG.exe SHA-256: 54531dd7118362d9437251e2adcd5ff2bbd8997ccf02e34a3794f6ccbbd7e044
Launcher LAN corrente verificato SHA-256: 35156ab2088fb8f8bdb88b541d507cd65695ffdddc908df5f562a651ae6fa4da

Per i dettagli vedere docs\release\FINAL_CLOSURE_AUDIT_2026-09-08.txt.


Security & Determinism Closure - 08/09/2026
------------------------------------------------
Versione applicazione invariata: 1.0.0-stable. Il bootstrap locale usa ora esclusivamente
#token=<segreto> nel fragment URL: il fragment non viene inviato nella richiesta HTTP. Il segreto
e monouso, puo creare una sola sessione HttpOnly e non autentica API/export come bearer. Il
Service Worker memorizza soltanto una allowlist esplicita di asset statici e rifiuta richieste
con query o path arbitrari. L'import Monitor e deterministico anche in presenza di duplicati
espliciti dello stesso host: 0 match=CREATE, 1 match=UPDATE, 2+ match=SKIP con errore ambiguo,
senza scegliere casualmente una entry della mappa. BUILD_WINDOWS_X64.cmd include anche il test
regressivo auth transport. Go 1.27.1 vet/test/race/shuffle/stress e smoke HTTP risultano PASS.

NOCAtlas.exe SHA-256: 74f99ba51d946b4f6747d6b8850ca2a9b5d6971115c2ee7d57aeb877b4980d1b
NOCAtlas_DEBUG.exe SHA-256: 54531dd7118362d9437251e2adcd5ff2bbd8997ccf02e34a3794f6ccbbd7e044
Launcher LAN corrente verificato SHA-256: 35156ab2088fb8f8bdb88b541d507cd65695ffdddc908df5f562a651ae6fa4da


CSRF & Session Closure - 10/09/2026
------------------------------------
Versione applicazione invariata: 1.0.0-stable.

- Le richieste browser mutative POST/PUT/PATCH/DELETE verso /api/ sono protette da un confine
  same-origin esplicito: Origin deve corrispondere esattamente a schema + host + porta di NOC Atlas.
- Sec-Fetch-Site same-site/cross-site viene rifiutato sui metodi mutativi; Origin null/malformato e
  Referer cross-origin vengono rifiutati. I client nativi/locali senza metadata browser restano compatibili.
- La policy metodi HTTP e ora centralizzata: endpoint di scrittura POST-only, endpoint ibridi
  settings/view-state/history-retention GET+POST, tutti gli altri endpoint API GET-only.
- Una modifica a password, access mode, bind, porta, require-auth o timeout sessione invalida tutte
  le sessioni precedenti e ruota la sessione admin corrente su un nuovo token casuale HttpOnly.
- Il launcher LAN resta byte-per-byte quello known-good gia verificato su Windows.
- La build GUI pubblica e stata riallineata alla policy AV-friendly NON-STRIPPED: nessun -s/-w,
  nessun packer/UPX/offuscamento; resta soltanto -H=windowsgui per il subsystem GUI.
- CI Linux/Windows mantiene Go 1.27.1 e aggiunge govulncheck v1.8.0 pinnato.
- gofmt, go vet, go test, race, shuffle e stress dedicati CSRF/session/method policy: PASS.

NOCAtlas.exe SHA-256: 13c7722c4febf912aa15b23eb227406a01001dea82891ecfd7b49203d8d7819d
NOCAtlas_DEBUG.exe SHA-256: 2c6a0daa5f1877b59b962637e8f55916a777386cfa83ee4c85823e1cf2fe729b
Launcher LAN corrente verificato SHA-256: 35156ab2088fb8f8bdb88b541d507cd65695ffdddc908df5f562a651ae6fa4da

PRECEDENTE CLOSURE - HTTP + HTTPS + Tailscale Dual Transport - 10/09/2026 (STORICO, SUPERATO)
-------------------------------------------------------------
- versione runtime invariata: 1.0.0-stable;
- HTTP preservato integralmente e HTTPS nativo opzionale aggiunto in parallelo (default 55281);
- certificato locale ECDSA self-signed automatico oppure coppia cert/key personalizzata;
- Tailscale Serve supportato tramite reverse proxy localhost senza incorporare Tailscale o chiavi nella release;
- X-Forwarded-Proto/Host/For accettati esclusivamente da peer loopback;
- CSRF same-origin usa schema/host esterni quando TLS e terminato dal proxy trusted;
- cookie separati: noc_session per HTTP, noc_session_secure + Secure per HTTPS;
- local-only continua a rifiutare client remoti inoltrati da localhost;
- gofmt/vet/test + regressioni JS + smoke HTTP/HTTPS + proxy simulation: PASS;
- doppio rebuild Windows x64 byte-per-byte identico;
- NOCAtlas.exe SHA-256: 6e7e305c90b71c4b02576c1ead11042ac40558d18fdfcfd34dc15b5118e61099;
- NOCAtlas_DEBUG.exe SHA-256: 49c9e0c59759e8271fb3dbc02d9bc9a213a6c6884b1f564bf4874478d7268d61.

Vedere HTTPS_TAILSCALE_DUAL_TRANSPORT_QA_CLOSURE_2026-09-10.txt.

HTTPS-First Default Transport Closure - 10/09/2026
--------------------------------------------------
La configurazione predefinita della Stable e ora Solo HTTPS (55281). HTTP non e esposto in LAN/VPN
finche l'utente non seleziona manualmente HTTP + HTTPS oppure Solo HTTP. In Solo HTTPS resta unicamente
un backend loopback 127.0.0.1:55280 per Tailscale Serve/recovery. E presente anche un single-instance
guard per impedire avvii duplicati. Versione applicazione invariata: 1.0.0-stable.
NOCAtlas.exe SHA-256 finale: 6e7e305c90b71c4b02576c1ead11042ac40558d18fdfcfd34dc15b5118e61099

HTTPS-ONLY DEFINITIVO - 11/09/2026
----------------------------------
Stato corrente prevalente: solo HTTPS nativo. Nessun listener HTTP locale/LAN/VPN viene
avviato e nessun fallback plaintext e disponibile. Le vecchie sezioni HTTP/dual transport
restano esclusivamente come cronologia tecnica e sono da considerarsi superate.
LAN/VPN/Tailscale usano l'HTTPS nativo. Nessun CSV di destinazioni predefinito e incluso.
Versione invariata: 1.0.0-stable.

BUILD HTTPS-ONLY FINALE - 11/09/2026
------------------------------------
NOCAtlas.exe SHA-256: 69d3ce00bbc63fc3e4459cc4b6fc934feeaee00490ff2e6b4e6f1149809a0f23
NOCAtlas_DEBUG.exe SHA-256: 3bff9bb6dc867ac54464a527a5ba5e3bf2128d085512327433309683565bbe8e
Vedere docs\security\HTTPS_ONLY_TRANSPORT_QA_CLOSURE_2026-09-11.txt.


HTTPS-ONLY UI + PRIMO AVVIO PULITO - 11/09/2026 (STATO CORRENTE)
=================================================================
- Nel menu Protocollo dashboard rimane una sola voce: Solo HTTPS - predefinito.
- Le voci HTTP + HTTPS e Solo HTTP legacy/compatibilita non sono presenti nella UI attiva.
- La cache Service Worker usa un nuovo namespace, cosi il browser sostituisce la vecchia UI dopo l'aggiornamento.
- Una installazione/cartella dati nuova parte con 0 destinazioni Monitor e 0 target WinMTR.
- La struttura runtime data resta completa: settings.json, events.json, monitors.json, mtr_targets.json e le cartelle exports/screenshots, history, reports, logs, backup e settings vengono mantenute/ricreate.
- monitors.json e mtr_targets.json partono come array vuoti []; non vengono rimossi i file/cartelle necessari a screenshot, export, storico e runtime.
- Nessun CSV di destinazioni e incluso nel pacchetto e nessun CSV viene generato al primo avvio.
- L'utente finale aggiunge/importa manualmente le proprie destinazioni.
- Screenshot, monitoraggio, WinMTR, storico, grafici, LAN/VPN/Tailscale e autenticazione non sono stati rimossi o degradati.
- Versione applicazione invariata: 1.0.0-stable.
- QA: docs\security\HTTPS_ONLY_CLEAN_FIRST_RUN_QA_CLOSURE_2026-09-11.txt


FINAL TEST CANDIDATE 1 - PACKAGING CONSISTENCY CLOSURE - 12/09/2026
===================================================================
Questa e la prima candidata finale destinata ai test nativi dell'utente.
Il numero versione resta invariato: v1.0.0 / 1.0.0-stable.

Nessun file di produzione Go/JavaScript/HTML/CSS e stato modificato in questa
closure. Sono stati riallineati esclusivamente i binari inclusi nel Source,
la documentazione corrente e i manifesti SHA-256. L'eseguibile GUI presente
nel Source e nell'EXE_ONLY coincide byte-per-byte con due build indipendenti
del sorgente incluso.

NOCAtlas.exe SHA-256:
d5108eaa5affca96dd5fabfe880b00f3ba22dcdef05aba7a07da44426f16fe71

NOCAtlas_DEBUG.exe SHA-256 (solo Source):
70157e6075f00e1ff8c00f85a2e2e8c50aad08a860bdd949638557be10aa3744

Restano confermati: HTTPS-only, nessuna destinazione/CSV predefinita, Monitor
e WinMTR vuoti al primo avvio, screenshot/export, storico 24h/7d/30d,
Android, autenticazione e accesso LAN/VPN/Tailscale.

Dettagli: docs\qa\FINAL_TEST_CANDIDATE_1_QA_CLOSURE_2026-09-12.txt


SCREENSHOT LOCALE E PRIMO AVVIO SENZA CSV - 12/09/2026
=======================================================
Nota storica: la chiusura del 12/09 prevedeva due copie. Questo comportamento e
stato superato dalla correzione del 14/09/2026 richiesta per la Stable. Oggi il
pulsante Screenshot salva automaticamente una sola copia:
- data/exports/screenshots/<nome-generato>.png nella cartella dati del programma.

Non viene piu avviato un download automatico sul browser Windows/Android.

Su una nuova installazione il programma parte con 0 destinazioni Monitor, 0 target
WinMTR e 0 file CSV. Non e incluso alcun CSV predefinito. Le funzioni di import ed
export CSV restano disponibili, ma producono o acquisiscono dati soltanto quando
sei tu ad avviarle esplicitamente.

Dettagli: docs\qa\SCREENSHOT_LOCAL_SAVE_AND_CSV_CLEAN_FIRST_RUN_QA_CLOSURE_2026-09-12.txt

SCROLL LATERALE INTERA AREA CENTRALE ANDROID - 13/09/2026
=========================================================
Su Android l'intera area centrale usa lo scroll nativo del documento e dispone
di una larghezza reale superiore al viewport sia in portrait sia in landscape.
Il trascinamento laterale a un dito non dipende piu dalla classificazione
temporanea smartphone/tablet. La barra inferiore resta fissa e le tabelle larghe,
compresa WinMTR, mantengono il proprio scroll orizzontale indipendente.

La modifica e esclusivamente frontend Android. Monitoraggio ICMP, Packet Loss,
WinMTR, grafici/storico, screenshot, CSV manuali, autenticazione, HTTPS,
LAN/VPN/Tailscale e interfaccia desktop restano invariati.

Dettagli: docs\qa\ANDROID_DOCUMENT_HORIZONTAL_SCROLL_QA_CLOSURE_2026-09-13.txt

CONTINUITA GRAFICO + SCREENSHOT SOLO CARTELLA PROGRAMMA - 14/09/2026
===================================================================
- Versione invariata: v1.0.0 / 1.0.0-stable.
- Aggiunto watchdog di continuita del Central Paced Scheduler: se ENGINE RUNNING
  resta senza scheduler o senza avanzamento oltre la soglia prevista, vengono
  ripianificati soltanto i gate runtime degli stessi target attivi.
- Nessun reset di destinazioni, contatori, soglie o storico.
- Gli intervalli storici gia mancanti non vengono inventati/interpolati.
- Il pulsante Screenshot salva automaticamente una sola copia in
  data/exports/screenshots; nessun secondo download automatico del browser.
- Cache frontend aggiornata a continuity-screenshot-r8.
- Dettagli: docs\qa\GRAPH_CONTINUITY_AND_PROGRAM_ONLY_SCREENSHOT_QA_CLOSURE_2026-09-14.txt
- NOCAtlas.exe SHA-256: f8b131a10496e2f05e7ca13f5a560b39fbd42a3be8df61db80c9a263cf452a12
