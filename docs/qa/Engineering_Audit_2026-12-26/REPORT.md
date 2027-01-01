# NOC Atlas v1.0.0 Stable Portable Windows x64 — Rapporto ingegneristico

**Audit, correzioni e build del 26/12/2026** · Baseline: RTT Native / Route Clean (13/12/2026) · Toolchain: Go 1.27.5 · Versione applicativa invariata: `1.0.0-stable`

## 1. Sintesi

**Stato: BUILD CANDIDATA.** Codice, archivi e hash sono verificati, ma `NOCAtlas.exe` non è mai stato eseguito su Windows: l'ambiente di lavoro è Linux. I motori ICMP e WinMTR nativi, Windows Defender/SmartScreen, il tuo tablet e il tuo telefono restano da provare.

- **Problemi corretti nel SOURCE:** 34 bug e 5 vulnerabilità. Quelli sulle API native di Windows sono indicati come «corretti con limitazioni», perché la prova finale richiede Windows.
- **Dati a rischio nell'originale:** un arresto nel momento sbagliato poteva azzerare l'elenco delle destinazioni; una riga di storico incompleta fermava per sempre la registrazione di quella destinazione.
- **Misure falsate nell'originale:** le risposte «destinazione irraggiungibile» non entravano nel Packet Loss; dopo la modifica di un host, il timeout del vecchio indirizzo finiva sul nuovo.
- **Prestazioni:** con 380 destinazioni e la Panoramica aperta, la CPU del backend scende dal **91,8% al 5,0%** di un core. Con 533 destinazioni e 4 client l'originale saturava la CPU e ritardava le sonde.
- **Vincoli:** renderer Atlas Signal Master, `style.css`, font, colori e temi sono identici byte per byte.
- **Autostart 5 min / 120 s:** non esiste in nessuno dei due archivi ricevuti. Non l'ho aggiunto.

### Da sapere prima di usarla

1. **La ritenzione dello storico ora funziona.** Nell'originale, su Windows, la pulizia oltre i giorni impostati non poteva riuscire. Al primo passaggio (circa 10 minuti dopo l'avvio) i campioni scaduti vengono **spostati** in `data/history/archive`, non cancellati. Dai passaggi successivi i campioni scaduti vengono eliminati, come previsto dall'impostazione.
2. **Il Packet Loss di alcune destinazioni può salire.** Non è un peggioramento della rete: gli errori ICMP remoti prima venivano nascosti.
3. Usa una cartella nuova e conserva la build del 13/12 con una copia di `data`. Il ritorno alla vecchia versione con gli stessi dati è stato provato.

## 2. Che cosa è stato provato, e dove

| Livello | Significato | Ambiente |
|---|---|---|
| A | Test deterministici e automatici | Linux x64, 2 core, Go 1.27.5 |
| B | Programma completo in esecuzione, ping sintetico, GUI in Google Chrome | Linux x64, loopback e IP privato di laboratorio |
| C | Windows reale, rete reale, dispositivi reali | **Non disponibile: nessuna prova eseguita** |

Il ping sintetico sostituisce solo la chiamata ICMP; scheduler, contatori, storico, API e GUI sono quelli della build. Niente è stato eseguito sul tuo PC.

## 3. Inventario

| Archivio ricevuto | File | Dimensione | SHA-256 ZIP |
|---|---|---|---|
| SOURCE | 1291 | 67,4 MB | `6e9ff76afc7fec68d6db0fa1bf0702d73ed93d7d3be70717a904a067ccad771e` |
| EXE_ONLY | 208 | 24,0 MB | `3bada07fb5404a670220254e5da312e5008772bd379481eead9d5cca9615c7fa` |

- SOURCE: 79 file Go, 22 JavaScript, 2 CSS, 2 HTML, 21 CMD, 37 Python, 666 TXT, 218 Markdown, 79 PNG, 2 EXE, altri log e dati di prova.
- EXE_ONLY: 1 EXE, 9 CMD, 48 TXT, 31 Markdown, 31 PNG, evidenze e licenze. Cartella `data` vuota.
- Tutti gli hash dei due manifest corrispondono. Il SOURCE originale, ricompilato con Go 1.27.4, produce **esattamente** l'EXE ricevuto: i due archivi sono coerenti.
- Dimensione attuale: 16.923 righe Go di programma, 6.706 di test, 7.042 `app.js`, 14.407 `style.css`.

**Copertura della lettura.** Codice Go: esaminato in ogni file, con attenzione maggiore a motori, storico, scheduler e sicurezza. `app.js`: letti API, sessione, dispositivi, screenshot, service worker; il resto controllato con ricerche mirate, sintassi, test e uso reale in Chrome. `style.css`: analizzato per struttura e breakpoint, non riga per riga. Script CMD: letti, non eseguiti.

## 4. Architettura

`Browser (HTML/CSS/JS incorporati)` → `HTTPS TLS 1.2+` → `router` (rete privata, origine, sessione, ruolo, limiti) → `AppState` (scheduler centrale, coda, semaforo, contatori) → `ICMP nativo Windows (iphlpapi)` → `storico JSONL append-only`, configurazione JSON con backup. Un solo processo, nessun modulo Go esterno, nessun servizio HTTP.

## 5. Registro dei bug

Ogni riga indicata come **riprodotta** ha un test che falliva sul codice originale e passa su quello nuovo. Stati: **CV** corretto e verificato · **CL** corretto con limitazioni · **R** residuo.

### P0 — critici

| ID | Problema nell'originale | Causa e correzione | Prova | Stato |
|---|---|---|---|---|
| BUG-01 | Un arresto tra due rinomine azzera l'elenco destinazioni | Sostituzione in due passi. Ora un solo passo atomico e recupero all'avvio (`history_storage.go`) | Riprodotto; `TestAudit01`, `TestAuditConfigurationSurvivesFaults` | CV |
| BUG-02 | Una riga incompleta blocca per sempre lo storico di una destinazione | La coda del file non veniva riparata. Ora `repairHistoryTail` | Riprodotto; `TestAudit02`, fuzz 19.251 esecuzioni; kill -9 nella prova prolungata | CV |
| BUG-03 | Il TTL di WinMTR può essere letto da memoria non più valida: hop attribuiti male | `uintptr` calcolato prima della chiamata. Ora la conversione è dentro la chiamata, IPv4 e IPv6 (`ping_windows.go`) | Modello: puntatore non valido in 20.000 casi su 20.000; analisi del compilatore dopo la correzione | CL: serve Windows |
| BUG-04 | Dopo il cambio di host, il timeout del vecchio indirizzo va sul nuovo | Mancava un'epoca per monitor. Ora `epoch` | Riprodotto; `TestAudit04` | CV |
| BUG-05 | «Reset grafico» lascia contatori incoerenti fra loro | Azzeramento parziale. Ora completo | Riprodotto; `TestAudit05` | CV |

