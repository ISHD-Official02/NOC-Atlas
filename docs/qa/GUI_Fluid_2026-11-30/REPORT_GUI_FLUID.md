# NOC Atlas v1.0.0 Stable Portable — GUI Fluid
**30 novembre 2026 — candidata da collaudare.** Base esclusiva: r10 approvata. Revisioni r11/r12 escluse; archivi r10 lasciati intatti. Nome descrittivo GUI Fluid scelto per evitare ambiguità; versione ufficiale invariata.

## 1. Cause riprodotte e interventi
- `renderMonitors` ricostruiva la pagina Destinazioni anche durante Live, quando non visibile. Con 590 destinazioni, centinaia di elementi erano eliminati e ricreati inutilmente a ogni ciclo. Ora la pagina viene aggiornata quando attiva e all'ingresso tramite il percorso `switchView` già esistente.
- Il dock responsive viene nascosto dal CSS r10 quando chiuso; la r10 continuava a renderizzare la lista, leggere geometria e aggiornare lo scroll. Ora conserva l'elenco corrente nello stato e non costruisce il DOM quando chiuso; all'apertura lo renderizza sincronicamente con dati e filtri correnti. Layout, tab, gesture e classi di apertura conservati.
- Profiling del tablet verticale: `renderLatencySidebar` dominava il lavoro (~180–380 ms in singoli campioni del test), anche dopo la rimozione dell'aggiornamento della pagina nascosta. Il secondo host legacy `latencyMonitorSidebarList` è già ritagliato e invisibile dalle regole r10 Android (`android-document-scroll-r9`, `noc-responsive-live-shell`, `destination-actions-consolidated`). La virtualizzazione di questo host con altezza auto può causare costosi layout forzati. Nelle condizioni esatte di occultamento, salvo modalità screenshot, si aggiorna solo lo stato dell'elenco; nessun elemento CSS eliminato. Il dock reale conserva virtualizzazione, ricerca e selezione. Non è stato provato che ogni lag sui dispositivi fisici abbia la medesima origine.
- Liste non virtualizzate e Destinazioni: riconciliazione per ID e markup generato. Le righe identiche restano nel DOM; le righe variate sono analizzate in un unico template e inserite nell'ordine richiesto. Cache WeakMap associata agli elementi, contiene solo righe correnti, eliminata quando passa a virtuale/vuoto. Fallback ricostruzione completa per markup inatteso o duplicati. Nessun limite nuovo di righe, nessuna modifica al testo, selettori, eventi inline o ordinamenti.
- Selezione multipla: sostituita ricerca ripetuta nei monitor con Set degli ID disponibili (stesso risultato).
- Chip stato motore: modifica delle classi solo quando necessario, senza rimuovere e reinserire a ogni heartbeat la classe di stato immutata.
- Cache frontend: revisione di URL e Service Worker aggiornata, test storici allineati solo alla nuova stringa; nessuna modifica alle regole di autenticazione.

## 2. Benchmark comparativo
Chromium 144.0.7559.96 headless Linux. HTML/CSS/JS di produzione; 590 destinazioni sintetiche, 59 valori di latenza modificati per ciascuno dei cinque aggiornamenti, profilo 500+, mediana del tempo di esecuzione di renderMonitors più lettura di layout, con rAF tra campioni; throttling temporale di renderMonitors azzerato nella sola fixture per misurare il costo di ogni chiamata. API e storico sostituiti da stub per isolare il percorso delle liste. Nessun vero polling ICMP/WinMTR, nessuna misurazione di FPS durante scrolling fisico o del tempo di risposta complessivo. Viewport e dati equivalenti, senza CPU throttling; una serie di cinque campioni per combinazione, non benchmark statistico multi-run. I risultati si riferiscono al lavoro di rendering misurato e non garantiscono le stesse percentuali sul dispositivo dell'utente.

