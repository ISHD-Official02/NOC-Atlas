# NOC Atlas v1.0.0 Stable Portable — RTT Native / Adaptive Deep Blue

**Data:** 09/12/2026 • Windows x64 • Go 1.27.4 • candidata per collaudo operativo Windows.

## 1. Perimetro e diagnosi

Base esclusiva: Adaptive Deep Blue già consegnata (EXE SHA-256 `2db2823e4dd13786e2d56ce08fbd3bd460623c42bd446d8833d9e3fce1b53ceb`). CRC e manifest originali verificati; originali preservati. La correzione riguarda acquisizione, statistica, storico ed esposizione RTT, non una revisione estetica o generale del programma.

Il precedente motore Windows in `internal/network/ping_windows.go` utilizzava soprattutto il tempo trascorso intorno alla chiamata sincrona a IcmpSendEcho/Icmp6SendEcho2. Tale durata può includere costi locali di esecuzione e schedulazione. Il campo RoundTripTime della risposta IP Helper veniva utilizzato come fallback. Questo è un difetto metodologico dimostrato dal sorgente, non la prova della causa di tutti gli scostamenti segnalati: non sono disponibili i campioni sincronizzati di NOC Atlas e ping.exe per il caso 19/30 ms. Una differenza in entrambe le direzioni può dipendere da probe distinti, oscillazioni effettive, indirizzi o famiglie differenti, dimensione del payload, instradamento, rate limiting, istanti e finestre statistiche non equivalenti.

## 2. Acquisizione nativa IPv4/IPv6

- `internal/network/ping_windows.go`, `network.go`, nuovo `rtt.go`: entrambe le API utilizzano direttamente il campo RoundTripTime (millisecondi interi). Un helper comune popola RTT, RTTMs, RTTMsExact e provenienza. Nessuna correzione mediante offset, moltiplicatori, smoothing o compensazione artificiale. Timeout ed errori non sono RTT misurati; una risposta valida di 0 ms è ammessa, anche negli hop TTL expired.
- `MeasuredRTTMs()` uniforma il consumo dei dati da parte dei motori; il fallback per risultati legacy/sintetici non sostituisce mai lo zero nativo. Il valore nativo rappresenta la risoluzione disponibile dell'API, non una misura sub-millisecondo. I decimali nelle medie risultano dalle operazioni statistiche; nei singoli probe nativi la cifra decimale è zero.
- Invariati payload, TTL/Hop Limit, intervalli di misura, timeout configurati, scheduler e scelta della famiglia IP. Le metriche di tempo locale restano distinte dal RTT.
- Beneficio: eliminazione di una fonte di bias metodologico. Rischio: valori storici e nuovi possono differire per risoluzione e metodologia; occorre conferma Windows sul campo, non è promessa l'identità di probe diversi.

## 3. ICMP, statistiche e storico

- `internal/core/app.go`, `models.go`: separazione RTT corrente disponibile/ultimo valido, disponibilità jitter e provenienza; risposte 0 ms non confuse con assenza di dato. Timeout, errori e campioni saltati interrompono la continuità del jitter; non si genera una differenza attraverso un intervallo senza risposta valida. Il primo campione non genera jitter. Timestamp di ricezione non ereditato da un successo precedente nelle registrazioni fallite.
- Minimi a zero preservati; media aritmetica sui successi con somma esatta; arrotondamento delle proprietà legacy intere, esposizione dei valori decimali ove previsti; medie residenti 5m/1h/6h/24h con disponibilità esplicita, overview come media delle medie dei monitor (semantica precedente preservata, senza troncamento intermedio). Le finestre residenti non diventano impropriamente finestre storiche complete. Nessuna scansione aggiuntiva dello storico su disco per il live.
- Aggregazione: min/max e medie ponderate per campioni, jitter ponderato sul numero di coppie valide, non sul numero complessivo di risposte. Storico RAW e aggregazione verificati con serie note. CSV live/storico e report MD usano valori coerenti e N/D in assenza di misurazione; header CSV invariati. I campi legacy numerici restano disponibili per compatibilità API e possono conservare l'ultimo valore valido; i nuovi campi di disponibilità distinguono tale caso. Consumatori esterni del CSV devono accettare N/D e decimali, invece dei precedenti interi.
- Nessuna migrazione distruttiva dei JSONL, nessun ricalcolo retroattivo. I campioni precedenti conservano la metodologia originaria; i nuovi RAW riportano `rttSource=windows-icmp-round-trip-time-ms` quando misurati. Le medie degli intervalli misti comprendono campioni dei due metodi: per verificare la nuova acquisizione usare una finestra interamente successiva all'aggiornamento. L'eventuale reset volontario della baseline va valutato dopo nuova osservazione, non imposto.
- Benefici: minimi e medie attendibili, assenza di dato distinta dallo zero, riduzione delle incoerenze Current/storico. Rischi: differenze numeriche rispetto ai valori storici, variazione attesa del jitter quando non c'è una coppia valida, compatibilità dei parser CSV esterni.