### P1 — alti

| ID | Problema nell'originale | Causa e correzione | Prova | Stato |
|---|---|---|---|---|
| BUG-06 | Errori ICMP remoti (11004, 11005, 11012, 11040…) trattati come «nessun campione»: disservizio nascosto | Classificazione IP_STATUS incompleta. Ora tabella completa (`icmp_status.go`) | Riprodotto; `TestAudit10`, `TestICMPStatusClassification` | CL: codici reali su Windows |
| BUG-07 | IP_STATUS descritti con testi Win32/Winsock | Codici mescolati. Ora separati | `TestSendFailureSeparatesIPStatusFromWin32` | CV |
| BUG-08 | La ritenzione dello storico non può riuscire su Windows | Il file era aperto durante la rinomina. Ora viene chiuso prima | Originale eseguito con le regole di condivisione di Windows simulate: rinomina rifiutata, record scaduti ancora presenti. `TestAuditCompactionWorksWithWindowsSharing` | CL: serve Windows |
| BUG-09 | Un monitor fermo rallenta WinMTR per sempre | Pressione calcolata su monitor non attivi | Riprodotto; `TestAudit07` | CV |
| BUG-10 | Eliminare 1 destinazione su 40 fa saltare un ciclo a 27 su 39 | Ripianificazione senza tolleranza | Riprodotto; `TestAudit08` | CV |
| BUG-11 | La pulizia della memoria WinMTR elimina gli eventi più recenti | Taglio dal lato sbagliato | Riprodotto; `TestAudit06` | CV |
| BUG-12 | Una ricerca DNS annullata blocca le successive per 30 s | Esito annullato messo in cache | Riprodotto; 4 test DNS | CV |
| BUG-13 | Il nuovo host eredita il Packet Loss del vecchio | Statistiche non azzerate | Riprodotto; `TestAudit23` | CV |
| BUG-14 | Il reset elimina lo storico anche se il backup fallisce | Errore ignorato. Ora il reset si ferma | Riprodotto; `TestAudit25` | CV |
| BUG-15 | CPU molto alta con la dashboard aperta | Riepiloghi ricalcolati da zero sull'intero storico a ogni richiesta | Capitolo 8 | CV |
| BUG-16 | Avvio lento, storico intero riletto e compattato | 5,36 s → 1,57 s con 380 destinazioni | Prova B | CV |
| BUG-17 | Due sessioni Windows (RDP, cambio utente) possono scrivere negli stessi dati | Blocco solo per sessione. Ora anche sulla cartella dati | `TestDataDirLock…` | CL: serve Windows |
| BUG-18 | Dopo la sospensione del PC una sonda pendente può diventare timeout | Tempo trascorso anomalo. Ora il campione viene scartato, non contato | `TestSuspendedProbeIsNotPacketLoss` | CL: sospensione reale |

### P2 — medi

| ID | Problema nell'originale | Prova | Stato |
|---|---|---|---|
| BUG-19 | Nomi tagliati a metà di un carattere accentato | Riprodotto; `TestAudit09`, fuzz 167.929 esecuzioni | CV |
| BUG-20 | Min/medio/massimo scambiati nel ping esterno | Riprodotto; `TestAudit13` | CV |
| BUG-21 | Il nuovo limite di ping simultanei non viene applicato | Riprodotto; `TestAudit18` | CV |
| BUG-22 | Un incidente di 2 ore risulta di 0 secondi | Riprodotto; `TestAudit19` | CV |
| BUG-23 | I campioni di una destinazione eliminata tornano in coda | Riprodotto; `TestAudit20` | CV |
| BUG-24 | Destinazione irraggiungibile mai conteggiata nella verifica WinMTR diretta | Riprodotto; `TestAudit21` | CV |
| BUG-25 | Eventi persi se il programma non si chiude regolarmente | `TestAuditEventsPersistBetweenSaves` | CV |
| BUG-26 | Corsa sul contatore dei ping saltati | Race detector pulito | CV |
| BUG-27 | Finestra console possibile durante ping/tracert esterni | Solo codice | CL: serve Windows |
| BUG-28 | File temporanei abbandonati | Test di storage | CV |
| BUG-29 | Le scritture lunghe risultano fallite nella GUI anche se riuscite | Test JS; timeout 20/120 s | CV |
| BUG-30 | Export JSON costruito interamente in memoria | `TestParityPBKDF2AndStreamingExport` | CV |
| BUG-31 | Pieghevole aperto (≥ 768 px): il layout telefono si sovrappone alla barra laterale | Geometria in Chrome prima/dopo; test JS | CL: dispositivo reale |
| BUG-32 | `-4`/`-6` non coerenti con la famiglia scelta nel ping esterno | Solo codice e test host | CL: serve Windows |
| BUG-33 | Una ricerca DNS condivisa falliva per tutti se la annullava uno solo | `TestDNSCancellationIsNotCachedOrShared` | CV |
| BUG-34 | `docs/release/BUILD_INFO.txt` dell'EXE_ONLY non aggiornato | Confronto documenti | CV |

### Residui, non corretti

| ID | Residuo | Motivo |
|---|---|---|
| RES-01 | Intervalli diversi tra destinazioni arrotondati al ciclo dello scheduler | Comportamento progettuale; cambiarlo altera la cadenza |
| RES-02 | Zona IPv6 (`fe80::1%12`) non supportata | Funzione nuova, da provare su Windows |
| RES-03 | Ogni ping nativo occupa un thread mentre attende | Il passaggio all'API asincrona non è verificabile qui |
| RES-04 | WinMTR limitato a 16 sessioni; 1 sonda alla volta in Large Scale con Affidabilità attiva | Limite previsto |
| RES-05 | Il grafico mostra ancora i campioni dell'host precedente dopo una modifica | Eliminarli significherebbe cancellare dati RAW |
| RES-06 | Se HTTPS fallisce dopo l'avvio, il processo resta attivo senza interfaccia | Raro; va deciso il comportamento voluto |
| RES-07 | Finestra desktop tra 768 e 1020 px: barra laterale sopra il contenuto | Già presente; richiede modifiche al CSS |
| RES-08 | `/favicon.ico` risponde 404 | Solo estetico |
| RES-09 | Alcuni testi sono in inglese (Actions, Search monitors, Average…) | Testo della GUI non toccato |

