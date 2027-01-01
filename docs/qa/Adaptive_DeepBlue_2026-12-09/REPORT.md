# NOC Atlas v1.0.0 Stable Portable Windows x64
## Adaptive Deep Blue — report di rilascio e confronto tecnico
**09/12/2026 — candidata compilata e verificata in laboratorio; collaudo Windows nativo ancora necessario.**

### 1. Base, integrità e perimetro
Base: archivi GUI Fluid del 30/11/2026, approvati dall'utente. Entrambi gli archivi originali hanno superato CRC e tutti i manifest SHA-256 (SOURCE 1.204 file, EXE_ONLY 163). L'intervento è stato applicato su una nuova estrazione della base; sono state selezionate e riesaminate patch tecniche già preparate, non adottato un eseguibile o un pacchetto intermedio come base. Nessun dato di produzione modificato o inviato a servizi esterni. Versione 1.0.0-stable, Go 1.27.4 fornito dall'utente, CGO disabilitato, Windows AMD64 GUI, trimpath. L'identificativo descrittivo di questa consegna è Adaptive Deep Blue, non un nuovo numero di versione.

EXE SHA-256: `2db2823e4dd13786e2d56ce08fbd3bd460623c42bd446d8833d9e3fce1b53ceb` (15.348.736 byte). Due compilazioni GUI consecutive identiche. Debug solo nel SOURCE: `03323a08d7904be362e52a9219b0d1e8c1d185bb0109b96e94e93e3ef6aa810a`. Compilazione incrociata Linux → Windows x64, non esecuzione nativa. EXE PE32+ AMD64, sottosistema GUI, ASLR/NX e VERSIONINFO presenti; Authenticode assente. I 27 file web sono presenti nell'EXE con contenuto identico. Il segmento drawPrecisionChart fino a parsePrecisionRange esclusa è identico alla GUI Fluid; SHA-256 `3b50322e121d071a201513e1c40f01395108002b15cddb1857dee8aaa37978c5`. Il precedente hash storico del segmento più ampio non è confrontabile come hash del solo renderer, poiché include anche funzioni WinMTR oggetto di correzione. CSS originale preservato come prefisso byte per byte; aggiunte isolate al nuovo tema. Nessun cambiamento ai file del motore di rete o di autenticazione; il backend core contiene le correzioni statistiche concordate. Launcher, data e tools EXE_ONLY conservati.

