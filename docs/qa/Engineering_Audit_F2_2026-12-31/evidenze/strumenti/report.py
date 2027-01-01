# Phase 2 report: text plus values read from the evidence files.
import json,statistics
import registers as G, gates as T, matrices as M
EV=M.EV; J=M.Lj
def med(d,k,v): return statistics.median(x[k] for x in d["runs"][v])
def it(x): return f"{x:,.2f}".rstrip("0").rstrip(".").replace(",","_").replace(".",",").replace("_",".")
def build(exe,dbg,size,cov,nfiles,nmod):
    b3,b5=J("bench_380_1.json"),J("bench_533_4.json"); api=J("bench_api_533.json"); fr=J("frame.json"); so=J("soak_final.json"); q=J("quattro_motori.json"); m=lambda k,v:it(statistics.median(x[k] for x in api[v]))
    bug="\n".join(f"| {x['ID']} | {x['Severity']} | {x['Title']} | {x['Before']} | {x['After']} |" for x in G.B)
    sec="\n".join(f"| {x['ID']} | {x['Severity']} | {x['Title']} | {x['Surface']} | {x['Fix']} |" for x in G.S)
    res="\n".join(f"| {a} | {p} | {c} | {t} | {r} | {s} |" for a,p,c,t,r,s in G.R_)
    gt="\n".join(f"| {i} | {n} | {'; '.join(f'{a}: **{s}**' for a,s,_ in x)} | **{T.state(x)}** |" for i,n,x in T.GATES)
    lim={i:"; ".join(f"{a}: {d}" for a,s,d in x if s!="PASS") for i,_,x in T.GATES}
    bench="\n".join(f"| {n} | {it(med(d,k,'base'))} | {it(med(d,k,'work'))} | {s} |" for n,d,k,s in (("CPU dashboard, 380 destinazioni, 1 browser (%)",b3,"cpu_dashboard_pct","+10% o +1 punto"),("CPU Live Monitor, 380 / 1 (%)",b3,"cpu_latency_pct","+10% o +1 punto"),("CPU dashboard, 533 / 4 browser (%)",b5,"cpu_dashboard_pct","+10% o +1 punto"),("CPU Live Monitor, 533 / 4 (%)",b5,"cpu_latency_pct","+10% o +1 punto"),("Avvio con storico, 380 (s)",b3,"startup_s","+10% o +0,2 s"),("Avvio con storico, 533 (s)",b5,"startup_s","+10% o +0,2 s")))
    bench+="\n"+"\n".join(f"| {n} | {m(k,'base')} | {m(k,'work')} | {s} |" for n,k,s in (("API aggiornamenti live, 533 (ms)","api_changes_ms","+10% o +5 ms"),("API riepilogo operativo (ms)","api_ops_ms","+10% o +5 ms"),("API grafico 24 ore (ms)","api_analytics24h_ms","+10% o +5 ms"),("RAM massima, uso normale, 533 (MB)","rss_picco_mb","+5%")))
    fps="\n".join(f"| {v} | {it(fr['base'][v]['mediana_ms'])} / {it(fr['base'][v]['p99_ms'])} | {it(fr['work'][v]['mediana_ms'])} / {it(fr['work'][v]['p99_ms'])} | {fr['base'][v]['oltre_50ms']} / {fr['work'][v]['oltre_50ms']} |" for v in fr["base"])
    live="\n".join(f"| {r['prova']} | {e} | "+(f"{x['cicli']} cicli | {x['target_inviate']} | {x['target_risposte']} | {x['cambi_percorso']} cambi percorso" if 'cicli' in x else f"{x['previste']} | {x['inviate']} | {x['risposte']} | {x['timeout']} timeout, {x['saltate']} saltate")+" |" for r in q for e,x in r["motori"].items() if "quattro" in r["prova"])
    eng=""
    for i,(name,k,fam,mtr) in enumerate(M.ENG):
        ph=M.phases(name,fam,mtr); eng+=f"\n## {7+i}. Full Engine Audit — {name}\n\n"+{0:"Percorso: `IcmpCreateFile` → `IcmpSendEcho` → `IcmpCloseHandle`, chiamata sincrona, un handle per sonda. `ping_windows.go` è identico alla baseline che hai usato per oltre quattro giorni.",1:"Percorso: `Icmp6CreateFile` → `Icmp6SendEcho2` senza evento né callback, quindi sincrona. Non restano operazioni pendenti. Gli indirizzi link-local con zona non sono supportati, come nella baseline (RES-F2-01).",2:"Il difetto più serio della fase riguarda questo motore e il successivo: **BUG-F2-0001**. Persa la sonda al TTL del target, la risposta al TTL seguente chiudeva il ciclo come riuscito.\n\nPrima: 328 sonde perse su 3.328, Loss mostrato **0,00%**, 538 cambi percorso inesistenti. Dopo: **9,86%** e nessun cambio percorso.",3:"Stessa correzione di WinMTR IPv4, verificata separatamente con indirizzi IPv6 e con lo stesso esito numerico."}[i]+"\n\n| Fase | Contenuto | Logica | Windows | Osservato |\n|---|---|---|---|---|\n"+"\n".join(f"| {a} | {t} | {s} | BLOCKED | {o} |" for a,t,ff,pr,ex,o,ev,s,n in ph)+"\n"
    return f"""# NOC Atlas v1.0.0 Stable Portable — Rapporto ingegneristico, Fase 2

31 dicembre 2026 · Windows x64 · Go 1.27.5 · Build ID `{M.BUILD}`

> **Stato: BUILD CANDIDATA.** Non è validata e non sostituisce la baseline del 26/12/2026.
> I controlli eseguiti qui sono superati e non risultano difetti bloccanti aperti. L'EXE finale non è mai stato avviato su Windows: per questo 12 gate su 23 sono BLOCKED, compresi i sei obbligatori.

**In sintesi**

- WinMTR nascondeva il Packet Loss reale verso il target. È il difetto principale trovato, ed era già nella baseline: i valori di Loss end-to-end di WinMTR raccolti finora possono essere troppo bassi. Il ping ICMP non ne è interessato.
- Corretti {len(G.B)} bug e {len(G.S)} vulnerabilità. Restano {len(G.R_)} punti aperti, nessuno bloccante.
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

{it(nfiles)} file inventariati in `FILE_AUDIT.csv`: {cov['FULL']} FULL, {cov['PARTIAL']} PARTIAL, {cov['NOT AUDITED']} NOT AUDITED, {it(cov['NOT APPLICABLE'])} NOT APPLICABLE (documenti e immagini). {nmod} file modificati o aggiunti.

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
{bug}

**Residui**

| ID | Priorità | Area | Descrizione | Motivo | Stato |
|---|---|---|---|---|---|
{res}

## 6. Vulnerabilità e mitigazioni

| ID | Priorità | Vulnerabilità | Superficie | Correzione |
|---|---|---|---|---|
{sec}

Nessuna vulnerabilità P0 o P1 nota. SEC-F2-0002, misurata con 533 destinazioni: picco di RAM da 1.323 a 481 MB, contenuto identico.
{eng}
## 11. Verifiche specialistiche WinMTR IPv6

Dettaglio in `WINMTR_IPV6_TEST_MATRIX.csv`. Superati in simulazione progressione degli hop, distinzione fra Echo Reply e Time Exceeded, hop silenziosi, percorsi variabili e 16 sessioni miste. Le dimensioni delle strutture x64 sono controllate dal compilatore. Da eseguire su Windows: Hop Limit applicato dal driver, confronto con `tracert -6`, NIC, VPN e Tailscale.

## 12. Matrice end-to-end delle 18 fasi

`NETWORK_TEST_MATRIX.csv` contiene per ogni motore e fase tre esiti: logica, Windows e aggregato. Logica: 17 fasi su 18 PASS per ciascun motore; E2E-03 (routing e interfaccia) è NOT TESTED. Windows: tutte BLOCKED. L'aggregato di ogni fase è quindi BLOCKED.

## 13. Test simultanei dei quattro motori

SIMULATO, programma reale, 45 secondi per prova. Con almeno 250 destinazioni il programma impone 30 secondi di intervallo, come la baseline.

| Prova | Motore | Previste | Inviate | Risposte | Note |
|---|---|---|---|---|---|
{live}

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
{bench}

Tutte le differenze sono entro le soglie e dentro la variabilità delle prove: non è un miglioramento da dichiarare. Con intervalli misti (80 destinazioni a 5, 7, 12 e 30 s, per 120 s) la nuova build invia 1.110 sonde contro 1.051, su 1.103 attese.

**Fotogrammi in Chrome, 533 destinazioni** (rendering software, senza GPU)

| Vista | Baseline, mediana / p99 ms | Nuova, mediana / p99 ms | Oltre 50 ms, prima / dopo |
|---|---|---|---|
{fps}

## 20. Backend, frontend e storico

- API: 98 endpoint confrontati, nessun campo rimosso o cambiato di tipo. Sono aggiunti due indicatori di disponibilità; altri cinque campi di WinMTR compaiono solo quando servono.
- GUI: 38 controlli su 38 in Chrome su entrambe le build. Desktop, telefono e tablet emulati confrontati a vista.
- Storico: passaggio nuova → baseline → nuova sugli stessi dati, configurazione identica e nessuna riga illeggibile.
- Dopo un arresto brusco: {so['dopo kill -9: destinazioni']} destinazioni ritrovate, {so['dopo kill -9: storico m000']['righe_illeggibili']} righe illeggibili.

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
| Laboratorio Linux, 380 destinazioni e WinMTR | {M.SOAK} |

## 24. Regressioni e limitazioni

Nessuna regressione nota. Una differenza visibile è voluta: dove prima leggevi 0,0% puoi ora leggere 0,01% oppure N/D, e il Loss di WinMTR può risultare più alto perché prima era sottostimato.

Prima di sostituire la baseline servono su Windows: avvio, confronto dei quattro motori con `ping` e `tracert`, LAN, prova di 24 ore. Usa una **copia** della cartella `data`.

## 25. Matrice dei 23 Quality Gate

Lo stato di ogni gate deriva dai sottocontrolli con la regola FAIL → BLOCKED → NOT TESTED → PASS. Requisito, ambiente, procedura, atteso, osservato, evidenza e limiti sono in `QUALITY_GATE.csv`.

| Gate | Oggetto | Sottocontrolli | Esito |
|---|---|---|---|
{gt}

## 26. Build ID, toolchain e checksum

| Voce | Valore |
|---|---|
| Build ID | `{M.BUILD}` |
| Compilatore | Go 1.27.5 linux/amd64 → windows/amd64, `CGO_ENABLED=0`, `GOTOOLCHAIN=local` |
| Comando | `go build -trimpath -buildvcs=false -ldflags=-H=windowsgui -o NOCAtlas.exe .` |
| GOFLAGS, GOEXPERIMENT, build tag | vuoti |
| NOCAtlas.exe | {it(size)} byte, `{exe}` |
| NOCAtlas_DEBUG.exe (solo SOURCE) | `{dbg}` |

Due compilazioni indipendenti sono identiche. La toolchain non è cambiata rispetto alla baseline: la differenza fra i due EXE dipende solo dal SOURCE. Gli hash dei due ZIP sono nel manifest esterno.

## 27. Stato ufficiale della build

**BUILD CANDIDATA.** QG-06, QG-07, QG-08, QG-09, QG-10 e QG-22 devono essere PASS per la validazione e oggi sono BLOCKED per la sola parte Windows. Conserva la build del 26/12/2026 come riferimento e per il rollback.
"""