## 6. Sicurezza

**Minacce considerate:** dispositivo ostile nella LAN o nella tailnet, sito web malevolo aperto nel browser dello stesso PC, file di importazione malformato, utente in sola lettura che tenta scritture. Fuori perimetro: chi controlla già l'account Windows.

**Superficie:** un solo listener HTTPS, circa 120 rotte API, file statici incorporati, cartella `data`, ping/tracert di Windows, script CMD.

### Vulnerabilità corrette

| ID | Gravità | Dettaglio | Prima → dopo | Stato |
|---|---|---|---|---|
| SEC-01 · CWE-307 | Alta | **Forza bruta sul login.** `router.go`, `/api/auth/login`. Prerequisito: accesso LAN. 40 richieste parallele superavano tutte il limite di 5 perché la verifica era fuori dal lock. Ora verifica serializzata e ricontrollata | 40 password provate → 5, poi 429 (`TestAudit14`) | CV |
| SEC-02 · CWE-88 | Media | **Iniezione di argomenti** in ping/tracert. `reliability_v820.go`. Prerequisito: sessione admin. Un host che inizia con `-` diventava un'opzione (`-t` = ping infinito). Ora rifiutato | Accettato → rifiutato (`TestAudit12`, fuzz) | CV |
| SEC-03 · CWE-915 | Media | **Hash della password impostabile dal client.** `/api/settings`. Prerequisito: sessione admin. Aggirava la procedura di cambio password. Ora i campi inviati vengono ignorati | Accettato → ignorato (`TestAudit16`) | CV |
| SEC-04 · CWE-770 | Media | **Blocco del PC locale.** 12 client LAN esaurivano i posti e il PC che esegue il programma riceveva 503. Ora il loopback è esente | 503 → 200 (`TestAudit15`) | CV |
| SEC-05 | Alta (libreria) | **6 correzioni di sicurezza di Go 1.27.5**: CVE-2026-97053, -97044, -97050, -97049, -97048, -97047 (net/http, encoding/json, mime, mime/multipart) | Go 1.27.4 → 1.27.5. Applicabilità al programma non dimostrata caso per caso | CV |

Nessun punteggio CVSS: non sarebbe verificabile.

### Controlli dinamici sul programma in esecuzione

| Controllo | Risultato |
|---|---|
| API senza sessione / token iniziale riutilizzato | 401 / 401 |
| Scrittura da altra origine / `Origin: null` | 403 / 403 |
| GET su rotta di scrittura | 405 |
| Path traversal (4 varianti) | 404, 404, 400, 400 |
| HTTP in chiaro sulla porta HTTPS | 400, nessun contenuto servito |
| TLS 1.0 e 1.1 / 1.2 e 1.3 | Rifiutati / accettati |
| Accesso da indirizzo non LAN/VPN | 403 |
| Accesso da IP privato: anonimo / dopo login | 401 / 200 |
| Password errate consecutive | 401 × 5, poi 429 |
| Certificato locale | ECDSA 256 bit, IP corretto nel SAN, chiave privata con permessi 0600 (Linux) |
| Importazione da 80 MB | Connessione chiusa |
| HTML dentro il nome di una destinazione | Mostrato come testo, non eseguito |
| Hash o password in `/api/settings` / password nei file | Assenti / assente in chiaro |
| Cookie | Secure, HttpOnly, SameSite |
| Header | CSP, X-Frame-Options DENY, nosniff, no-referrer, nessun CORS |

**Rischi residui:** la CSP consente ancora `unsafe-inline`; non c'è un elenco di Host ammessi (il DNS rebinding è mitigato da TLS e cookie legati all'host); su Windows la chiave TLS dipende dai permessi della cartella; il token iniziale monouso è visibile per un istante nella riga di comando locale; l'EXE non è firmato, quindi SmartScreen può avvisare. Tailscale reale non provato.

**Dipendenze:** nessun modulo Go esterno; una libreria JavaScript incorporata (`qrcode-local.js`), invariata. SBOM CycloneDX in `SBOM.cdx.json`. `govulncheck`: **BLOCKED**, non installabile senza rete.

## 7. Precisione di rete

| Prova (percorso reale: coda, invio, abbinamento, contatori) | Atteso | Ottenuto |
|---|---|---|
| 10.000 sonde, 0 / 500 / 2.000 / 10.000 perse, IPv4 e IPv6 | 0 / 5 / 20 / 100% esatti | Esatti, 8 casi su 8 |
| RTT medio, risposte da 0 ms incluse | Uguale alla somma esatta | Differenza < 1e-9 ms |
| Ogni sonda ha un solo esito finale (3.600 sonde, 9 tipi di esito) | 3.600 | 3.600 |
| Errori locali, DNS e annullamenti | Mai Packet Loss | Mai Packet Loss |
| Jitter solo tra risposte consecutive | 3 campioni, media 18 ms | Esatto |
| 16 WinMTR simultanei IPv4/IPv6, 12 hop | Nessun dato scambiato | Nessuno |
| Hop silenzioso | Resta visibile, segnalato come filtrato | Sì |
| Hop intermedio con perdita, destinazione sana | Perdita solo sull'hop | Sì, end-to-end 0% |
| 533 destinazioni con avvio, stop, reset e modifiche concorrenti | Nessuna perdita inventata, nessuno slot trattenuto | Confermato, anche con race detector |
| Finestre 5 min/1/6/24 h, vecchio calcolo contro nuovo | Identiche bit per bit | 120 storici casuali, identiche |
| Grafici dalla RAM contro disco, 10 intervalli | JSON identico | Identico |

L'accuratezza dell'RTT reale dipende dalle API di Windows e resta **NON VERIFICATA**.

## 8. Prestazioni prima e dopo

Ambiente B, 24 ore di storico per destinazione. CPU: 100% = un core. Valori di laboratorio, non del tuo PC.