### 2. Interventi ICMP e WinMTR (A01–A10)
1. **A01 — finestre e uptime ICMP.** Riepiloghi 24h/7d/30d calcolati sui campioni residenti realmente disponibili; copertura e disponibilità dichiarate. Aggregato PL ponderato con i contatori inviati/ricevuti. Non si scansiona lo storico su disco ad ogni aggiornamento: il grafico e le analisi su disco mantengono il proprio percorso. Beneficio: etichette più veritiere senza scansioni costose. Limite: non è un aggregato completo su disco per ogni scheda dashboard; se RAM copre meno della finestra, si dichiara tale copertura. Rischio medio per semantica delle schede, da verificare su storico reale.
2. **A02 — soglie operative.** RTT frazionario confrontato con soglia configurata; health score rapportato alla soglia del target; spiegazione della distinzione tra soglia operativa e baseline grafica. Beneficio: meno incoerenze di arrotondamento e di penalizzazione rispetto alla configurazione. **Parziale:** non è stata imposta una nuova baseline automatica al backend; destinazioni lontane con soglie non adeguate possono ancora risultare degradate. Valutare soglie per singolo target su dati reali. Rischio medio per classificazioni esistenti.
3. **A03 — Current ICMP.** N/D quando la misurazione corrente non è valida, in pausa o in errore; ultimo RTT valido conservato per gli usi appropriati. Beneficio: non presentare una misura storica come corrente. Rischio basso-medio per display durante transizioni.
4. **A04 — Jitter zero.** Zero valido distinto da dato assente, senza alterare renderer. Beneficio: niente fallback improprio a finestre differenti. Rischio basso.
5. **A05 — continuità WinMTR End-to-End.** Contatori cumulativi per sessione e per target, indipendenti dal TTL finale; al massimo un esito per ciclo completato. Se il traceroute non raggiunge il target, probe diretto ICMP con hop limit 255, sotto il semaforo e throttling esistenti; timeout diretto contabilizzato, errore locale/non attribuibile distinto. Nessun probe aggiuntivo per i cicli con risposta finale. Beneficio: statistiche continue, senza azzeramento al variare del TTL e senza dedurre perdita end-to-end da un hop intermedio silenzioso. **Trade-off:** nei cicli anomali il probe aggiuntivo può aumentare durata e traffico, pur conservando gli intervalli configurati. Rischio medio-alto da misurare su Windows IPv4/IPv6, soprattutto target irraggiungibili. I dati precedenti al riavvio non vengono ricostruiti.
6. **A06 — hop storici.** Hop oltre il finale confermato distinti dal percorso corrente, N/D e non usati nella classificazione corrente. Le righe storiche restano disponibili. Beneficio: interpretazione meno ambigua. Rischio medio se il percorso fluttua rapidamente.
7. **A07 — jitter medio WinMTR.** Media delle differenze assolute tra RTT successivi validi nello stesso ciclo di osservazioni contigue, continuità interrotta da timeout/esito ignoto. Beneficio: media reale della sessione anziché ultima variazione. Formula Route Health conservata, alimentata dai nuovi dati. Rischio medio per confronto con statistiche precedenti.
8. **A08 — variazioni e timestamp percorso.** Rilevazione di variazioni IP e TTL finale osservato, timestamp effettivo mostrato. Beneficio: informazioni temporali coerenti. Limite: sono variazioni osservate, non prova di un reale cambio di routing; ECMP e risposte intermittenti possono generare più eventi. Non introdotto un algoritmo di conferma probabilistica. Rischio medio.
9. **A09 — Hop Peggiore.** Esclusione degli hop filtrati, storici o senza probe dalla selezione. Beneficio: non penalizzare automaticamente un hop che non risponde ma inoltra traffico. Rischio basso-medio.
10. **A10 — durata WinMTR.** Durata congelata allo stop anche per più target. Beneficio: statistiche temporali coerenti. Rischio basso.

Nota: le esportazioni testuali preesistenti WinMTR possono ancora rappresentare uno zero quando non sono presenti campioni (GUI N/D); semantica dell'export da approfondire. Nessuna riscrittura generale del motore, nessun cambio delle frequenze configurate dei probe o del polling Live. Test deterministici IPv4/IPv6 sui contatori e sulle transizioni non equivalgono a test reali delle API ICMP Windows.

### 3. Deep Blue (B01–B04)
Tema aggiuntivo indipendente selezionabile, senza eliminare NOC Command Center/Hybrid, Dark, Light o Auto. Palette attenuata coerente con l'anteprima approvata: sfondo #0C1828, #0E1D32, #162544; sidebar #0D2137, #1B354F; pannelli #142337; schede #172B40; input #101E30; bordi #2C4259; primario #2D619A; focus #63AFCB; attivo #477EAB; hover #294963; testo #E4ECF6/#BCCDE1. Nessuna nuova libreria, nessuna animazione aggiunta. Si usa la base Hybrid con overlay isolato e identificativo deepblue. Nessun cambio automatico della preferenza; selezione locale esplicita persistente, supporto salvataggio backend; revisione cache PWA. Screenshot batch: 4 temi × 2 scale × 2 riempimenti = 16 varianti. Grafico canvas Deep Blue e Hybrid identici pixel per pixel nelle quattro combinazioni della fixture. La palette è una traduzione CSS dell'anteprima, non una riproduzione fotografica pixel per pixel dell'interfaccia generata. Il test copre le superfici della fixture, non tutte le finestre su tutti i browser. Rischio medio: eredità CSS, cache, preferenze, rendering ed esportazioni nei browser non testati.

