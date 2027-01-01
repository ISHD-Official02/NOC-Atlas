# NOC Atlas v1.0.0 Stable Portable — Rapporto ingegneristico, Fase 2

31 dicembre 2026 · Windows x64 · Go 1.27.5 · Build ID `engineering-audit-f2-20261231`

> **Stato: BUILD CANDIDATA.** Non è validata e non sostituisce la baseline del 26/12/2026.
> I controlli eseguiti qui sono superati e non risultano difetti bloccanti aperti. L'EXE finale non è mai stato avviato su Windows: per questo 12 gate su 23 sono BLOCKED, compresi i sei obbligatori.

**In sintesi**

- WinMTR nascondeva il Packet Loss reale verso il target. È il difetto principale trovato, ed era già nella baseline: i valori di Loss end-to-end di WinMTR raccolti finora possono essere troppo bassi. Il ping ICMP non ne è interessato.
- Corretti 21 bug e 2 vulnerabilità. Restano 13 punti aperti, nessuno bloccante.
- Renderer Atlas Signal Master e `style.css` identici byte per byte.
- Prestazioni entro le soglie fissate prima di modificare il codice.

Legenda: **VERIFICATO** = eseguito sul programma o sull'artefatto reale; **SIMULATO** = programma reale con risposte di rete sintetiche; **NON VERIFICATO** = non eseguito.

## 1. Baseline e provenienza

| Artefatto | SHA-256 |
|---|---|
| EXE_ONLY ZIP 26/12 | `fd9d4507e6c2c06e647dab2eca3534e2a011bc023e59e9d2f971bcda974736ae` |
| SOURCE ZIP 26/12 | `3dbb438f4878977035a47265df469e6366e9f4715b4ecb1693cd057dbda444de` |
| NOCAtlas.exe 26/12 | `c9eb5bacc767cf79f354a4489db76f6595947292eceaaff1f2077abe0eb83272` |
| Go 1.27.5 linux / windows | `174b28ea…fff91` / `d32fac0b…9e1847`, uguali a go.dev |

VERIFICATO: gli archivi ricevuti sono quelli consegnati nella Fase 1. Ricompilando il loro SOURCE si ottiene lo stesso EXE, byte per byte. Il tuo esito positivo di oltre quattro giorni riguarda quella build, non questa.

## 2. Registro degli invarianti

Sedici invarianti con soglie fissate prima delle modifiche (`INVARIANTI_E_SOGLIE.md`). In laboratorio risultano tutti rispettati. Restano da confermare su Windows frequenza delle sonde, RTT nativo e risorse di sistema.

| Componente protetto | SHA-256 | Esito |
|---|---|---|
| Renderer Atlas Signal Master | `3b50322e…978c5` | identico |
| `web/style.css` | `0d83acc7…4c3ad` | identico |

## 3. Audit file-by-file

1.355 file inventariati in `FILE_AUDIT.csv`: 43 FULL, 113 PARTIAL, 44 NOT AUDITED, 1.155 NOT APPLICABLE (documenti e immagini). 43 file modificati o aggiunti.

Tutto il codice Go applicativo e `app.js` sono stati letti per intero nelle due fasi. Non sono letti riga per riga `style.css` (957 KB, protetto), il componente QR esterno e gli script storici di packaging.

## 4. Architettura verificata

Motore ICMP o WinMTR → scheduler → contatori in memoria → API HTTPS → `app.js` → grafici; in parallelo storico JSONL su disco. Nessun modulo Go esterno, interfaccia inclusa nell'EXE. Ogni riferimento fra HTML, JavaScript e API trova corrispondenza.

**Ciclo di vita di una sonda**

| Stato | Quando | Effetto sui contatori |
|---|---|---|
| Pianificata | scade nel ciclo corrente | nessuno |
| Non inviata | già in corso, coda piena, scaduta prima dell'invio | contatori propri, mai Loss |
| Inviata, in attesa | chiamata nativa in corso | nessuno finché non termina |
| Risposta valida | Echo Reply dall'indirizzo atteso | Sent +1, Received +1 |
| Timeout definitivo | l'API nativa termina senza risposta | Sent +1, Loss |
| Errore remoto | irraggiungibile o TTL scaduto dal percorso | Sent +1, Loss |
| Errore locale o DNS | la sonda non è partita | contatore proprio, mai Loss |
| Annullata | arresto, reset, cambio host | scartata |
| Tardiva | dopo il timeout l'handle è chiuso | scartata da Windows, il timeout resta |

Rettifica ammessa, una sola: in WinMTR una sonda senza risposta al TTL del target resta in attesa e viene aggiunta alle perdite quando il target risponde di nuovo a quel TTL. Un timeout non diventa mai un successo.

## 5. Bug individuati, corretti e residui

Ogni difetto è stato riprodotto sulla baseline prima della correzione, tranne BUG-F2-0020 e 0021, accertati leggendo il codice. Cause e test sono in `REGISTRO_BUG.csv`.