| Scenario | Misura | Originale | Nuova |
|---|---|---|---|
| 200 destinazioni, 1 client | CPU Panoramica / Live Monitor | 54,9% / 16,8% | **3,3% / 1,3%** |
| 380 destinazioni, 1 client | CPU Panoramica / Live Monitor | 91,8% / 28,1% | **5,0% / 2,4%** |
| 533 destinazioni, 4 client | CPU Panoramica / Live Monitor | 141,5% / 156,7% | **15,9% / 12,5%** |
| 533 destinazioni, 4 client | Campioni per destinazione nello stesso periodo | da 0 a 1 | **da 2 a 3** |
| 533 destinazioni, 4 client | Avvisi ed errori nella console del browser | 84 | **1** (favicon) |
| 380 destinazioni | RAM massima | 348 MB | **311 MB** |
| 533 destinazioni | RAM massima | 581 MB | **483 MB** |
| 380 destinazioni | Avvio | 5,36 s | **1,57 s** |
| 533 destinazioni | Chiusura | 9,60 s | **0,06 s** |
| 380 destinazioni | «Peggiori destinazioni», mediana | 2.003 ms | **110 ms** |
| 380 destinazioni | Aggiornamento completo Panoramica (benchmark) | 2.685 ms, 693 MB allocati | **57 ms, 10 MB** |

- **Senza storico** la differenza è piccola (4,6% contro 3,6%): il guadagno viene dai dati accumulati.
- **Browser:** carico simile nelle due versioni (circa 2–5% di un core), nessuna attività lunga oltre 50 ms. I blocchi venivano dalle risposte lente del backend, non dal disegno.
- **GPU, Hz, frame pacing, VRR:** NON VERIFICATI, nessuna GPU disponibile. Nessun limite di FPS introdotto.
- **Costo:** l'EXE cresce da 15,38 a 15,56 MB. Di questi, circa 27 kB vengono dal cambio di toolchain.

### Prova prolungata

14 minuti, 380 destinazioni, WinMTR attivo, una richiesta completa ogni 2,5 s, poi arresto forzato.

| Misura | Risultato |
|---|---|
| Sonde inviate | 10.657, da 28 a 29 per destinazione |
| Destinazioni con contatori incoerenti | 0 |
| RAM | Tra 284 e 346 MB, 297 MB alla fine: nessuna crescita continua |
| Thread / file aperti | Massimo 9 / 11, stabili |
| Campioni scaduti (40 file) | 500 su 500 spostati in archivio nel file controllato, nessuno rimasto |
| `kill -9` e riga incompleta nello storico | 380 destinazioni presenti, storico riparato, 0 righe illeggibili |

Non sostituisce una prova di 24–72 ore su Windows.

## 9. Regressioni e vincoli

| Vincolo | Verifica |
|---|---|
| Renderer Atlas Signal Master | Blocco `drawPrecisionChart` identico: `3b50322e121d071a201513e1c40f01395108002b15cddb1857dee8aaa37978c5` |
| Design, font, colori, temi | `style.css` identico: `0d83acc75547aaec87fdc8800f85e43272afd478bcd5f3cdac6bcf6199c4c3ad` |
| Versione, HTTPS-only, no Electron/UPX, no console | Verificati |
| Struttura EXE_ONLY | Stessi elementi nella cartella principale |
| Funzioni GUI | 38 controlli su originale e nuova: stesso esito |
| Calcoli e grafici | Identici bit per bit all'originale dove l'originale era corretto |
| Configurazione e password esistenti | Leggibili dalla nuova e dalla vecchia versione |

**Modifiche riviste durante il lavoro perché peggioravano qualcosa:** un filtro scartava campioni di monitor non registrati (sostituito); l'arrotondamento del jitter medio differiva dal comportamento approvato (annullato); la firma di una funzione rompeva un test approvato (ripristinata).

**In `app.js`** sono cambiati solo tre punti: timeout delle scritture, riconoscimento dei pieghevoli, revisione della cache.

## 10. Matrice delle 53 sezioni

| N. | Sezione | Verifica | Stato |
|---|---|---|---|
| 1 | Protocollo operativo | Registri nei capitoli 5 e 6 | PASS |
| 2 | Conservazione baseline | Originali in sola lettura, hash verificati | PASS |
| 3 | Baseline funzionale, prestazionale, sicurezza | Stesse prove eseguite sull'originale | PASS |
| 4 | Go 1.27.5 | Hash uguali a quelli di go.dev; build con 1.27.5 | PASS |
| 5 | Audit SOURCE | Go in ogni file; app.js e CSS in parte con ricerche mirate | NOT TESTED (parziale) |
| 6 | Audit EXE_ONLY | Inventario, manifest, CMD letti | PASS |
| 7 | PE Windows | amd64, GUI, VERSIONINFO 1.0.0.0, nessun packer, non firmato | PASS |
| 8 | Tracciabilità | Bug → file → test → EXE | PASS |
| 9 | Audit Go | vet, race, fuzz, analisi escape | PASS |
| 10 | HTML5 | Nessun ID duplicato, HTML nei nomi neutralizzato | PASS |
| 11 | CSS3 | Struttura e breakpoint; non riga per riga | NOT TESTED (parziale) |
| 12 | JavaScript | 19 suite, sintassi, nessun errore in console | PASS |
| 13 | Architettura end-to-end | Flusso completo provato con ping sintetico | PASS |
| 14 | Ciclo di vita delle sonde | Un solo esito finale per sonda | PASS |
| 15 | Timer, RTT, sospensione | Logica provata; sospensione e orologio reali no | BLOCKED |
| 16 | Packet Loss RAW | Oracoli esatti; IP_STATUS reali no | BLOCKED |
| 17 | Jitter | Oracolo esatto | PASS |
| 18 | WinMTR hop e percorso | Simulazione esatta; rete reale no | BLOCKED |
| 19 | Statistiche per hop | Oracolo esatto | PASS |
| 20 | Concorrenza ICMP/WinMTR | 533 destinazioni, 16 WinMTR, race | PASS |
| 21 | Scheduler e backpressure | Stress e prova B | PASS |
| 22 | API native ICMP | Codice corretto, test Windows compilati ma non eseguiti | BLOCKED |
| 23 | Storico RAW | Parità, coda riparata, ritenzione | PASS |
| 24 | Backend HTTPS e API | Capitolo 6 | PASS |
| 25 | GUI responsive | 8 formati in emulazione; dispositivi reali no | BLOCKED |
| 26 | Renderer | SHA-256 identico | PASS |
| 27 | Screenshot ed esportazioni | Singolo, 3 multipli, 13 export, desktop | PASS |
| 28 | Eventi e configurazioni | Riavvio e guasti simulati | PASS |
| 29 | CPU, GPU, RAM, durata | CPU e RAM misurate; GPU e 24/48/72 h no | BLOCKED |
| 30 | Ottimizzazione del SOURCE | Capitolo 8 | PASS |
| 31 | Fluidità e refresh rate | Risposte e attività lunghe; Hz e GPU no | BLOCKED |
| 32 | Interazioni Windows | Solo lettura del codice | BLOCKED |
| 33 | Compatibilità Windows e hardware | Nessuna macchina disponibile | BLOCKED |
| 34 | Feature detection API | Solo lettura del codice | BLOCKED |
| 35 | Networking Windows | Nessuna macchina disponibile | BLOCKED |
| 36 | Scheduler e I/O Windows | Nessuna macchina disponibile | BLOCKED |
| 37 | Portable, autostart, resilienza | Portable e singola istanza sì; autostart assente dagli archivi | BLOCKED |
| 38 | TLS e certificati | 1.2 e 1.3, SAN corretto | PASS |
| 39 | Matrice Windows/hardware | Non eseguibile qui | NOT TESTED |
| 40 | Accettazione OS/hardware | Non eseguibile qui | NOT TESTED |
| 41 | Sicurezza | Capitolo 6; scansione CVE esterna non disponibile | BLOCKED |
| 42 | Avvio, arresto, resilienza | Avvio, chiusura, kill -9, seconda istanza (Linux) | PASS |
| 43 | Piano di test e regressioni | Capitoli 7, 8 e 9 | PASS |
| 44 | Correzioni e rollback selettivo | 3 modifiche riviste durante il lavoro | PASS |
| 45 | Build Go 1.27.5 | Due build identiche | PASS |
| 46 | EXE_ONLY ZIP | Struttura e hash verificati dopo l'estrazione | PASS |
| 47 | SOURCE ZIP | Ricompilato dall'archivio: stesso EXE | PASS |
| 48 | Verifica artefatti | Tutto tranne i passi 11–14 su Windows | BLOCKED |
| 49 | 27 Quality Gate | Capitolo 11 | PASS |
| 50 | Rapporto | Questo documento | PASS |
| 51 | Valutazioni | Capitolo 12 | PASS |
| 52 | Divieti | Capitolo 9 | PASS |
| 53 | Mandato conclusivo | Build candidata, non validata | BLOCKED |