### 4. Fluidità e reattività (C01–C07)
1. **C01/C03 — liste virtualizzate e scroll.** Riutilizzo del DOM e delle righe invariate; accorpamento delle richieste rAF già pendenti, mantenimento dello scroll passivo nativo. Nessun ciclo continuo o refresh forzato. Beneficio misurato nel benchmark isolato (vedi sotto). Rischio medio: chiavi, riordinamento, righe variabili e selezioni, verificati nella fixture.
2. **C02 — DOM selettivo.** Riutilizzo dei blocchi invariati di intestazione ed eventi; non modificato indiscriminatamente renderDetail, in assenza di profiling giustificativo. Beneficio: meno mutazioni inutili. Rischio basso-medio: dati obsoleti; test dei cambi di contenuto.
3. **C04 — responsive.** Workaround di viewport/orientamento conservati, senza accorpamenti rischiosi non dimostrati. Rischio di regressione elevato per rimozione; decisione conservativa coerente con i risultati misti.
4. **C05 — touch.** Scroll, inerzia e listener nativi conservati; miglioramento indiretto dalla riduzione del lavoro DOM. Nessun controller artificiale. Rischio ridotto, test reali touch ancora necessari.
5. **C06 — report WinMTR.** Deduplicazione per target delle richieste in volo, esclusione delle risposte obsolete, cleanup in caso di timeout. Intervallo periodico invariato. Beneficio: meno lavoro concorrente e meno risposte superate. Rischio medio in cambi rapidi di target; prova JS dedicata superata.
6. **C07 — filtri e ricerca.** Azioni esplicite bypassano il throttle Live di 900 ms, debounce ricerca 190 ms conservato. Beneficio: risposta ai comandi più tempestiva senza aumentare il polling. Rischio basso-medio sotto carico intenso.

### 5. Verifiche realmente eseguite
- go test ./... (4 pacchetti, Linux): PASS; go test -race ./...: PASS; go vet Linux e cross Windows: PASS. Test core aggiunti per finestre residenti, tema, TTL 12→13→12, IPv4/IPv6 sintetici, isolamento target, timeout/esiti ignoti/jitter/stop.
- 17 suite JS: PASS (15 precedenti + 2 nuove). Aggiornati identificativi cache e fixture helper delle suite precedenti, senza eliminare le relative asserzioni. Test grafico, autenticazione HTTPS, layout, screenshot e scale 1000/2000 inclusi.
- Due compilazioni GUI Windows x64 con Go 1.27.4: identiche. Compilato anche DEBUG nel SOURCE. Verifica statica del PE e delle risorse web. Nessun test nativo Windows.
- Chromium 144 headless Linux: 5 viewport (desktop, smartphone V/H, tablet V/H), 24 PNG batch (16 desktop + 8 mobile) e 1 PNG manuale validi; confronto Canvas a parità di dati, scala e riempimento Deep Blue/Hybrid identico. Backend e acquisizione dati simulati: non equivale a scrittura file su Windows, a rete reale o a test di tutti i browser.
- Benchmark virtualizzato 100, 200, 300, 533, 1000, 2000 target: aggiornamento dati e ultima riga corretti. 533 target, 30 piccoli spostamenti di scroll più due modifiche: nodi aggiunti/rimossi da 62+62 a 1+1; riga invariata preservata. Mediana 1,15 ms → 0,0 ms riportati dal timer (sotto risoluzione, non tempo nullo); p95 5,5 → 0,2 ms. Caso isolato, non FPS reali.
- Benchmark UI sintetica 590 target, 5 aggiornamenti per caso; nel log r10 significa **GUI Fluid originale** e fluid significa **Adaptive Deep Blue**, non la vecchia r10. Stesso browser e fixture HTML/CSS (tema Hybrid); benchmark focalizzato sulle funzioni JS, non misura l'intera applicazione. Mediane in ms:

| Viewport | Live prima → dopo | Destinazioni prima → dopo |
|---|---:|---:|
| Desktop | 26,8 → 2,0 | 43,9 → 38,8 |
| Smartphone | 0,9 → 1,2 | 35,7 → 36,4 |
| Tablet verticale | 1,0 → 1,0 | 152,5 → 37,3 |
| Tablet orizzontale | 0,9 → 1,0 | 37,4 → 32,1 |

I tempi sono indicativi, campione ridotto e carico macchina non controllato come in laboratorio dedicato. Risultati misti, non miglioramento universale; le differenze piccole non dimostrano né escludono una regressione. La memoria JS misurata è mista; nessuna percentuale promessa di riduzione CPU/RAM/GPU/batteria. Filtri, selezione, ordinamento, rimozione e lista vuota verificati nella fixture. Le prove non costituiscono un burn-in.