| ID | Priorità | Problema | Prima | Dopo |
|---|---|---|---|---|
| BUG-F2-0001 | P1 | WinMTR nasconde il Packet Loss reale verso il target e conta cambi percorso inesistenti | 3.328 sonde al target, 328 perse (9,86%): mostrati 0,00% e 538 cambi percorso, in tutti e quattro i casi | 328 perse, 9,86%, 0 cambi percorso |
| BUG-F2-0002 | P2 | Scheduler: con intervalli diversi alcune sonde partono in ritardo e altre risultano 'saltate' senza esserlo | 80 destinazioni con 5/7/12/30 s, 120 s: 1.051 sonde e 1.808 'saltate' | 1.110 sonde (attese 1.103) e 0 saltate |
| BUG-F2-0003 | P1 | Una perdita sotto lo 0,1% appare come 0,0%; una disponibilità del 99,96% come 100,0% | 0,01% mostrato 0,0% | 0,01% mostrato 0,01% |
| BUG-F2-0004 | P2 | Report ed esportazioni WinMTR/ICMP stampano 0.0 per perdite piccole | 1 persa su 10.000: 0.0% | 0.01% |
| BUG-F2-0005 | P2 | Dopo una risposta da 0 ms la GUI continua a mostrare RTT e jitter precedenti | RTT 7 ms mostrato dopo una risposta da 0 ms | valore nuovo |
| BUG-F2-0006 | P2 | Un RTT valido di 0 ms è trattato come dato mancante nella salute operativa | media di 0 e 10 ms = 10; host a 0 ms classificato critico | media 5; OK |
| BUG-F2-0007 | P2 | Loss 0,0% mostrato senza alcuna sonda inviata | 0,0% | N/D |
| BUG-F2-0008 | P2 | Verifica con ping esterno: 'Host di destinazione non raggiungibile' contato come risposta | 3 ricevuti su 4, 25% perso | 1 ricevuto su 4, 75% perso |
| BUG-F2-0009 | P2 | WinMTR fonde le risposte di router diversi allo stesso TTL sotto l'ultimo indirizzo | 10 risposte di due router attribuite all'ultimo, media 30 ms | 5 risposte a 5 ms e 5 a 55 ms, separate |
| BUG-F2-0010 | P3 | PNG WinMTR: 0,0% per target non confermato o hop senza sonde | 0,0% | N/D |
| BUG-F2-0011 | P2 | Grafico di sessione WinMTR disegna 0 ms quando nessuno ha risposto | punto a 0 ms | nessun punto |
| BUG-F2-0012 | P2 | Vista Advanced: colonne Timeout e DNS err azzerate dopo il recupero | 0 dopo 3 timeout | 3 |
| BUG-F2-0013 | P3 | Destinazioni: il filtro 'Senza gruppo' non trova nulla | 0 risultati | destinazioni senza gruppo |
| BUG-F2-0014 | P3 | Intervallo di 90 s mostrato come 2m | 2m | 1m 30s |
| BUG-F2-0015 | P3 | 'Trend ultimi 15 min' confronta circa 15 secondi | confronto su circa 15 s | confronto reale |
| BUG-F2-0016 | P2 | Eventi e incidenti di monitor omonimi mescolati | eventi di un altro monitor | solo i propri |
| BUG-F2-0017 | P3 | Dopo ridimensionamento o rotazione la latenza media diventa N/D fino all'aggiornamento seguente | 33,6 ms diventa N/D | 33,6 ms |
| BUG-F2-0018 | P3 | WinMTR: selettore Vista vuoto | selettore vuoto | Comfort (default) |
| BUG-F2-0019 | P2 | Disattivando lo storico la durata di conservazione diventa 1 giorno | 30 giorni diventa 1 | 30 giorni |
| BUG-F2-0020 | P3 | Ping esterno con molte sonde interrotto a 45 secondi | interruzione a 45 s | 65 s per 50 sonde |
| BUG-F2-0021 | P3 | Elenco target WinMTR non aggiornato dopo un cambio nome o una variazione piccola | elenco fermo | elenco aggiornato |

**Residui**

| ID | Priorità | Area | Descrizione | Motivo | Stato |
|---|---|---|---|---|---|
| RES-F2-01 | P3 | ICMP/WinMTR IPv6 | Indirizzi link-local con zona (fe80::1%12) non accettati | Funzione assente anche nella baseline; serve una prova su interfacce reali | NOT TESTED |
| RES-F2-02 | P3 | CSS (protetto) | Quattro variabili usate e mai definite: --surface-2, --accent2, --surface-elevated, --input. Le regole relative non hanno effetto | style.css è protetto: la correzione richiede la tua autorizzazione | BLOCKED |
| RES-F2-03 | P3 | CSS (protetto) | Finestra desktop fra 768 e 1020 px poco leggibile | style.css è protetto | BLOCKED |
| RES-F2-04 | P3 | WinMTR | Nel ciclo in cui si perde la sonda al TTL del target la riga finale appare al TTL successivo; al ciclo dopo torna al suo posto | Comportamento previsto da un test esistente; i contatori sono corretti | DOCUMENTATO |
| RES-F2-05 | P3 | WinMTR | Percorsi bilanciati di lunghezza diversa con un router silenzioso possono far attribuire al target una sonda non persa | I due casi sono indistinguibili con le sole risposte ICMP; servono entrambe le condizioni | DOCUMENTATO |
| RES-F2-06 | P3 | Prestazioni | Un thread di sistema per ogni ping sincrono in corso | Le API usate sono sincrone; limitato dalla concorrenza impostata | DOCUMENTATO |
| RES-F2-07 | P3 | GUI | Il salvataggio da una scheda non aggiornata può sovrascrivere impostazioni cambiate altrove | Serve una revisione delle impostazioni lato API | APERTO |
| RES-F2-08 | P3 | GUI | favicon.ico assente (404), alcuni testi in inglese, funzioni JavaScript non usate | Nessun effetto sulle misure | APERTO |
| RES-F2-09 | P3 | Script CMD | Righe terminate con LF: su cmd.exe i salti a etichetta possono fallire in casi particolari | Gli script funzionano nel tuo uso; sospetto non riprodotto, file non modificati | SUSPECTED |
| RES-F2-10 | P3 | Sicurezza | CSP con 'unsafe-inline'; nessun elenco di Host ammessi | Mitigato da autenticazione, controllo Origin, cookie SameSite e certificato | DOCUMENTATO |
| RES-F2-11 | P3 | Sicurezza | Chiave TLS locale protetta dai permessi della cartella | Cartella nel profilo utente; ACL da verificare su Windows | NOT TESTED |
| RES-F2-12 | P3 | Distribuzione | EXE privo di firma Authenticode: possibile avviso SmartScreen | La firma richiede il tuo certificato | DOCUMENTATO |
| RES-F2-13 | P3 | Avvio | Se il server HTTPS non parte resta un processo senza finestra | Presente anche nella baseline | APERTO |