## 11. Quality Gate

Un gate non può essere PASS se manca una prova obbligatoria: in quel caso è BLOCKED (ambiente non disponibile) o NOT TESTED. Ambiente comune: Linux x64, 2 core, Go 1.27.5, Google Chrome.

| Gate | Controllo | Stato |
|---|---|---|
| QG-01 | Integrità originali e baseline | **PASS** |
| QG-02 | Audit SOURCE e Bug Hunting | **NOT TESTED (parziale)** |
| QG-03 | Audit EXE_ONLY | **PASS** |
| QG-04 | ICMP, Packet Loss, IP_STATUS | **BLOCKED** |
| QG-05 | WinMTR, hop e statistiche | **BLOCKED** |
| QG-06 | Test deterministici, fuzz, guasti | **PASS** |
| QG-07 | Non regressione | **BLOCKED** |
| QG-08 | CPU, GPU, RAM, handle, stabilità | **BLOCKED** |
| QG-09 | GUI, browser, refresh rate | **BLOCKED** |
| QG-10 | Sicurezza, API, HTTPS | **PASS** |
| QG-11 | Dipendenze, CVE, SBOM | **BLOCKED** |
| QG-12 | Compatibilità dei dati | **PASS** |
| QG-13 | Go 1.27.5 | **PASS** |
| QG-14 | Nuovo EXE amd64 | **PASS** |
| QG-15 | EXE_ONLY ZIP | **PASS** |
| QG-16 | SOURCE ZIP | **PASS** |
| QG-17 | Renderer e vincoli | **PASS** |
| QG-18 | Rapporto ed evidenze | **PASS** |
| QG-19 | Correzioni reali nel SOURCE | **PASS** |
| QG-20 | Registri dei problemi | **PASS** |
| QG-21 | Autostart, singola istanza | **BLOCKED** |
| QG-22 | Screenshot ed esportazioni | **PASS** |
| QG-23 | IPv6 nativo | **BLOCKED** |
| QG-24 | Crash recovery e rollback | **PASS** |
| QG-25 | Windows 10/11 e hardware | **BLOCKED** |
| QG-26 | LTSC e Server 2019/2022/2025 | **BLOCKED** |
| QG-27 | Ottimizzazione OS/hardware | **BLOCKED** |

**Totale:** 15 PASS, 1 NOT TESTED, 11 BLOCKED. Nessun FAIL.

### Schede

#### QG-01 — Integrità originali e baseline: PASS

| Voce | Contenuto |
|---|---|
| Requisito | Integrità originali e baseline |
| Componenti | ZIP, manifest, EXE |
| Sottotest | Hash dei due manifest; ricompilazione 1.27.4 |
| Livello | A |
| Baseline | Originali 13/12 |
| Atteso | Tutto coincide |
| Ottenuto | Tutto coincide; EXE riprodotto |
| Evidenza | `evidenze/baseline.txt` |
| Bug e vulnerabilità | BUG-34 |
| Correzioni SOURCE | — |
| Regressioni | Nessuna |
| Limitazioni | — |

#### QG-02 — Audit SOURCE e Bug Hunting: NOT TESTED (parziale)

| Voce | Contenuto |
|---|---|
| Requisito | Audit SOURCE e Bug Hunting |
| Componenti | Go, JS, CSS, HTML, CMD |
| Sottotest | Lettura, vet, race, fuzz, riproduzioni |
| Livello | A |
| Baseline | 22 difetti riprodotti |
| Atteso | Copertura completa |
| Ottenuto | Go completo; JS e CSS non riga per riga |
| Evidenza | Capitoli 3 e 5 |
| Bug e vulnerabilità | BUG-01…34 |
| Correzioni SOURCE | Capitolo 5 |
| Regressioni | Nessuna trovata |
| Limitazioni | CSS e parte di app.js solo analizzati |

#### QG-03 — Audit EXE_ONLY: PASS

| Voce | Contenuto |
|---|---|
| Requisito | Audit EXE_ONLY |
| Componenti | 208 file |
| Sottotest | Inventario, hash, PE, CMD |
| Livello | A |
| Baseline | Originale |
| Atteso | Coerente col SOURCE |
| Ottenuto | Coerente |
| Evidenza | Capitolo 3 |
| Bug e vulnerabilità | BUG-34 |
| Correzioni SOURCE | BUILD_INFO aggiornato |
| Regressioni | Nessuna |
| Limitazioni | CMD letti, non eseguiti |

