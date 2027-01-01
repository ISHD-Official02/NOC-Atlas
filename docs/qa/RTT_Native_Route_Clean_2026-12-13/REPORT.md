# NOC Atlas v1.0.0 Stable Portable Windows x64
## RTT Native — Route Clean | 13/12/2026

**Stato:** candidata compilata e verificata in laboratorio; collaudo Windows nativo e dispositivi fisici ancora necessario. Versione ufficiale invariata: 1.0.0-stable. Nome Route Clean scelto come identificativo della build, non nuova versione semantica. Base esclusiva: RTT Native / Adaptive Deep Blue fornita dall'utente. Gli archivi originali non sono stati modificati.

### 1. Riscontri e interventi

- WinMTR IPv4/IPv6: il test comparativo riproduce il problema osservato nel video: al cambio TTL finale 13→12, il totale della sessione rimane 101, ma la vecchia riga corrente contiene solo 1 invio e l'IP finale compare due volte. Sulla nuova implementazione: 101, 101, 1 rispettivamente, per entrambe le famiglie. La prova della base fallisce intenzionalmente l'asserzione corretta; quella della candidata passa.
- La destinazione finale mostra ora l'evidenza cumulativa end-to-end della sessione (un esito attribuibile per ciclo), indipendentemente dal TTL finale e con il fallback diretto già previsto. Non vengono sommate indiscriminatamente le statistiche degli hop né aggiunte sonde. Esiti sconosciuti non sono classificati come perdita. Ultimo RTT valido, ultima osservazione e jitter sono distinti; un esito sconosciuto mostra N/D anziché fingere un nuovo RTT. Il dettaglio JSON `traceHop` mantiene il dato della sonda del TTL corrente, `sessionCumulative` identifica il significato della riga, `historicalHops` separa gli hop non correnti. I dati dei singoli hop possono reinizializzarsi al cambio effettivo di ruolo; non rappresentano uno storico illimitato di ogni percorso. Non si ricostruiscono retroattivamente campioni non disponibili. La cronologia esistente non viene eliminata.
- Gestione degli hop: rimozione delle righe finali obsolete dal percorso corrente, senza nascondere le mancate risposte intermedie; caso percorso che si accorcia e poi si allunga verificato. Il motore mantiene separate le sessioni. `RATE LIMITED` sostituito da `NO REPLY` perché la causa della mancata risposta non è dimostrabile dai soli pacchetti; filtri e stile preservati. La formula Route Health non è stata cambiata.
- GUI: eliminazione effettiva di Strumenti & Export, pagina `view-reports`, navigazione desktop/mobile, collegamenti Dashboard e Impostazioni, selettori CSS dedicati e traduzioni. Il vecchio identificativo `reports` ricade sulla Dashboard. Cache aggiornata. Le funzioni e API condivise rimangono; i collegamenti contestuali `data-href` rimasti sono collegati al download autenticato. Etichetta fissa `low` del jitter sostituita da `media`, senza inventare soglie nuove. Test legacy aggiornati per la rimozione intenzionale e il nuovo identificativo cache.
- ICMP: analisi del sorgente e test di regressione; nessun difetto di precisione dimostrato dai ping non sincronizzati forniti. Le API Windows native continuano a usare RTT intero in ms. Nessuna compensazione artificiale, modifica delle sonde, del payload, dell'algoritmo RTT o dello scheduler. L'intervallo WinMTR effettivo comprende il tempo di esecuzione del ciclo e l'attesa configurata. Non si garantisce una cadenza assoluta diversa da quella esistente. Statistiche ICMP, aggregazione e storico preservati; verifica dei picchi reali richiede campioni e cattura di rete contemporanei.
- Nessun restyling. Il blocco renderer `drawPrecisionChart` fino a `parsePrecisionRange` è identico byte per byte alla base. CSS modificato solo nelle parti interessate. Nessuna modifica alle infrastrutture HTTPS, autenticazione, Tailscale, MagicDNS, avvio e singola istanza. Non è stato eseguito un audit indipendente esaustivo di sicurezza o certificazione antivirus.

### 2. Evidenze realmente ottenute

| Verifica | Esito |
|---|---|
| Manifest SHA-256 dei pacchetti originali | entrambi validi |
| Go baseline Linux | 4 pacchetti, 204 eventi pass di test/sottotest |
| Go candidata Linux | 4 pacchetti, 212 eventi pass di test/sottotest |
| Go race Linux | 4 pacchetti PASS, prima dell'aggiunta del test comparativo (codice applicativo identico) |
| Go vet Linux / target Windows | PASS |
| Test JavaScript Node | 18 suite PASS, controlli sintattici PASS |
| Test comparativo TTL 13→12 | base FAIL atteso; candidata PASS IPv4 e IPv6 |
| Test sintetici route | stato iniziale da 74.704 cicli, variazioni TTL, timeout, errore locale, jitter, isolamento sessioni e JSON |
| Compilazione Windows AMD64 | GUI PE32+ e DEBUG; 4 binari di test Windows compilati, non eseguiti |
| Riproducibilità GUI EXE | due compilazioni, byte identici |
| Asset incorporati | 28 file verificati nel nuovo EXE; 9 invarianti di sorgente/renderer |
| Chromium Linux 144.0.7559.96, fixture | 8 profili, 56 click di navigazione, 7 rotazioni simulate, 5 temi/profilo; nessun errore pagina o overflow orizzontale globale rilevato |
| Screenshot | 5 formati, 24 PNG batch e 1 manuale; API simulate nel browser, handler reali verificati nei test Go |
| HTTPS Linux | 9 endpoint autenticati 200; accesso senza autenticazione 401 verificato |
| Memoria sintetica | 531.000 punti, 2 goroutine; HeapAlloc a 1800 cicli: base 247374712, nuova 247371856 byte; non è una misura del working set Windows |