## 4. WinMTR IPv4/IPv6

- Acquisizione comune nativa per probe diretti e TTL/Hop Limit, distinzione successo finale/TTL expired. Minimo 0 valido per hop e cumulativo, medie esatte, jitter non ricavato da campioni separati da timeout o variazione IP dell'hop; disponibilità esplicita.
- Rimangono le statistiche cumulative End-to-End e l'isolamento multi-target della base Adaptive Deep Blue. Nessuna modifica alla frequenza, ai cicli, ai limiti di concorrenza, alla politica di discovery, al calcolo del loss o al fallback diretto già presente nella base. RTT degli hop è andata/ritorno verso il singolo hop, non ritardo del solo segmento.
- Verificati CSV/testo/GUI nei percorsi modificati: 0.0 per zero valido, N/D per dati mancanti. Non dedurre perdita reale verso la destinazione dai soli hop intermedi senza risposte.
- Benefici: RTT coerenti fra ICMP e WinMTR, statistiche non contaminate da gap. Rischi: la quantizzazione in ms modifica i valori mostrati, non la precisione fisica della rete; la variazione della rotta può alterare campioni e confronti.

## 5. Frontend e conservazione della GUI

- `web/app.js`: adattatori dei dati, card Current, statistiche, lista/hero, dettaglio, media RAM, tooltip e downsampling compatibili con zero valido e dati mancanti; uso dei valori esatti quando disponibili. Aggiornata revisione cache in app.js/index.html/sw.js. Nessun cambiamento a layout, font o palette. La funzione drawPrecisionChart è identica byte per byte alla base, come l'intero style.css. La rappresentazione grafica dei dati può cambiare legittimamente quando il campione corretto differisce; il renderer non è stato riscritto.
- Tutti i temi realmente presenti nella base (NOC Command Center/Hybrid, Dark Ops, Light Mode, Deep Blue, Auto) preservati. Nessun tema rimosso; niente nuovo restyling. Restano le ottimizzazioni delle liste, modalità Live/Hover, scala, Focus, area, export e responsive. HTTPS, TLS, LAN/VPN, launcher, singola istanza e packaging invariati.
- Benefici: allineamento tra card, tabelle e dati; rischio residuo: adattatori possono influenzare i valori tracciati, da validare su serie reali e su browser fisici.

## 6. Collaudo riproducibile effettuato