## 6. Vulnerabilità e mitigazioni

| ID | Priorità | Vulnerabilità | Superficie | Correzione |
|---|---|---|---|---|
| SEC-F2-0001 | P3 | ping, tracert e rundll32 cercati nel PATH | Locale: serve poter scrivere in una cartella che precede System32 nel PATH | Percorso completo di System32 da GetSystemDirectoryW |
| SEC-F2-0002 | P2 | Una sola richiesta di storico completo occupa 1,3-2 GB di RAM | LAN: qualunque sessione autenticata, anche di sola lettura | Invio di una destinazione alla volta, stesso contenuto |

Nessuna vulnerabilità P0 o P1 nota. SEC-F2-0002, misurata con 533 destinazioni: picco di RAM da 1.323 a 481 MB, contenuto identico.

## 7. Full Engine Audit — ICMP IPv4

Percorso: `IcmpCreateFile` → `IcmpSendEcho` → `IcmpCloseHandle`, chiamata sincrona, un handle per sonda. `ping_windows.go` è identico alla baseline che hai usato per oltre quattro giorni.

| Fase | Contenuto | Logica | Windows | Osservato |
|---|---|---|---|---|
| E2E-01 | Inizializzazione | PASS | BLOCKED | Avvio e arresto regolari, codice di uscita 0 |
| E2E-02 | Risoluzione destinazione | PASS | BLOCKED | 0 risposte di un'altra famiglia IP |
| E2E-03 | Routing e interfaccia | NOT TESTED | BLOCKED | Non eseguito: nessuna interfaccia Windows |
| E2E-04 | Scheduler | PASS | BLOCKED | 533 destinazioni e quattro motori: 398 inviate su 400 previste, 0 timeout, contatori riconciliati |
| E2E-05 | Preparazione sonde | PASS | BLOCKED | Il compilatore conferma le dimensioni; una dimensione errata blocca la build |
| E2E-06 | Invio | PASS | BLOCKED | setSendFailure separa timeout, errore locale e destinazione irraggiungibile; file identico alla baseline |
| E2E-07 | Ricezione | PASS | BLOCKED | Allo scadere del timeout l'API ritorna e l'handle viene chiuso: le risposte tardive sono scartate da Windows, i duplicati ignorati |
| E2E-08 | Parsing | PASS | BLOCKED | IcmpSendEcho restituisce il buffer già elaborato: IcmpParseReplies non viene chiamata; esiti distinti nei test |
| E2E-09 | Matching | PASS | BLOCKED | Nessun campione attribuito ad altra sessione |
| E2E-10 | Classificazione | PASS | BLOCKED | 3.600 esiti su 3.600 sonde, 80% di perdita attesa e ottenuta |
| E2E-11 | Temporizzazione | PASS | BLOCKED | RTT nativo in ms interi; il ritardo dello scheduler è misurato a parte |
| E2E-12 | Statistiche | PASS | BLOCKED | Tutti i casi esatti; perdita iniziale presente dopo 20.000 sonde |
| E2E-13 | Concorrenza | PASS | BLOCKED | Race detector pulito; isolato 899/900 inviate, insieme 900/900; RTT medio 29,6 e 29,98 ms |
| E2E-14 | Backend e API | PASS | BLOCKED | 98 endpoint, 0 incompatibilità, solo campi aggiunti |
| E2E-15 | Frontend | PASS | BLOCKED | 38 controlli superati, 12 regressioni superate |
| E2E-16 | Persistenza | PASS | BLOCKED | Dopo kill -9 righe illeggibili: 0; rollback PASS |
| E2E-17 | Risorse | PASS | BLOCKED | 24 minuti: RAM 294-349 MB, thread 8-8, handle 10-11, CPU media 3,7% |
| E2E-18 | Resilienza | PASS | BLOCKED | Errori locali senza effetto sul Loss; riavvio regolare |

## 8. Full Engine Audit — ICMP IPv6

Percorso: `Icmp6CreateFile` → `Icmp6SendEcho2` senza evento né callback, quindi sincrona. Non restano operazioni pendenti. Gli indirizzi link-local con zona non sono supportati, come nella baseline (RES-F2-01).