| Viewport | Sezione | r10 ms | Fluid ms | Riduzione mediana | Nodi aggiunti (5 cicli) |
|---|---|---:|---:|---:|---:|
| Tablet 800×1280 | Live (percorso liste) | 365.4 | 0.8 | 99.8% | 3020 → 20 |
| Tablet 800×1280 | Destinazioni | 178.2 | 30.4 | 82.9% | 3030 → 355 |
| Tablet 1280×800 | Live (percorso liste) | 35.3 | 0.6 | 98.3% | 3020 → 20 |
| Tablet 1280×800 | Destinazioni | 217.8 | 26.4 | 87.9% | 3030 → 355 |
| Desktop 1440×900 | Live (percorso liste) | 43.4 | 13.3 | 69.4% | 3020 → 35 |
| Desktop 1440×900 | Destinazioni | 215.1 | 38.5 | 82.1% | 3030 → 370 |
| Smartphone 390×844 | Live (percorso liste) | 231.0 | 1.3 | 99.4% | 8910 → 20 |
| Smartphone 390×844 | Destinazioni | 243.8 | 32.9 | 86.5% | 8920 → 355 |

Il numero di nodi è la somma di addedNodes nei record MutationObserver, non include tutti i discendenti di un nodo inserito; le rimozioni sono analoghe. La modalità Live nel test non comprende il renderer Canvas o il recupero storico; la nuova mediana bassa non significa che l'intero frame o ogni interazione richieda meno di 1 ms. Il benchmark parte con dock chiuso, come nel Live normale: l'apertura sposta al momento della richiesta la costruzione del dock e non è stata sottoposta a benchmark temporale. L'eventuale costo residuo sul renderer non è stato isolato; renderer non modificato. La fixture di benchmark non mantiene una cadenza temporale reale; il codice di produzione mantiene effectiveRefreshMs, effectiveHistoryRefreshMs, setRefreshTimer, heartbeat, richieste e renderHistoricalMonitor invariati.

### Metriche browser CDP, differenza cumulativa su cinque cicli (ms)
| Viewport | Sezione | TaskDuration | LayoutDuration |
|---|---|---:|---:|
| Tablet 800×1280 | Live (percorso liste) | 1885.5 → 7.7 | 906.2 → 0.0 |
| Tablet 800×1280 | Destinazioni | 1142.5 → 310.1 | 376.9 → 59.5 |
| Tablet 1280×800 | Live (percorso liste) | 197.2 → 6.1 | 19.1 → 0.0 |
| Tablet 1280×800 | Destinazioni | 1261.4 → 339.1 | 461.4 → 40.4 |
| Desktop 1440×900 | Live (percorso liste) | 238.2 → 90.8 | 29.7 → 28.2 |
| Desktop 1440×900 | Destinazioni | 1329.0 → 339.2 | 497.9 → 61.6 |
| Smartphone 390×844 | Live (percorso liste) | 1388.5 → 10.4 | 579.3 → 0.0 |
| Smartphone 390×844 | Destinazioni | 1585.2 → 237.8 | 512.4 → 48.7 |
TaskDuration è durata cumulativa delle attività del renderer osservate via CDP, **non** percentuale CPU di browser o server; non confondere con FPS. Non sono stati verificati FPS, frame time durante gesto fisico, INP o utilizzo CPU Windows. Lo script JSON riporta anche metriche grezze; non usate per attribuire percentuali non misurate.

### Snapshot heap JS CDP (MiB, fine serie; non RSS, non burn-in)
| Viewport | Sezione | r10 → Fluid |
|---|---|---:|
| Tablet 800×1280 | Live (percorso liste) | 7.90 → 11.01 |
| Tablet 800×1280 | Destinazioni | 7.47 → 11.25 |
| Tablet 1280×800 | Live (percorso liste) | 9.88 → 11.02 |
| Tablet 1280×800 | Destinazioni | 8.09 → 8.18 |
| Desktop 1440×900 | Live (percorso liste) | 9.81 → 6.92 |
| Desktop 1440×900 | Destinazioni | 6.76 → 9.01 |
| Smartphone 390×844 | Live (percorso liste) | 6.37 → 11.01 |
| Smartphone 390×844 | Destinazioni | 4.52 → 8.18 |
Valori misti e non controllati per GC: non dimostrano una riduzione stabile di RAM; le mappe di riconciliazione conservano markup e riferimenti a nodi correnti, quindi possono aumentare l'heap in alcune condizioni. Nessuna modifica alle ottimizzazioni backend della r10. Il consumo RAM/CPU di Windows, del browser e con batch estesi richiede un confronto reale.