I test Go sono conteggi di eventi pass, non conteggi di funzioni indipendenti. I profili Chromium utilizzano HTML/CSS/JS effettivi con dati di test, senza bootstrap completo: accesso HTTPS dal browser bloccato dalla policy dell'ambiente (ERR_BLOCKED_BY_ADMINISTRATOR). Le richieste HTTPS reali sono state testate separatamente con un client HTTP che verifica il certificato locale. Edge e Samsung Internet sono solo user-agent simulati sullo stesso motore Chromium; Safari, Firefox e browser Android reali non sono stati eseguiti. Le prove sintetiche non equivalgono a 42 ore di sonde reali.

### 3. Valutazione comparativa indicativa (1–10)

| Ambito | RTT Native | Route Clean | Motivazione |
|---|---:|---:|---|
| Implementazione RTT ICMP IPv4 | 8,5 | 8,5 | invariata, regressione Linux; precisione Windows da misurare |
| Implementazione RTT ICMP IPv6 | 8 | 8 | invariata; connettività IPv6 Windows da collaudare |
| Coerenza riga finale WinMTR IPv4 | 5,5 | 9 | bug riprodotto e test corretto |
| Coerenza riga finale WinMTR IPv6 | 5,5 | 9 | stessa prova per IPv6 |
| Classificazione diagnostica | 7 | 8,5 | descrizione neutra di mancata risposta; jitter senza etichetta arbitraria |
| Navigazione ed export contestuale | 6 | 9 | sezione rimossa e test di dispatch/endpoint |
| Renderer / screenshot | 9 | 9 | blocco identico; acquisizione nuova verificata in fixture |
| Memoria sintetica | 8,5 | 8,5 | nessuna variazione significativa osservata nel caso sintetico |
| Qualità tecnica complessiva (giudizio di laboratorio) | 8 | 8,7 | difetto corretto, suite passate; non certificazione operativa |

I voti sono giudizi qualitativi motivati, non accuratezza percentuale né misure metrologiche. Precisione assoluta ICMP/WinMTR Windows, prestazioni CPU/FPS, RAM reale, browser fisici e stabilità prolungata: non valutabili con un voto attendibile in questo ambiente. Nessuna garanzia di assenza assoluta di regressioni.

### 4. File, compilazione, rischi e collaudo sul campo

`FILE_MODIFICATI.csv` documenta le differenze del codice/test rispetto allo ZIP originale con SHA-256. `CHANGELOG.md` sintetizza le modifiche; i log e gli script QA allegati permettono di ispezionare i risultati. La compilazione effettiva è Go 1.27.4 linux/amd64 → windows/amd64, CGO disabilitato, `-trimpath -buildvcs=false -ldflags=-H=windowsgui`. VERSIONINFO preesistente conservato. L'EXE SOURCE e quello EXE_ONLY sono identici. Debug solo SOURCE. I vecchi report sono storici e non attestano la nuova build.

Rischio principale residuo: interpretazione dei contatori della riga finale (ora cumulativa, con dettaglio del TTL separato), cambi di route reali, navigazione/cache su browser fisici. Rischio GUI stimato basso, non nullo; rischio cambi percorso medio. Nessuna modifica alla modalità portable o ai file dati. Prima dell'adozione:
1. Arrestare la RTT Native e conservarne programma e dati intatti. Estrarre la candidata in una cartella nuova. Verificare SHA-256 prima di copiare `data` (l'archivio EXE_ONLY contiene una cartella data vuota). Copiare i dati solo a programma fermo. Non eseguire le due istanze insieme.
2. Avviare in locale e LAN/VPN con gli script esistenti; verificare TLS e autenticazione. Chiudere le vecchie schede e ricaricare la GUI. Verificare browser cache, sidebar, dashboard, monitor, destinazioni, WinMTR, eventi, impostazioni, diagnostica e download contestuali.
3. Testare notebook e smartphone/tablet reali in verticale/orizzontale, Chrome, Edge, Samsung Internet, Firefox, Safari dove disponibili. In particolare tablet Android verticale, statistiche, rotazione, touch, scroll, temi, screenshot singoli/multipli/automatici. Testare anche zoom e frequenze di aggiornamento disponibili. Non pretendere compatibilità con ogni versione di ogni browser.
4. Verificare 533 destinazioni ICMP con almeno due WinMTR; confrontare contemporaneamente Ping/Tracert/PathPing/MTR e catture Wireshark con payload, timeout, interfaccia e intervallo comparabili. Verificare IPv4 e IPv6 reali, variazioni TTL e contatori cumulativi a destinazione, storico RAW, picchi e perdita. Eseguire burn-in 24–72 ore o più e misurare RAM/CPU. Confrontare anche compatibilità dati e export su dati reali.
5. In caso di problema, arrestare la candidata e riavviare la precedente cartella intatta. Non sovrascrivere il backup con dati modificati dalla candidata. Conservare log e screenshot per diagnosi.

**Conclusione:** build realmente modificata e compilata, non semplice riconfezionamento. I test disponibili sono passati; il collaudo operativo Windows e dei dispositivi reali è ancora aperto. Non dichiarata definitiva per produzione prima del collaudo.