| Fase | Contenuto | Logica | Windows | Osservato |
|---|---|---|---|---|
| E2E-01 | Inizializzazione | PASS | BLOCKED | Avvio e arresto regolari, codice di uscita 0 |
| E2E-02 | Risoluzione destinazione | PASS | BLOCKED | 0 risposte di un'altra famiglia IP |
| E2E-03 | Routing e interfaccia | NOT TESTED | BLOCKED | Non eseguito: nessuna interfaccia Windows; zone fe80::/10 non accettate (RES-F2-01) |
| E2E-04 | Scheduler | PASS | BLOCKED | 533 destinazioni e quattro motori: 400 inviate su 399 previste, 1 timeout, contatori riconciliati |
| E2E-05 | Preparazione sonde | PASS | BLOCKED | Il compilatore conferma le dimensioni; una dimensione errata blocca la build |
| E2E-06 | Invio | PASS | BLOCKED | setSendFailure separa timeout, errore locale e destinazione irraggiungibile; file identico alla baseline |
| E2E-07 | Ricezione | PASS | BLOCKED | Allo scadere del timeout l'API ritorna e l'handle viene chiuso: le risposte tardive sono scartate da Windows, i duplicati ignorati |
| E2E-08 | Parsing | PASS | BLOCKED | Indirizzo a 26 byte, stato a 28, RTT a 32; esiti distinti nei test |
| E2E-09 | Matching | PASS | BLOCKED | Nessun campione attribuito ad altra sessione |
| E2E-10 | Classificazione | PASS | BLOCKED | 3.600 esiti su 3.600 sonde, 80% di perdita attesa e ottenuta |
| E2E-11 | Temporizzazione | PASS | BLOCKED | RTT nativo in ms interi; il ritardo dello scheduler è misurato a parte |
| E2E-12 | Statistiche | PASS | BLOCKED | Tutti i casi esatti; perdita iniziale presente dopo 20.000 sonde |
| E2E-13 | Concorrenza | PASS | BLOCKED | Race detector pulito; isolato 900/900 inviate, insieme 900/900; RTT medio 38,53 e 38,54 ms |
| E2E-14 | Backend e API | PASS | BLOCKED | 98 endpoint, 0 incompatibilità, solo campi aggiunti |
| E2E-15 | Frontend | PASS | BLOCKED | 38 controlli superati, 12 regressioni superate |
| E2E-16 | Persistenza | PASS | BLOCKED | Dopo kill -9 righe illeggibili: 0; rollback PASS |
| E2E-17 | Risorse | PASS | BLOCKED | 24 minuti: RAM 294-349 MB, thread 8-8, handle 10-11, CPU media 3,7% |
| E2E-18 | Resilienza | PASS | BLOCKED | Errori locali senza effetto sul Loss; riavvio regolare |

## 9. Full Engine Audit — WinMTR IPv4

Il difetto più serio della fase riguarda questo motore e il successivo: **BUG-F2-0001**. Persa la sonda al TTL del target, la risposta al TTL seguente chiudeva il ciclo come riuscito.

Prima: 328 sonde perse su 3.328, Loss mostrato **0,00%**, 538 cambi percorso inesistenti. Dopo: **9,86%** e nessun cambio percorso.

| Fase | Contenuto | Logica | Windows | Osservato |
|---|---|---|---|---|
| E2E-01 | Inizializzazione | PASS | BLOCKED | Avvio e arresto regolari, codice di uscita 0 |
| E2E-02 | Risoluzione destinazione | PASS | BLOCKED | 0 risposte di un'altra famiglia IP |
| E2E-03 | Routing e interfaccia | NOT TESTED | BLOCKED | Non eseguito: nessuna interfaccia Windows |
| E2E-04 | Scheduler | PASS | BLOCKED | 533 destinazioni e quattro motori: 16 cicli, target 16/16, 0 cambi percorso |
| E2E-05 | Preparazione sonde | PASS | BLOCKED | Il compilatore conferma le dimensioni; una dimensione errata blocca la build |
| E2E-06 | Invio | PASS | BLOCKED | setSendFailure separa timeout, errore locale e destinazione irraggiungibile; file identico alla baseline |
| E2E-07 | Ricezione | PASS | BLOCKED | Allo scadere del timeout l'API ritorna e l'handle viene chiuso: le risposte tardive sono scartate da Windows, i duplicati ignorati |
| E2E-08 | Parsing | PASS | BLOCKED | IcmpSendEcho restituisce il buffer già elaborato: IcmpParseReplies non viene chiamata; esiti distinti nei test |
| E2E-09 | Matching | PASS | BLOCKED | Nessun campione attribuito ad altra sessione; indirizzi diversi allo stesso TTL separati |
| E2E-10 | Classificazione | PASS | BLOCKED | Errore locale = ciclo ignoto; router silenzioso non è perdita del target |
| E2E-11 | Temporizzazione | PASS | BLOCKED | RTT nativo in ms interi; il ritardo dello scheduler è misurato a parte |
| E2E-12 | Statistiche | PASS | BLOCKED | Tutti i casi esatti; perdita iniziale presente dopo 20.000 sonde; perdita casuale 1-50% contabilizzata per intero |
| E2E-13 | Concorrenza | PASS | BLOCKED | Race detector pulito; isolato 42/44, insieme 43/43 |
| E2E-14 | Backend e API | PASS | BLOCKED | 98 endpoint, 0 incompatibilità, solo campi aggiunti |
| E2E-15 | Frontend | PASS | BLOCKED | 38 controlli superati, 12 regressioni superate |
| E2E-16 | Persistenza | PASS | BLOCKED | Dopo kill -9 righe illeggibili: 0; rollback PASS |
| E2E-17 | Risorse | PASS | BLOCKED | 24 minuti: RAM 294-349 MB, thread 8-8, handle 10-11, CPU media 3,7% |
| E2E-18 | Resilienza | PASS | BLOCKED | Errori locali senza effetto sul Loss; riavvio regolare |