#### QG-04 — ICMP, Packet Loss, IP_STATUS: BLOCKED

| Voce | Contenuto |
|---|---|
| Requisito | ICMP, Packet Loss, IP_STATUS |
| Componenti | `ping_windows.go`, `icmp_status.go`, `app.go` |
| Sottotest | Oracoli A superati; loopback nativo non eseguito |
| Livello | A |
| Baseline | Errori remoti nascosti |
| Atteso | Conteggi esatti anche su Windows |
| Ottenuto | Esatti in simulazione |
| Evidenza | Capitolo 7 |
| Bug e vulnerabilità | BUG-03, 04, 06, 07, 13, 18 |
| Correzioni SOURCE | Sì |
| Regressioni | Nessuna trovata |
| Limitazioni | Manca Windows |

#### QG-05 — WinMTR, hop e statistiche: BLOCKED

| Voce | Contenuto |
|---|---|
| Requisito | WinMTR, hop e statistiche |
| Componenti | Motore WinMTR |
| Sottotest | 16 sessioni, 12 hop, IPv4/IPv6 |
| Livello | A, B |
| Baseline | TTL a rischio |
| Atteso | Statistiche esatte su rete reale |
| Ottenuto | Esatte in simulazione |
| Evidenza | Capitolo 7 |
| Bug e vulnerabilità | BUG-03, 09, 11, 24 |
| Correzioni SOURCE | Sì |
| Regressioni | Nessuna trovata |
| Limitazioni | Manca Windows |

#### QG-06 — Test deterministici, fuzz, guasti: PASS

| Voce | Contenuto |
|---|---|
| Requisito | Test deterministici, fuzz, guasti |
| Componenti | Tutti i package |
| Sottotest | 235 prove Go superate (4 test solo Windows compilati, non eseguiti), 19 suite JS, 2 fuzz, guasti di rinomina e scrittura |
| Livello | A |
| Baseline | Suite originale |
| Atteso | Tutti superati |
| Ottenuto | Tutti superati, 0 data race |
| Evidenza | `race_new.txt`, `tests.txt` |
| Bug e vulnerabilità | — |
| Correzioni SOURCE | — |
| Regressioni | Nessuna |
| Limitazioni | — |

#### QG-07 — Non regressione: BLOCKED

| Voce | Contenuto |
|---|---|
| Requisito | Non regressione |
| Componenti | Tutto |
| Sottotest | Parità dei calcoli, GUI, sicurezza, CPU, RAM |
| Livello | A, B |
| Baseline | Originale |
| Atteso | Nessun peggioramento |
| Ottenuto | Nessuno trovato; EXE +1,2% |
| Evidenza | Capitolo 9 |
| Bug e vulnerabilità | — |
| Correzioni SOURCE | — |
| Regressioni | Nessuna trovata |
| Limitazioni | Windows e dispositivi reali mancanti |

#### QG-08 — CPU, GPU, RAM, handle, stabilità: BLOCKED

| Voce | Contenuto |
|---|---|
| Requisito | CPU, GPU, RAM, handle, stabilità |
| Componenti | Backend, browser |
| Sottotest | 200/380/533 destinazioni; prova prolungata |
| Livello | B |
| Baseline | 91,8% CPU |
| Atteso | Inferiore, senza perdite |
| Ottenuto | 5,0% CPU; RAM inferiore |
| Evidenza | Capitolo 8 |
| Bug e vulnerabilità | BUG-15, 16 |
| Correzioni SOURCE | Sì |
| Regressioni | Nessuna trovata |
| Limitazioni | GPU, handle Windows, 24–72 h |

#### QG-09 — GUI, browser, refresh rate: BLOCKED

| Voce | Contenuto |
|---|---|
| Requisito | GUI, browser, refresh rate |
| Componenti | HTML, CSS, JS |
| Sottotest | 5 viste desktop, 8 formati mobili in Chrome |
| Livello | B |
| Baseline | Pieghevole rotto |
| Atteso | Corretto ovunque |
| Ottenuto | Corretto in emulazione |
| Evidenza | Cartella evidenze |
| Bug e vulnerabilità | BUG-29, 31 |
| Correzioni SOURCE | Sì |
| Regressioni | Nessuna trovata |
| Limitazioni | Samsung Internet, Firefox, Hz reali |

#### QG-10 — Sicurezza, API, HTTPS: PASS

| Voce | Contenuto |
|---|---|
| Requisito | Sicurezza, API, HTTPS |
| Componenti | `router.go`, TLS |
| Sottotest | 15 controlli dinamici e test dedicati |
| Livello | A, B |
| Baseline | 4 falle applicative |
| Atteso | Nessuna falla critica nota |
| Ottenuto | Falle corrette |
| Evidenza | Capitolo 6 |
| Bug e vulnerabilità | SEC-01…05 |
| Correzioni SOURCE | Sì |
| Regressioni | Accessi legittimi funzionanti |
| Limitazioni | Perimetro: loopback e IP privato di laboratorio; Tailscale non provato |

#### QG-11 — Dipendenze, CVE, SBOM: BLOCKED

| Voce | Contenuto |
|---|---|
| Requisito | Dipendenze, CVE, SBOM |
| Componenti | go.mod, vendor JS |
| Sottotest | SBOM prodotto; scansione CVE no |
| Livello | A |
| Baseline | Nessun modulo esterno |
| Atteso | Nessuna CVE nota |
| Ottenuto | Nessun modulo esterno |
| Evidenza | `SBOM.cdx.json` |
| Bug e vulnerabilità | SEC-05 |
| Correzioni SOURCE | Go 1.27.5 |
| Regressioni | Nessuna |
| Limitazioni | `govulncheck` non installabile |

#### QG-12 — Compatibilità dei dati: PASS

| Voce | Contenuto |
|---|---|
| Requisito | Compatibilità dei dati |
| Componenti | `data` |
| Sottotest | Nuova → vecchia → nuova sugli stessi dati |
| Livello | B |
| Baseline | Formato 13/12 |
| Atteso | Nessuna perdita |
| Ottenuto | Configurazione identica, storico leggibile |
| Evidenza | `rollback_lan.json` |
| Bug e vulnerabilità | BUG-01, 02 |
| Correzioni SOURCE | Sì |
| Regressioni | Nessuna |
| Limitazioni | Dati di prova, non i tuoi |