- `go test ./...` Linux: 4/4 pacchetti superati (alcuni risultati cached per pacchetti invariati); `go vet ./...` Linux e Windows superati. Test Windows dei 4 pacchetti cross-compilati, non eseguiti. Test aggiunti: 60 combinazioni famiglia/stato/RTT nativo, ulteriori fallback e test sintetici ICMP/WinMTR IPv4/IPv6 con sequenza 0,19,30,timeout,0; coerenza raw/aggregato, jitter e CSV live. Media dei quattro successi 12,25 ms, minimo 0, massimo 30, jitter medio 15 ms (due coppie valide). Queste sono prove deterministiche, non misure di rete.
- Node.js: 18/18 suite, sintassi app.js verificata; nuovo test sui dati RTT, zero, N/D, live overlay, aggregazione e jitter. I test frontend preesistenti sono stati mantenuti; modificati solo i riferimenti alla revisione cache e l'aspettativa sul timeout (N/D invece di zero).
- Chromium headless Linux con API simulate e GUI effettiva: 5 viewport (desktop, smartphone V/O, tablet V/O), 25 PNG validi: 16 combinazioni desktop, 8 mobili, 1 manuale dopo batch. Verifiche Canvas, scala/riempimento, ripristino preferenze, Hybrid/Deep Blue equivalenti nel Canvas. Non è esecuzione dell'EXE Windows né test fisico di touch/FPS. Non rieseguito il benchmark prestazionale completo della build precedente.
- Cross-compilazione Windows AMD64 con Go 1.27.4, CGO disabilitato, -trimpath, -buildvcs=false, -H=windowsgui. Due compilazioni GUI identiche. PE32+ GUI, metadati Go verificati; 28/28 risorse web contenute nell'EXE con byte identici ai sorgenti.
- `web/style.css` SHA-256: `75fba43e600545a701b9a1c000501b272cc86eed89859d6f1d7a0a60ba68d7c7` identico alla base. Segmento `drawPrecisionChart` fino a `parsePrecisionRange`: SHA-256 `3b50322e121d071a201513e1c40f01395108002b15cddb1857dee8aaa37978c5`, identico.

- `go test -race -count=1 ./...` Linux: 4/4 pacchetti superati sulla versione finale, senza segnalazioni di data race nei test eseguiti.

## 7. Valutazione comparativa qualitativa (non benchmark di accuratezza)

| Componente | Adaptive Deep Blue | RTT Native | Motivazione |
|---|---:|---:|---|
| Metodo di acquisizione RTT Windows (statico) | 6.5 | 9.0 | RTT IP Helper direttamente, niente timer locale come misura |
| ICMP IPv4 (implementazione) | 9.0 | 9.2 | Acquisizione, zero, disponibilità e statistiche |
| ICMP IPv6 (implementazione) | 8.5 | 9.0 | Stessa regola nativa, collaudo IPv6 necessario |
| Statistiche ICMP e aggregazione | 8.5 | 9.0 | Minimo e medie, coppie jitter, disponibilità |
| WinMTR IPv4/IPv6 (implementazione) | 8.5 | 9.0 | Acquisizione comune e valori per hop coerenti |
| Jitter WinMTR | 8.5 | 9.0 | Coppie valide e discontinuità |
| End-to-End WinMTR | 8.5 | 8.8 | Cumulativo preservato e dati nativi |
| Coerenza soglie operative | 7.5 | 7.5 | Nessuna modifica delle politiche |
| GUI e reattività | 9.0 | 9.0 | CSS, layout e ottimizzazioni conservati; niente nuovo benchmark |
| Atlas Signal Master | 9.5 | 9.5 | Renderer identico; input corretti |
| Deep Blue | 8.5 | 8.5 | Palette invariata |
| Sicurezza (statica, non nuovo audit) | 8.5 | 8.5 | Nessun intervento sulle protezioni |
| SOURCE | 8.5 | 8.8 | Correzioni mirate, test di regressione |
| EXE_ONLY | 9.0 | 9.0 | Struttura portable invariata |
| EXE (statico) | 8.5 | 8.5 | Compilazione e verifiche ripetibili |
| Complessivo provvisorio | 8.3 | 8.6 | Miglioramento circoscritto, non certificazione Windows |
| Accuratezza RTT misurata sul campo / riscontro ping.exe | N/V | N/V | Non testato su Windows reale |

I voti della base riprendono il precedente report, eccetto il nuovo criterio specifico "metodo di acquisizione RTT" introdotto per questo audit. I voti non sono misure di percentuali d'errore; le differenze tra punteggi non equivalgono a miglioramenti percentuali.

## 8. Collaudo operativo Windows raccomandato