## 10. Full Engine Audit — WinMTR IPv6

Stessa correzione di WinMTR IPv4, verificata separatamente con indirizzi IPv6 e con lo stesso esito numerico.

| Fase | Contenuto | Logica | Windows | Osservato |
|---|---|---|---|---|
| E2E-01 | Inizializzazione | PASS | BLOCKED | Avvio e arresto regolari, codice di uscita 0 |
| E2E-02 | Risoluzione destinazione | PASS | BLOCKED | 0 risposte di un'altra famiglia IP |
| E2E-03 | Routing e interfaccia | NOT TESTED | BLOCKED | Non eseguito: nessuna interfaccia Windows; zone fe80::/10 non accettate (RES-F2-01) |
| E2E-04 | Scheduler | PASS | BLOCKED | 533 destinazioni e quattro motori: 22 cicli, target 22/22, 0 cambi percorso |
| E2E-05 | Preparazione sonde | PASS | BLOCKED | Il compilatore conferma le dimensioni; una dimensione errata blocca la build |
| E2E-06 | Invio | PASS | BLOCKED | setSendFailure separa timeout, errore locale e destinazione irraggiungibile; file identico alla baseline |
| E2E-07 | Ricezione | PASS | BLOCKED | Allo scadere del timeout l'API ritorna e l'handle viene chiuso: le risposte tardive sono scartate da Windows, i duplicati ignorati |
| E2E-08 | Parsing | PASS | BLOCKED | Indirizzo a 26 byte, stato a 28, RTT a 32; esiti distinti nei test |
| E2E-09 | Matching | PASS | BLOCKED | Nessun campione attribuito ad altra sessione; indirizzi diversi allo stesso TTL separati |
| E2E-10 | Classificazione | PASS | BLOCKED | Errore locale = ciclo ignoto; router silenzioso non è perdita del target |
| E2E-11 | Temporizzazione | PASS | BLOCKED | RTT nativo in ms interi; il ritardo dello scheduler è misurato a parte |
| E2E-12 | Statistiche | PASS | BLOCKED | Tutti i casi esatti; perdita iniziale presente dopo 20.000 sonde; perdita casuale 1-50% contabilizzata per intero |
| E2E-13 | Concorrenza | PASS | BLOCKED | Race detector pulito; isolato 40/40, insieme 40/40 |
| E2E-14 | Backend e API | PASS | BLOCKED | 98 endpoint, 0 incompatibilità, solo campi aggiunti |
| E2E-15 | Frontend | PASS | BLOCKED | 38 controlli superati, 12 regressioni superate |
| E2E-16 | Persistenza | PASS | BLOCKED | Dopo kill -9 righe illeggibili: 0; rollback PASS |
| E2E-17 | Risorse | PASS | BLOCKED | 24 minuti: RAM 294-349 MB, thread 8-8, handle 10-11, CPU media 3,7% |
| E2E-18 | Resilienza | PASS | BLOCKED | Errori locali senza effetto sul Loss; riavvio regolare |

## 11. Verifiche specialistiche WinMTR IPv6

Dettaglio in `WINMTR_IPV6_TEST_MATRIX.csv`. Superati in simulazione progressione degli hop, distinzione fra Echo Reply e Time Exceeded, hop silenziosi, percorsi variabili e 16 sessioni miste. Le dimensioni delle strutture x64 sono controllate dal compilatore. Da eseguire su Windows: Hop Limit applicato dal driver, confronto con `tracert -6`, NIC, VPN e Tailscale.

## 12. Matrice end-to-end delle 18 fasi

`NETWORK_TEST_MATRIX.csv` contiene per ogni motore e fase tre esiti: logica, Windows e aggregato. Logica: 17 fasi su 18 PASS per ciascun motore; E2E-03 (routing e interfaccia) è NOT TESTED. Windows: tutte BLOCKED. L'aggregato di ogni fase è quindi BLOCKED.

## 13. Test simultanei dei quattro motori

SIMULATO, programma reale, 45 secondi per prova. Con almeno 250 destinazioni il programma impone 30 secondi di intervallo, come la baseline.