### 6. Valutazione comparativa (giudizio tecnico, non punteggio strumentale)
| Aspetto | GUI Fluid | Nuova candidata | Motivo |
|---|---:|---:|---|
| SOURCE | 7,5 | 8,5 | Correzioni mirate e nuovi test |
| EXE_ONLY | 9,0 | 9,0 | Struttura e integrità preservate |
| EXE statico | 8,5 | 8,5 | PE e compilazione ripetibile, non eseguito su Windows |
| ICMP IPv4 (implementazione) | 8,5 | 9,0 | Statistiche, stato corrente, jitter |
| ICMP IPv6 (statico/sintetico) | 8,0 | 8,5 | Percorsi comuni corretti, API native non testate |
| Finestre ICMP | 7,0 | 8,5 | Copertura dichiarata, non storico completo su disco |
| Soglie operative | 6,5 | 7,5 | Miglioramento circoscritto, baseline distinta |
| WinMTR IPv4/IPv6 (implementazione) | 7,0 | 8,5 | Continuità di sessione e isolamento |
| End-to-End WinMTR | 6,0 | 8,5 | Contatori cumulativi e gestione ignoti |
| Jitter WinMTR | 6,0 | 8,5 | Media su coppie valide |
| Renderer / cromia loss | 9,5 | 9,5 | Renderer e classi cromatiche mantenuti |
| GUI e reattività | 8,8 | 9,0 | Meno lavoro DOM; risultati viewport misti |
| Sicurezza architetturale | 8,5 | 8,5 | Trasporto e autenticazione conservati; non pentest |
| Deep Blue | N/A | 8,5 | Implementato e provato nella fixture |
| Programma (provvisorio) | 7,5 | 8,3 | Benefici reali; limiti di verifica ancora presenti |

Voti non aritmetici, stima qualitativa sulla base delle prove. Prestazioni reali per singolo refresh rate, consumi, stabilità H24, Windows IPv4/IPv6, resistenza agli attacchi, antivirus, Tailscale/MagicDNS su rete reale: N/V. Non si certifica assenza di regressioni.

### 7. Collaudo ancora necessario e rollback
Usare una cartella separata e una copia di data, mantenendo GUI Fluid e backup originale intatti; chiudere la precedente istanza prima di avviare la candidata. Verificare HTTPS locale, LAN e Tailscale/MagicDNS, configurazioni/storico, export e riavvio, autostart, due sessioni WinMTR con target raggiungibili e irraggiungibili, assenza di reset statistici, 533 monitor e burn-in. Se emergono anomalie, interrompere la candidata e ripristinare insieme eseguibile e dati originali dal backup; non sovrascrivere l'installazione di riferimento.

Matrice fisica da completare: Windows, Linux, macOS, Android, iOS, iPadOS; Chromium/Chrome/Edge/Brave/Opera/Vivaldi, Gecko/Firefox, WebKit/Safari, Samsung Internet dove disponibili; notebook, smartphone, tablet V/H; 60, 75, 90, 120, 144, 165, 240, 360, 480 Hz e oltre, refresh dinamico/adattivo. La frequenza effettiva dipende da browser, OS, risparmio energetico, hardware. Nessuna promessa di FPS forzati. Misurare frame time, INP, dropped frames, RAM/CPU/GPU, batteria e confrontare stessa macchina/stesso carico. Verificare tutte le combinazioni dei temi ed esportazioni; nessuna nuova ottimizzazione indiscriminata dei workaround responsive.

### 8. File operativi e prove
Backend: internal/core/app.go, models.go, mtr_session_evidence.go, resident_history_summary.go, statistics_deepblue_test.go. Frontend: web/app.js, style.css, index.html, sw.js; test JS dedicati e adeguamento fixture/cache. Script BUILD_WINDOWS_X64.cmd esteso con le nuove suite. Evidenze e script fixture nella directory docs/qa/Adaptive_DeepBlue_2026-12-09 del SOURCE. Report presente in entrambi i pacchetti. I documenti QA precedenti sono conservati come storico, non sostituiti da nuovi risultati.