## 3. Invarianti e verifiche grafiche
- SHA-256 renderer, segmento da drawHistoryCharts a mobileViewportMetrics: `c1734d1bc36afb4159e7979d4a9bbedc57e7ff9dbb3f7f7550b4b0f0e28e9650` (identico r10).
- SHA-256 CSS completo: `4a6c25bd44dd6a46776d214700b049eb921904fc10504d728be8c8d743fb3c73` (identico r10).
- Tutti i 71 file Go invariati. Nessun intervento su motori ICMP/WinMTR, scheduler, HTTPS, storico, aggregazione, soglie, impostazioni, formato dati.
- Nessuna modifica alle funzioni di acquisizione screenshot e del renderer; index.html cambia solo revisione URL delle risorse, sw.js solo namespace cache.
- Confronto in Chromium, stessi dati sintetici e configurazione: Canvas identici 3/3; PNG GUI delle sei schede identici pixel-per-pixel 3/3; PNG completi identici pixel-per-pixel 3/3 (1440×900, 1180×800, 384×832). Proprietà tipografiche live/clone 18/18 coincidenti per entrambe le versioni. Non prova screenshot di ogni singola configurazione o dispositivo, in particolare dock aperto con 590 monitor.
- Export: 5 layout modale, 20 PNG batch e 1 manuale generati e decodificati, test su dati sintetici e salvataggio API simulato, verifica delle configurazioni e ripristino preferenze. Non prova esportazione su disco Windows.

## 4. Test realmente eseguiti
| Verifica | Esito |
|---|---|
| Go vet Linux / Windows cross | PASS |
| Go test -count=1 ./... | PASS 4 pacchetti |
| 15 script Node preesistenti | PASS (asserzioni di revisione cache aggiornate) |
| Benchmark Chromium 4 viewport × 2 sezioni × 2 revisioni | PASS, dati JSON |
| Filtri, selezione, ordinamento, rimozione locale dalla fixture, lista vuota | PASS, 8 configurazioni |
| Conservazione identità DOM riga invariata, checkbox reale e selezione dopo update/sort | PASS, 3 viewport |
| Tap dock, aggiornamento dati aperto/chiuso, rotazione e scroll programmatico | PASS, 12 configurazioni (9 tablet + 3 smartphone) |
| Canvas, screenshot e tipografia | PASS, 3 coppie di risoluzioni |
| 20 PNG batch + 1 manuale | PASS in fixture |
| Compilazione Go 1.27.4 Windows x64 GUI, debug nel SOURCE | PASS |
| Seconda compilazione GUI indipendente nel percorso di output | PASS, byte identici |
| Browser fisici, Gecko/WebKit, Windows x64 runtime, monitoraggio reale, burn-in | NON ESEGUITI |

Il primo tentativo del test dock da smartphone con UA desktop non simulava la stessa configurazione Android del test r10: fallita la specifica asserzione scroll; ripetuto con UA Android esplicito, superato. Analogo adeguamento della fixture di identità nodo da tablet: UA tablet desktop e percorso switchView reale; test superato. Nessun cambio a CSS o algoritmo responsive per forzare l'esito. Il primo batch di screenshot ha raggiunto il riepilogo dei 20 PNG ma il controllo pixel Python è andato in timeout; rieseguito con controllo numerico equivalente NumPy, completato con successo. Nessun test nativo dei marchi Chrome, Edge, Samsung Internet, Opera, Brave o Vivaldi: solo motore Chromium disponibile; compatibilità Blink simulata, non equivalente alla verifica su tali browser. Gecko/Firefox e WebKit/Safari (incluso iOS/iPadOS) non disponibili. Nessuna nuova verifica end-to-end via backend HTTPS reale. Non è stato possibile attribuire tutti i micro-scatti a un unico collo di bottiglia. Non rivendico assenza assoluta di regressioni.

## 5. Compilazione e distribuzione
Go fornito 1.27.4: hash del binario go estratto uguale a quello in tar.gz: `de0ae3e082ce7599eae4fb69fa2ef1e43b8f31ffd3fce62cdf81930aa9005050`. Comando reale: `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 GOTOOLCHAIN=local go build -trimpath -buildvcs=false -ldflags=-H=windowsgui -o NOCAtlas.exe .`. PE32+ Windows GUI x86-64, go version -m conferma GOOS windows, GOARCH amd64, CGO 0. Seconda compilazione output differente con cmp identico. SHA-256 EXE: `51cadf280316579b06b4223c79681e305303156a55493072e41b107fc6a9973c`. Debug solo nel SOURCE. Versione 1.0.0 Stable, struttura portable invariata. SHA-256 della r10 SOURCE `de661ae7e1ef3d5eabaaf1879150b93bea83d2a45acf4c91449f49bc3b4ea757`, EXE_ONLY `9f0ea8db8c2b8df897988d294e8e519f2acf26d27e0d398d068cd642423dcc67`. Non sono utilizzate le r11/r12.