| Prova | Motore | Previste | Inviate | Risposte | Note |
|---|---|---|---|---|---|
| quattro motori, 200 destinazioni | ICMP IPv4 | 900 | 900 | 893 | 7 timeout, 0 saltate |
| quattro motori, 200 destinazioni | ICMP IPv6 | 900 | 900 | 895 | 5 timeout, 0 saltate |
| quattro motori, 200 destinazioni | WinMTR IPv4 | 43 cicli | 43 | 43 | 0 cambi percorso |
| quattro motori, 200 destinazioni | WinMTR IPv6 | 40 cicli | 40 | 40 | 0 cambi percorso |
| quattro motori, 380 destinazioni | ICMP IPv4 | 285 | 284 | 284 | 0 timeout, 0 saltate |
| quattro motori, 380 destinazioni | ICMP IPv6 | 285 | 286 | 286 | 0 timeout, 0 saltate |
| quattro motori, 380 destinazioni | WinMTR IPv4 | 20 cicli | 20 | 20 | 0 cambi percorso |
| quattro motori, 380 destinazioni | WinMTR IPv6 | 16 cicli | 16 | 16 | 0 cambi percorso |
| quattro motori, 533 destinazioni | ICMP IPv4 | 400 | 398 | 398 | 0 timeout, 0 saltate |
| quattro motori, 533 destinazioni | ICMP IPv6 | 399 | 400 | 399 | 1 timeout, 0 saltate |
| quattro motori, 533 destinazioni | WinMTR IPv4 | 16 cicli | 16 | 16 | 0 cambi percorso |
| quattro motori, 533 destinazioni | WinMTR IPv6 | 22 cicli | 22 | 22 | 0 cambi percorso |

Nessuna risposta attribuita a un'altra famiglia o sessione. Sotto carico WinMTR rallenta per lasciare spazio all'ICMP.

## 14. False Packet Loss e accuratezza RTT

- Timeout, errori locali, DNS e sonde mai inviate restano separati: 3.600 esiti su 3.600 sonde, ognuna chiusa una sola volta.
- Un router silenzioso o un percorso che cambia lunghezza non genera perdita del target: 11 scenari verificati, con e senza perdite reali.
- Un RTT di 0 ms è una misura valida. Prima veniva trattato come assente in alcune medie e nella GUI (BUG-F2-0005 e 0006).
- NON VERIFICATO: confronto con `ping` e `tracert`.

## 15. Verifica delle API di parsing ICMP IPv4

NOC Atlas usa soltanto `IcmpSendEcho`, che restituisce il buffer già elaborato. `IcmpParseReplies` non viene chiamata, come richiede la documentazione Microsoft. `IcmpSendEcho2` ed `IcmpSendEcho2Ex` non sono usate. Il motore legge indirizzo, stato e RTT, che hanno la stessa posizione nelle strutture a 32 e 64 bit; delle opzioni imposta soltanto il TTL, al primo byte.

## 16. Risoluzione temporale effettiva delle sorgenti RTT

| Motore | Sorgente | Risoluzione |
|---|---|---|
| ICMP IPv4, WinMTR IPv4 | `RoundTripTime` di `ICMP_ECHO_REPLY` | 1 ms intero |
| ICMP IPv6, WinMTR IPv6 | `RoundTripTime` di `ICMPV6_ECHO_REPLY` | 1 ms intero |

I decimali compaiono solo in medie e jitter, che sono calcoli su più misure. Il ritardo dello scheduler è misurato a parte e non entra nell'RTT.

## 17. Zero Data Manipulation e conservazione delle anomalie

| Prova | Esito |
|---|---|
| 10.000 sonde con 0 / 500 / 2.000 / 10.000 perdite, per ogni motore | esatte |
| 1 perdita su 1.000, 2.000, 10.000 e 100.000 | visibile in contatori, API, CSV e report |
| Perdita alla prima sonda, poi 20.000 risposte | presente fino alla fine |
| Perdita casuale 1, 10, 30, 50% verso il target WinMTR | mostrata = reale |

Con perdita del 50% possono comparire cambi percorso apparenti: dieci cicli consecutivi senza risposta a quel TTL sono indistinguibili da un percorso più lungo. Le sonde interessate sono riportate come non attribuite, non nascoste.

## 18. Contatori cumulativi e integrità numerica

Contatori interni a 64 bit senza segno. Provati a 2³², 2⁵³−1 e 2⁶⁴−1 senza overflow né azzeramenti. JSON e JavaScript restano esatti fino a 2⁵³−1, circa 285 milioni di anni a una sonda al secondo.

## 19. Benchmark e ottimizzazioni

Mediana di cinque ripetizioni alternate, stessi dati e stesso carico. Minimi e massimi sono in `BENCHMARK.csv`.

| Metrica | Baseline | Nuova | Soglia |
|---|---|---|---|
| CPU dashboard, 380 destinazioni, 1 browser (%) | 3,93 | 4,13 | +10% o +1 punto |
| CPU Live Monitor, 380 / 1 (%) | 2 | 2,07 | +10% o +1 punto |
| CPU dashboard, 533 / 4 browser (%) | 14,73 | 13,53 | +10% o +1 punto |
| CPU Live Monitor, 533 / 4 (%) | 10,33 | 10,33 | +10% o +1 punto |
| Avvio con storico, 380 (s) | 1,36 | 1,41 | +10% o +0,2 s |
| Avvio con storico, 533 (s) | 1,85 | 1,8 | +10% o +0,2 s |
| API aggiornamenti live, 533 (ms) | 7,02 | 6,21 | +10% o +5 ms |
| API riepilogo operativo (ms) | 6,67 | 6,43 | +10% o +5 ms |
| API grafico 24 ore (ms) | 2,68 | 2,61 | +10% o +5 ms |
| RAM massima, uso normale, 533 (MB) | 392 | 396 | +5% |

Tutte le differenze sono entro le soglie e dentro la variabilità delle prove: non è un miglioramento da dichiarare. Con intervalli misti (80 destinazioni a 5, 7, 12 e 30 s, per 120 s) la nuova build invia 1.110 sonde contro 1.051, su 1.103 attese.