#### QG-13 — Go 1.27.5: PASS

| Voce | Contenuto |
|---|---|
| Requisito | Go 1.27.5 |
| Componenti | Toolchain |
| Sottotest | Hash contro go.dev, `go version -m` |
| Livello | A |
| Baseline | 1.27.4 |
| Atteso | 1.27.5 |
| Ottenuto | 1.27.5 |
| Evidenza | `build.txt` |
| Bug e vulnerabilità | SEC-05 |
| Correzioni SOURCE | CI e script aggiornati |
| Regressioni | Nessuna |
| Limitazioni | — |

#### QG-14 — Nuovo EXE amd64: PASS

| Voce | Contenuto |
|---|---|
| Requisito | Nuovo EXE amd64 |
| Componenti | `NOCAtlas.exe` |
| Sottotest | PE, sottosistema, VERSIONINFO, doppia build |
| Livello | A |
| Baseline | 15.375.872 byte |
| Atteso | PE valido e riproducibile |
| Ottenuto | 15.555.072 byte, identico due volte |
| Evidenza | `build.txt` |
| Bug e vulnerabilità | — |
| Correzioni SOURCE | — |
| Regressioni | Nessuna |
| Limitazioni | Non eseguito |

#### QG-15 — EXE_ONLY ZIP: PASS

| Voce | Contenuto |
|---|---|
| Requisito | EXE_ONLY ZIP |
| Componenti | Archivio |
| Sottotest | Estrazione pulita, struttura, hash, segreti |
| Livello | A |
| Baseline | 208 file |
| Atteso | Completo |
| Ottenuto | Completo |
| Evidenza | `SHA256_ARCHIVI.txt` |
| Bug e vulnerabilità | — |
| Correzioni SOURCE | — |
| Regressioni | Nessuna |
| Limitazioni | — |

#### QG-16 — SOURCE ZIP: PASS

| Voce | Contenuto |
|---|---|
| Requisito | SOURCE ZIP |
| Componenti | Archivio |
| Sottotest | Estrazione, ricompilazione, test |
| Livello | A |
| Baseline | 1291 file |
| Atteso | Stesso EXE |
| Ottenuto | Stesso SHA-256 |
| Evidenza | `SHA256_ARCHIVI.txt` |
| Bug e vulnerabilità | — |
| Correzioni SOURCE | — |
| Regressioni | Nessuna |
| Limitazioni | — |

#### QG-17 — Renderer e vincoli: PASS

| Voce | Contenuto |
|---|---|
| Requisito | Renderer e vincoli |
| Componenti | `app.js`, `style.css` |
| Sottotest | SHA-256 del blocco e dei file |
| Livello | A |
| Baseline | `3b50322e…` |
| Atteso | Identico |
| Ottenuto | Identico |
| Evidenza | Capitolo 9 |
| Bug e vulnerabilità | — |
| Correzioni SOURCE | — |
| Regressioni | Nessuna |
| Limitazioni | — |

#### QG-18 — Rapporto ed evidenze: PASS

| Voce | Contenuto |
|---|---|
| Requisito | Rapporto ed evidenze |
| Componenti | `docs/qa` |
| Sottotest | Presenza e coerenza |
| Livello | A |
| Baseline | — |
| Atteso | Completo |
| Ottenuto | Completo |
| Evidenza | Questo documento |
| Bug e vulnerabilità | — |
| Correzioni SOURCE | — |
| Regressioni | — |
| Limitazioni | — |

#### QG-19 — Correzioni reali nel SOURCE: PASS

| Voce | Contenuto |
|---|---|
| Requisito | Correzioni reali nel SOURCE |
| Componenti | Go, JS |
| Sottotest | Test prima/dopo collegati all'EXE |
| Livello | A, B |
| Baseline | — |
| Atteso | Codice modificato |
| Ottenuto | 24 file di programma modificati o aggiunti |
| Evidenza | `FILE_MODIFICATI.csv` |
| Bug e vulnerabilità | Capitoli 5 e 6 |
| Correzioni SOURCE | Sì |
| Regressioni | Nessuna trovata |
| Limitazioni | — |

#### QG-20 — Registri dei problemi: PASS

| Voce | Contenuto |
|---|---|
| Requisito | Registri dei problemi |
| Componenti | Capitoli 5 e 6 |
| Sottotest | Bug, vulnerabilità, residui |
| Livello | A |
| Baseline | — |
| Atteso | Tutto tracciato |
| Ottenuto | 34 bug, 5 vulnerabilità, 9 residui |
| Evidenza | Capitoli 5 e 6 |
| Bug e vulnerabilità | Tutti |
| Correzioni SOURCE | — |
| Regressioni | — |
| Limitazioni | — |

#### QG-21 — Autostart, singola istanza: BLOCKED

| Voce | Contenuto |
|---|---|
| Requisito | Autostart, singola istanza |
| Componenti | `main.go`, lock |
| Sottotest | Seconda istanza rifiutata; autostart non provabile |
| Livello | B |
| Baseline | Lock per sessione |
| Atteso | Sequenza 5 min / 120 s |
| Ottenuto | Lock corretto; autostart assente |
| Evidenza | Capitolo 1 |
| Bug e vulnerabilità | BUG-17 |
| Correzioni SOURCE | Lock sulla cartella dati |
| Regressioni | Nessuna |
| Limitazioni | Codice dell'autostart non presente negli archivi |

#### QG-22 — Screenshot ed esportazioni: PASS

| Voce | Contenuto |
|---|---|
| Requisito | Screenshot ed esportazioni |
| Componenti | GUI e API |
| Sottotest | 1 singolo, 3 multipli, 13 export |
| Livello | B |
| Baseline | Stesse prove |
| Atteso | File completi |
| Ottenuto | Completi, uguali all'originale |
| Evidenza | `func_work.json` |
| Bug e vulnerabilità | BUG-30 |
| Correzioni SOURCE | Sì |
| Regressioni | Nessuna |
| Limitazioni | Perimetro: Chrome desktop |

#### QG-23 — IPv6 nativo: BLOCKED

| Voce | Contenuto |
|---|---|
| Requisito | IPv6 nativo |
| Componenti | `ping_windows.go` |
| Sottotest | Strutture e loopback `::1`: compilati, non eseguiti |
| Livello | — |
| Baseline | — |
| Atteso | Risposta nativa |
| Ottenuto | — |
| Evidenza | — |
| Bug e vulnerabilità | BUG-03 |
| Correzioni SOURCE | Sì |
| Regressioni | — |
| Limitazioni | Nessun Windows e nessun IPv6 reale |