1. Arrestare la versione precedente, salvare una copia completa di data e conservare entrambi gli archivi. Estrarre la nuova build in una cartella separata; verificare SHA256SUMS.txt con lo strumento incluso. Copiare esclusivamente una copia dei dati a programma arrestato. Non far girare due istanze. Riaprire il browser per aggiornare la cache.
2. Verificare che IP, famiglia IP e dimensione payload coincidano. Per IPv4: `ping -4 -n 100 -l 32 -w 1000 <IPv4>`; IPv6: `ping -6 -n 100 -l 32 -w 1000 <IPv6>`. Sostituire 32 e 1000 con i valori effettivi impostati nel monitor. Non cambiare i parametri di produzione per inseguire la parità numerica. Usare l'IP risolto, stessa macchina Windows, interfaccia/percorso comparabile, finestre ravvicinate, conservare timestamp e RAW. Il browser remoto non misura RTT dalla propria posizione.
3. Confrontare Current con singole risposte valide, Average/Min/Max con i campioni della stessa finestra temporale interamente nuova; confrontare distribuzione, mediana, picchi e perdita, non una coppia isolata. Un RTT di 0 nativo significa che l'API restituisce zero alla propria risoluzione; non rappresenta propagazione istantanea. `ping.exe` può visualizzare `<1ms`. WinMTR confrontabile con ping.exe solo sul target finale, non sui singoli hop.
4. Ripetere su locale/LAN/Internet e IPv6 nativo disponibile, con pochi monitor e con 533 monitor + 2 WinMTR, in assenza/presenza di carico. Verificare RAW e storico, perdita, jitter, cambi di rotta, 7d/30d, export e tutte le modalità GUI. Eseguire un burn-in e monitorare CPU/RAM. Verificare fisicamente i browser e i dispositivi effettivi prima della promozione a produzione.
5. Se rimane uno scostamento sistematico, acquisire output ping, configurazione esatta, timestamp e RAW NOC Atlas e, se possibile, cattura simultanea dei pacchetti sulla macchina Windows. Non usare offset empirici: confrontare RTT del medesimo Echo Request/Reply con il campo nativo e con la cattura. Non confrontare due richieste distinte come se fossero una misura identica.

## 9. Limiti, decisioni e salvaguardie

Non eseguito EXE nativo Windows, nessun accesso alla rete reale dell'utente, nessun test fisico delle API Windows IPv6, nessun collaudo di tutti i browser/display, nessun burn-in o misura dell'energia, nessun nuovo audit vulnerabilità/antivirus. La causa esatta dell'esempio 19/30 ms non è accertata. Non si può garantire assenza assoluta di regressioni. Il motore mantiene la risoluzione nativa intera: non si fabbricano decimali di precisione. Alcuni campi legacy numerici/API (ad es. status monitor card) conservano il formato intero/ultimo valore per compatibilità; i nuovi campi disponibili distinguono la semantica nei percorsi aggiornati. Non si modifica il renderer per introdurre nuove indicazioni visive della metodologia o della precisione. Nessuna eliminazione di temi, storico o dati. Nessuna nuova dipendenza. Nessuna modifica al numero di versione o alla struttura EXE_ONLY. Non caricati sorgenti o eseguibili su servizi esterni.

Documentazione pubblica Microsoft consultata per la semantica di RoundTripTime e del comando ping:
- https://learn.microsoft.com/en-us/windows/win32/api/ipexport/ns-ipexport-icmp_echo_reply
- https://learn.microsoft.com/en-us/windows/win32/api/ipexport/ns-ipexport-icmpv6_echo_reply
- https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping

## 10. Identificazione della build

SHA-256 NOCAtlas.exe: `5fa16326b1663d6a33a1bf37e3f856abcc251846e3166a213ae73be41ba21377`

SHA-256 NOCAtlas_DEBUG.exe (solo SOURCE): `d043ed5765f2910b229837726f98194fdfe1eb172a08908121b6b8e5ab0135dc`

Gli eseguibili GUI contenuti nei due archivi sono identici. Report e log di collaudo inclusi nella directory docs/qa/RTT_Native_2026-12-09. I risultati del collaudo precedente rimangono archiviati come evidenze storiche.