**Fotogrammi in Chrome, 533 destinazioni** (rendering software, senza GPU)

| Vista | Baseline, mediana / p99 ms | Nuova, mediana / p99 ms | Oltre 50 ms, prima / dopo |
|---|---|---|---|
| dashboard | 16,7 / 16,8 | 16,7 / 16,8 | 0 / 0 |
| latency | 16,7 / 16,8 | 16,7 / 16,8 | 0 / 0 |
| mtr | 16,7 / 16,8 | 16,7 / 16,8 | 0 / 0 |
| destinations | 16,7 / 16,8 | 16,7 / 16,8 | 0 / 0 |

## 20. Backend, frontend e storico

- API: 98 endpoint confrontati, nessun campo rimosso o cambiato di tipo. Sono aggiunti due indicatori di disponibilità; altri cinque campi di WinMTR compaiono solo quando servono.
- GUI: 38 controlli su 38 in Chrome su entrambe le build. Desktop, telefono e tablet emulati confrontati a vista.
- Storico: passaggio nuova → baseline → nuova sugli stessi dati, configurazione identica e nessuna riga illeggibile.
- Dopo un arresto brusco: 380 destinazioni ritrovate, 0 righe illeggibili.

## 21. Security Assessment

VERIFICATO sul programma in esecuzione, solo in loopback, su baseline e nuova build:

| Controllo | Esito |
|---|---|
| 234 chiamate senza accesso su tutte le rotte protette | tutte respinte |
| Sola lettura: 117 rotte in scrittura | tutte respinte |
| Origine diversa e Origin null | respinti |
| Percorsi verso file esterni, opzioni e metacaratteri nella diagnostica | respinti |
| Corpo da 80 MB | connessione chiusa |
| TLS 1.0 e 1.1 / HTTP in chiaro | rifiutati / nessun dato |
| Codice HTML nei nomi | non eseguito |
| Sessione dopo il logout | inutilizzabile |
| Tentativi di accesso ripetuti | bloccati dal sesto |
| Password in chiaro su disco | assenti |

Minacce considerate: client ostili nella LAN o nella tailnet, siti malevoli aperti nello stesso browser, file importati, utente locale. Non coperti qui: permessi NTFS, caricamento delle DLL, firewall reale.

## 22. Antivirus, VirusTotal e falsi positivi

NON VERIFICATO. Nessun file e nessun hash è stato inviato o consultato: serve la tua autorizzazione. Defender e SmartScreen richiedono Windows. L'EXE non è firmato, non è compresso e non contiene offuscamento; SmartScreen può mostrare un avviso di reputazione.

## 23. Compatibilità e stabilità Windows

| Ambiente | Stato |
|---|---|
| Windows 10 e 11, hardware reale o macchina virtuale | NOT TESTED |
| Formato PE x64, ASLR, DEP, versione 1.0.0 | VERIFICATO sul file |
| Laboratorio Linux, 380 destinazioni e WinMTR | 24 minuti: RAM 294-349 MB, thread 8-8, handle 10-11, CPU media 3,7% |

## 24. Regressioni e limitazioni

Nessuna regressione nota. Una differenza visibile è voluta: dove prima leggevi 0,0% puoi ora leggere 0,01% oppure N/D, e il Loss di WinMTR può risultare più alto perché prima era sottostimato.

Prima di sostituire la baseline servono su Windows: avvio, confronto dei quattro motori con `ping` e `tracert`, LAN, prova di 24 ore. Usa una **copia** della cartella `data`.

## 25. Matrice dei 23 Quality Gate

Lo stato di ogni gate deriva dai sottocontrolli con la regola FAIL → BLOCKED → NOT TESTED → PASS. Requisito, ambiente, procedura, atteso, osservato, evidenza e limiti sono in `QUALITY_GATE.csv`.