## 6. Valutazione comparativa motivata (giudizio tecnico, non punteggi strumentali)
| Ambito | r10 con lag | Fluid candidata | Motivazione / limite |
|---|---:|---:|---|
| Percorso liste Live su tablet | 5 | 9 | Costi eliminati misurati; tablet reale da verificare |
| Percorso liste Live desktop | 7 | 9 | Minore lavoro DOM misurato |
| Percorso liste Live smartphone | 5 | 9 | Aggiornamenti senza lavoro invisibile; apertura dock differita |
| Gestione Destinazioni | 6 | 9 | Riconciliazione DOM, filtri e selezione verificati |
| Reattività GUI complessiva | 6 | 8 | Miglioramento circoscritto, non INP/FPS reale |
| Layout e aspetto GUI | 9.5 | 9.5 | CSS identico e confronti grafici; collaudo fisico da ripetere |
| Atlas Signal Master | 9.8 | 9.8 | Codice e Canvas identici nei test |
| Frequenza Live/tooltip | 9.7 | 9.7 | Funzioni invariate; non un nuovo collaudo Live prolungato |
| Screenshot e font | 9.5 | 9.5 | 21 PNG di prova e 3 confronti identici |
| Backend, ICMP IPv4/IPv6, WinMTR IPv4/IPv6 | non rivalutato | invariato | 71 Go identici, 4 pacchetti test; nessuna nuova misurazione di rete |
| Scheduler, precisione, storico/downsampling, impostazioni, sicurezza | non rivalutato | invariato | codice preservato, non nuova certificazione |
| RAM/CPU complessive e stabilità prolungata | non misurate | non misurate | heap transitorio misto; nessun burn-in Windows |
| Compatibilità browser | 9.3 | non rivalutata | Chromium simulato, altri engine non collaudati |
| Distribuzione e integrità | 9.8 | 9.8 | PE verificato, hash e compilazione ripetibile |
| Prevenzione regressioni | 9.6 | 9 | Invarianti e fixture positive; candidata non validata sul campo |

Giudizio complessivo provvisorio: 8,8/10 per l'intervento; non sostituisce il precedente giudizio complessivo della r10, che rimane riferimento operativo finché la candidata non supera il collaudo. Non attribuisco un nuovo voto numerico al backend o alla sicurezza sulla base del solo fatto che il codice non sia cambiato.

## 7. Collaudo e rollback
Conservare r10 e dati. Estrarre la candidata in una nuova cartella, verificare SHA-256, copiare data soltanto a programma arrestato; non sovrascrivere l'originale. Avviare una sola istanza. Confrontare con r10 a stesso numero di destinazioni, periodo, tema, browser e rete. Tablet: Chrome, Edge e Samsung Internet entrambi gli orientamenti, scroll, navigazione, apertura/chiusura dock, ricerca e selezione, Live/Hover e screenshot; poi smartphone/desktop, Firefox/Safari quando disponibili. Misurare frame time, Long Tasks, CPU/RAM processo e browser in sessione prolungata, anche WinMTR simultaneo e batch estesi. Se emerge un problema, conservare video e dati del profilo e ritornare alla r10 a candidata arrestata. La candidata non è promossa automaticamente a riferimento stabile.

## 8. Evidenze e riproducibilità
Evidenze sintetiche allegate. Per rieseguire da Linux con Chromium `/usr/bin/chromium`, Python, Playwright, bs4, Pillow, NumPy: impostare `ATLAS_SOURCE` alla radice del nuovo SOURCE estratto e `ATLAS_R10_APP` al file web/app.js originale estratto dalla r10; dalla cartella evidenze lanciare benchmark.py, regression.py, list_identity.py, capture_test.py, compare.py. Sono test fixture, non un server reale. I vecchi report r10 sono conservati come documentazione storica. I report non includono dati di monitoraggio privati.