#### QG-24 — Crash recovery e rollback: PASS

| Voce | Contenuto |
|---|---|
| Requisito | Crash recovery e rollback |
| Componenti | Storage |
| Sottotest | Guasti simulati, kill -9, ritorno alla vecchia |
| Livello | A, B |
| Baseline | Configurazione persa |
| Atteso | Nessuna perdita |
| Ottenuto | Recupero riuscito |
| Evidenza | `soak_final.json` |
| Bug e vulnerabilità | BUG-01, 02, 14, 25 |
| Correzioni SOURCE | Sì |
| Regressioni | Nessuna |
| Limitazioni | Perimetro: Linux e regole Windows simulate |

#### QG-25 — Windows 10/11 e hardware: BLOCKED

| Voce | Contenuto |
|---|---|
| Requisito | Windows 10/11 e hardware |
| Componenti | EXE |
| Sottotest | Nessuno |
| Livello | — |
| Baseline | — |
| Atteso | Funzionante |
| Ottenuto | — |
| Evidenza | — |
| Bug e vulnerabilità | — |
| Correzioni SOURCE | — |
| Regressioni | — |
| Limitazioni | Nessuna macchina |

#### QG-26 — LTSC e Server 2019/2022/2025: BLOCKED

| Voce | Contenuto |
|---|---|
| Requisito | LTSC e Server 2019/2022/2025 |
| Componenti | EXE |
| Sottotest | Nessuno |
| Livello | — |
| Baseline | — |
| Atteso | Funzionante |
| Ottenuto | — |
| Evidenza | — |
| Bug e vulnerabilità | — |
| Correzioni SOURCE | — |
| Regressioni | — |
| Limitazioni | Nessuna macchina |

#### QG-27 — Ottimizzazione OS/hardware: BLOCKED

| Voce | Contenuto |
|---|---|
| Requisito | Ottimizzazione OS/hardware |
| Componenti | Scheduler, GUI |
| Sottotest | CPU e risposte misurate su Linux |
| Livello | B |
| Baseline | Lag da backend |
| Atteso | Lag ridotto su Windows |
| Ottenuto | Ridotto su Linux |
| Evidenza | Capitolo 8 |
| Bug e vulnerabilità | BUG-15 |
| Correzioni SOURCE | Sì |
| Regressioni | Nessuna |
| Limitazioni | Windows e GPU |

## 12. Valutazioni

Voti solo dove esistono prove; valgono per il perimetro di laboratorio.

| Area | Voto | Area | Voto |
|---|---|---|---|
| SOURCE | 7 | Storico | 9 |
| Architettura | 7 | Screenshot | 8 |
| Qualità Go | 8 | Portable | 8 |
| Bug Hunting | 8 | RAM | 8 |
| Bug Fix | 8 | CPU (backend) | 9 |
| Security Assessment | 7 | Frontend | 7 |
| Security Fix | 8 | GUI (emulata) | 7 |
| Backend e API | 8 | Fluidità (tempi di risposta) | 8 |
| Autorizzazioni | 8 | Prevenzione regressioni | 8 |
| TLS | 8 | Dipendenze | 8 |
| Packet Loss, contatori, jitter (logica) | 9 | Scheduler, concorrenza, matching | 8 |

**NON VERIFICATO:** EXE in esecuzione, ICMP e WinMTR IPv4/IPv6 nativi, accuratezza RTT reale, timeout nativi, API Windows, GPU, refresh rate, stabilità di lungo periodo, Windows, hardware, affidabilità complessiva.

SOURCE e architettura prendono 7 perché `app.go` supera le 9.000 righe, `style.css` le 14.000 con molte regole sovrapposte, e `app.js` è un file unico.

## 13. Compatibilità

| Ambiente | Stato |
|---|---|
| Windows 10/11, LTSC, Server 2019/2022/2025, ARM con emulazione | NON VERIFICATO |
| Intel, AMD, GPU | NON VERIFICATO |
| Google Chrome 1600×950, telefono, tablet, pieghevole (emulati) | Verificato |
| Samsung Internet, Firefox, Edge, Android reale | NON VERIFICATO |
| Tailscale, MagicDNS | Codice invariato, NON VERIFICATO |

## 14. Prove da completare su Windows

1. Estrai l'EXE_ONLY in una cartella nuova ed esegui `tools\VERIFY_SHA256.cmd`.
2. Avvia `AVVIA_LOCALE.cmd` con `data` vuota: apertura del browser, nessuna console, un solo processo.
3. Aggiungi `127.0.0.1`, `::1`, il router e una destinazione pubblica. Confronta RTT e perdita con `ping -4` e `ping -6`.
4. Confronta WinMTR con `tracert` verso la stessa destinazione, IPv4 e IPv6.
5. Prova un indirizzo locale spento: gli errori «host irraggiungibile» devono contare come persi.
6. Ferma il programma, copia una **copia** della tua `data`, riavvia e controlla destinazioni, storico 24 h/7 g/30 g e password.
7. Dopo 15 minuti controlla `data\history\archive`.
8. Prova tablet e telefono in LAN e Tailscale, screenshot singoli e multipli.
9. Lascia attivo 24–72 ore osservando CPU, RAM e handle in Gestione attività.

Nel SOURCE, `go test ./internal/network` su Windows esegue anche i test nativi delle strutture ICMP e del loopback.

## 15. Build, hash e manifest

| Elemento | Valore |
|---|---|
| Comando | `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 GOTOOLCHAIN=local go build -trimpath -buildvcs=false -ldflags=-H=windowsgui -o NOCAtlas.exe .` |
| `NOCAtlas.exe` | `c9eb5bacc767cf79f354a4489db76f6595947292eceaaff1f2077abe0eb83272` |
| `NOCAtlas_DEBUG.exe` (solo SOURCE) | `cb0ca5e259ac3dd993814cc549c98b56170c92ae50a27ccf126d270a63b8f99f` |
| Go 1.27.5 linux/amd64 usato | `174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91` |
| Build ID | `engineering-audit-20261226` |

Gli hash dei due ZIP non possono stare dentro gli ZIP stessi: sono nel file `SHA256_ARCHIVI.txt` e nella copia del rapporto consegnata a parte. Ogni archivio contiene il proprio `SHA256SUMS.txt`. Elenco dei file modificati: `FILE_MODIFICATI.csv`. Changelog: `CHANGELOG.md`.