| Gate | Oggetto | Sottocontrolli | Esito |
|---|---|---|---|
| QG-01 | Integrità e provenienza baseline | Hash di ZIP, EXE e archivi Go: **PASS**; Ricompilazione della baseline: **PASS** | **PASS** |
| QG-02 | Inventario e audit file-by-file | Inventario completo: **PASS**; Logica Go e app.js: **PASS**; CSS regola per regola: **NOT TESTED**; Script storici di packaging: **NOT TESTED** | **NOT TESTED** |
| QG-03 | Architettura e copertura SOURCE | Percorso motore-API-GUI-storico: **PASS**; Riferimenti fra HTML, JS e API: **PASS**; Copertura CSS completa: **NOT TESTED** | **NOT TESTED** |
| QG-04 | Advanced Bug Hunting e correzioni | Riproduzione prima della correzione: **PASS**; Regressioni permanenti: **PASS**; Causa radice e priorità: **PASS** | **PASS** |
| QG-05 | Security Assessment e Remediation | Prove dinamiche in loopback: **PASS**; Vulnerabilità trovate e corrette: **PASS**; Permessi NTFS, DLL e firewall reali: **BLOCKED** | **BLOCKED** |
| QG-06 | ICMP IPv4 - Full Engine Validation | Logica, 17 fasi su 18: **PASS**; Routing e interfaccia: **NOT TESTED**; EXE finale su Windows: **BLOCKED** | **BLOCKED** |
| QG-07 | ICMP IPv6 - Full Engine Validation | Logica, 17 fasi su 18: **PASS**; Routing, link-local e zone: **NOT TESTED**; EXE finale su Windows: **BLOCKED** | **BLOCKED** |
| QG-08 | WinMTR IPv4 - Full Engine Validation | Logica, 17 fasi su 18: **PASS**; Routing e interfaccia: **NOT TESTED**; EXE finale su Windows: **BLOCKED** | **BLOCKED** |
| QG-09 | WinMTR IPv6 - Full Engine & Advanced Validation | Logica, 17 fasi su 18: **PASS**; Matrice specialistica, parte simulabile: **PASS**; EXE finale su Windows e tracert -6: **BLOCKED** | **BLOCKED** |
| QG-10 | Zero Data Manipulation | Conservazione delle perdite e perdite minime: **PASS**; Contatori a 64 bit: **PASS**; Percentuali, 0 distinto da valore piccolo: **PASS**; Integrità fino alla GUI e allo storico: **PASS**; RTT nativo su Windows reale: **BLOCKED** | **BLOCKED** |
| QG-11 | Backend, API, scheduler e concorrenza | Contratti API: **PASS**; Scheduler: **PASS**; Race detector: **PASS** | **PASS** |
| QG-12 | Frontend e GUI responsive | 38 controlli in Chrome, desktop: **PASS**; Telefono e tablet emulati, confronto visivo: **PASS**; Dispositivi reali, Edge e Firefox: **NOT TESTED** | **NOT TESTED** |
| QG-13 | Grafici, screenshot ed esportazioni | Renderer identico: **PASS**; Screenshot singoli e multipli: **PASS**; Esportazioni: **PASS** | **PASS** |
| QG-14 | Storico e configurazioni | Lettura nei due versi: **PASS**; Durata di conservazione: **PASS** | **PASS** |
| QG-15 | Integrità dati, recovery e rollback | Arresto brusco: **PASS**; Nuova, baseline, nuova: **PASS** | **PASS** |
| QG-16 | Autenticazione, autorizzazioni e HTTPS | 234 chiamate anonime respinte: **PASS**; Sola lettura: 117 rotte di scrittura respinte: **PASS**; TLS 1.2/1.3 soltanto, nessun dato in HTTP: **PASS**; Limite ai tentativi: **PASS** | **PASS** |
| QG-17 | Vulnerabilità, dipendenze, antivirus, VirusTotal, supply chain | Dipendenze e toolchain: **PASS**; Scansione CVE con govulncheck: **BLOCKED**; Defender e SmartScreen: **BLOCKED**; VirusTotal: **NOT TESTED** | **BLOCKED** |
| QG-18 | CPU, RAM e risorse native | CPU, RAM, avvio e API: **PASS**; Prova prolungata: **PASS**; Handle e thread di Windows: **BLOCKED** | **BLOCKED** |
| QG-19 | Fluidità, lag e microstuttering | Fotogrammi in Chrome: **PASS**; GPU e refresh rate reali: **NOT TESTED** | **NOT TESTED** |
| QG-20 | Compatibilità Windows e hardware | Formato PE x64: **PASS**; Esecuzione su Windows 10 e 11: **BLOCKED** | **BLOCKED** |
| QG-21 | Stress test e stabilità prolungata | 200/380/533 destinazioni, 1 e 4 browser: **PASS**; Durata in laboratorio: **PASS**; 24 ore su Windows: **BLOCKED** | **BLOCKED** |
| QG-22 | Zero Regression e componenti protetti | Renderer e style.css: **PASS**; Invarianti INV-01...INV-16: **PASS**; Regressioni incrociate dei motori: **PASS**; Confronto con la baseline su Windows: **BLOCKED** | **BLOCKED** |
| QG-23 | Coerenza SOURCE/EXE, packaging ed esecuzione finale | Due build indipendenti identiche: **PASS**; Ricompilazione dallo ZIP estratto: **PASS**; Manifest interni ed esterni: **PASS**; Avvio dell'EXE distribuito: **BLOCKED** | **BLOCKED** |

## 26. Build ID, toolchain e checksum

| Voce | Valore |
|---|---|
| Build ID | `engineering-audit-f2-20261231` |
| Compilatore | Go 1.27.5 linux/amd64 → windows/amd64, `CGO_ENABLED=0`, `GOTOOLCHAIN=local` |
| Comando | `go build -trimpath -buildvcs=false -ldflags=-H=windowsgui -o NOCAtlas.exe .` |
| GOFLAGS, GOEXPERIMENT, build tag | vuoti |
| NOCAtlas.exe | 15.586.816 byte, `5b45aad647372e48cc39209239051e543ddcc2306fdc82590ce0f06df69847af` |
| NOCAtlas_DEBUG.exe (solo SOURCE) | `c19bb0fa32f166b9efc4ab07ad686c5118eb63d141a22a7beeb4f2e37e3e61c6` |

Due compilazioni indipendenti sono identiche. La toolchain non è cambiata rispetto alla baseline: la differenza fra i due EXE dipende solo dal SOURCE. Gli hash dei due ZIP sono nel manifest esterno.

## 27. Stato ufficiale della build

**BUILD CANDIDATA.** QG-06, QG-07, QG-08, QG-09, QG-10 e QG-22 devono essere PASS per la validazione e oggi sono BLOCKED per la sola parte Windows. Conserva la build del 26/12/2026 come riferimento e per il rollback.
