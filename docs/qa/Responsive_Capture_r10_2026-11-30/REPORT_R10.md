# NOC Atlas — Report tecnico r10

**Versione:** v1.0.0 Stable Portable Windows x64 | **Data:** 30/11/2026 | **Stato:** candidata integrata; validazione sul campo pendente.

## 1. Materiale e metodo
Base EXE_ONLY e SOURCE r9, toolchain fornita Go 1.27.4 linux/amd64, 14 immagini (1–10, 12–15), un video MP4 (11, circa 65 secondi). Entrambi gli ZIP originali superano CRC e non sono stati sovrascritti. Le immagini mostrano schede a 2/4/5/6 colonne, unità e valori troppo vicini al bordo negli export. Il video mostra schermata portrait con area contenuto vuota e ripristino in landscape; il filmato non permette di leggere user agent, eventi DOM o stato CSS. Il test di RAM >20 ore e il corretto comportamento di alcune configurazioni sono riscontri dell'utente, non nuovi test effettuati qui.

## 2. Causa riprodotta e correzione responsive
Nella r9 `isAndroidLikeClient()` riconosceva soltanto Android/SamsungBrowser nel user agent. Un tablet Chromium in modalità sito desktop può presentare un UA Linux x86_64. Con UA desktop, touch e viewport emulati, il documento restava alto quanto il viewport pur contenendo viste più alte. La classe di layout Android non veniva applicata; si riproduce un difetto di scroll, non necessariamente ogni sintomo del video. La r10 considera anche `navigator.userAgentData.platform` e fallback Linux con touch, pointer coarse, lato fisico breve >=600. Windows/Mac e notebook Linux con pointer fine non sono coinvolti nel fallback. Un tablet Linux touch può quindi usare il layout Android: scelta intenzionale basata sulle capacità, non whitelist di browser. La shell ripristina le preferenze salvate quando esce dal layout mobile e sincronizza il dock/scrim al resize. Nessuna riscrittura CSS o chart.

### Evidenza before/after (Chromium 144.0.7559.96, fixture)
- 600×960: r9 altezza documento 960; r10 2535–3149.
- 720×1152: r9 1152; r10 documento >1152 in tutte le tre modalità sidebar.
- 800×1280: r9 1280; r10 documento >1280 in tutte le tre modalità sidebar.
- 3 viewport × 3 sidebar: 9/9 documenti scorrevoli dopo la correzione, con contenuto lungo.
- 3 viewport × 3 orientamenti sequenziali (portrait→landscape→portrait): 45/45 tap sulle cinque sezioni principali e 9/9 scroll programmatici a 600px; fixture con eventi tap reali in Chromium, stubs delle API e binding di navigazione. Non prova tutti i pulsanti o il gesto fisico di scroll.
- UA Android esplicito già riconosciuto nella r9: non attribuire con certezza la problematica Chrome/Edge reale alla sola stringa UA. Il collaudo sul tablet resta necessario.

## 3. Screenshot e font
La r9 ricostruiva DOM e CSS nel foreignObject SVG, quindi Canvas, con font imposto al root `Segoe UI,Arial,sans-serif`, difforme dalla GUI. La copia duplicava CSS e rimappava solo alcuni selettori html/body. In r10: attesa `document.fonts.ready`; acquisizione stili computed prima delle classi export; copia sulla sola rappresentazione clonata; CSSOM remappata preservando specificità; nessun font nuovo. Stack live originale: `"Segoe UI Variable", "Segoe UI", Inter, system-ui, -apple-system, BlinkMacSystemFont, sans-serif`. Le font disponibili dipendono da OS e browser; non si distribuiscono file font. Il renderer export resta SVG/Canvas, non una cattura nativa del compositor; non è promessa identità pixel-per-pixel del font tra piattaforme.

Test con sei valori sintetici reali nel DOM: Current 306,0 ms, Average 242,4 ms, Min 228,0 ms, Max 12345,6 ms, Loss 0,2%, Jitter 3,4 ms. In tre risoluzioni (1440×900, 1180×800, 384×832) i sei valori sono preservati; nella r10 tutti i 18 elementi clonati hanno family/size/weight/line-height/letter-spacing identici ai computed del live. Nella r9 tali 5 proprietà non erano fissate inline: 0/18 corrispondenze inline, non significa che tutti i glifi fossero diversi. Valori lunghi: la r10 permette a capo senza troncamento nelle immagini campione; la GUI live non viene modificata. Il confronto PNG evidenzia anche il corretto recupero di selettori per legenda e informazioni del grafico. Immagini e JSON in evidenze/.

Sistema unico già condiviso manuale/batch: 20 PNG batch generati tramite funzioni di produzione (12 desktop: 3 temi × 2 scale × 2 aree; 8 su quattro viewport mobili), 1 manuale successivo; tutti PNG decodificabili, contengono pixel RTT, distinti, nessun errore, ripristino preferenze tema/scala/area/periodo nella fixture. Salvataggio HTTP simulato in questa prova, backend export coperto dai test Go, non prova dell'effettivo salvataggio Windows. Stop/timeout e parametri coperti dagli script JS preesistenti; modalità Focus preservata nel codice e test grafici, non tutte le combinazioni fisiche testate.

## 4. Invariante renderer e backend
- SHA-256 blocco JS da drawHistoryCharts a mobileViewportMetrics, identico r9/r10: `c1734d1bc36afb4159e7979d4a9bbedc57e7ff9dbb3f7f7550b4b0f0e28e9650`.
- Intero prefisso JS prima di isAndroidLikeClient byte-per-byte identico, include il renderer e le statistiche; gli altri hunk sono solo shell, export e cache.
- SHA-256 intero web/style.css identico: `4a6c25bd44dd6a46776d214700b049eb921904fc10504d728be8c8d743fb3c73`.
- Tutti i 71 file Go identici, incluse misurazioni, scheduler, WinMTR, storico, CSV, sicurezza, HTTPS, API e test.
- Canvas live identico in 3/3 risoluzioni a stessi dati e configurazione (hash data URL; vedi comparison.json). Anche gli screenshot nativi delle schede live sono identici in ogni coppia. Nessuna prova nuova di un tooltip su dispositivo reale o sessione Live prolungata: restano invariati codice e test grafici.

## 5. RAM e CPU
Conservate tutte le ottimizzazioni Go r9/r8. In export eliminato il resize sintetico, ridotto redraw duplicato, rilascio esplicito img/canvas nel finally e limitati decoder e canvas a 36 milioni di pixel; limite di dimensione 24000px preesistente. Export enormi vengono ridimensionati per contenere la memoria e rimane il limite di dimensione; non è una misura del picco complessivo (SVG, stringhe, buffer e PNG richiedono memoria aggiuntiva). Nessun burn-in di 20 ore o benchmark RAM/CPU reale svolto. La copia degli stili ha un costo CPU transitorio che va verificato durante batch grandi.

## 6. Risultati realmente eseguiti
| Verifica | Esito | Ambiente |
|---|---|---|
| go vet ./... | PASS | Linux |
| GOOS=windows GOARCH=amd64 go vet ./... | PASS | analisi cross-platform |
| go test -count=1 ./... | PASS, 4 pacchetti | Linux |
| 15 script di regressione Node | PASS | JS |
| 9 layout tablet desktop UA | PASS dopo fix | Chromium emulato |
| 45 tap e 9 scroll programmatici / rotazioni | PASS | fixture Chromium |
| 5 layout modale batch, 20 PNG + 1 manuale | PASS | fixture Chromium |
| 6 PNG di confronto r9/r10, 18/18 computed match r10 | PASS | fixture Chromium |
| 3/3 Canvas live identici | PASS | Chromium |
| Go build Windows GUI + debug | PASS | cross-compilazione |
| Seconda compilazione GUI, output diverso percorso | PASS, byte identici | cross-compilazione, stessa toolchain/cache |
| PE32+ x86-64 / Windows GUI | PASS | header PE |
| Avvio binario Linux, HTTPS loopback | PASS avvio/bind | Linux, data isolati |
| Navigazione tramite server Linux reale | BLOCCATO | Chromium: ERR_BLOCKED_BY_ADMINISTRATOR; non aggirato |
| Chrome Android e Microsoft Edge Android reali | NON ESEGUITI | dispositivi non disponibili |
| Samsung Internet reale | NON ESEGUITO | dispositivo non disponibile |
| iOS/iPadOS Safari/WebKit | NON ESEGUITI | dispositivi/engine non disponibili |
| Windows x64 runtime, ICMP/WinMTR reali, Tailscale, burn-in | NON ESEGUITI | nessun host Windows di prova |

Il backend Linux è stato avviato su HTTPS loopback, con data isolati, poi arrestato. Non è stato possibile aprire il browser tramite server reale per policy dell'ambiente; i test frontend sono stati fatti su HTML/CSS/JS di produzione con fixture. Non equiparare emulazione e dispositivi fisici. Nessuna dichiarazione di validazione definitiva.

## 7. Compilazione e sicurezza
Toolchain fornita Go 1.27.4. `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 GOTOOLCHAIN=local go build -trimpath -buildvcs=false -ldflags=-H=windowsgui -o NOCAtlas.exe .` Eseguito realmente, codice sorgente e asset inclusi via embed. Ripetizione stessa compilazione con output diverso: identica. Debug solo nel SOURCE. Versione ufficiale invariata, modalità portable e Windows GUI; nessun servizio, installatore, UPX o Electron. Nessun cambio a HTTPS o autenticazione. Go vet e test non equivalgono a penetration test o scansione CVE completa. Le risorse e gli script esistenti rimangono invariati. SHA-256 EXE: `27e6074ed5f373adbfaba74fe667e7dc3a0fb8583463c409429b0edc33e95a68`.

## 8. Valutazione comparativa (giudizio tecnico, non certificazione)
| Aspetto | r9 | r10 | Base del giudizio |
|---|---:|---:|---|
| Scroll tablet UA desktop in fixture | 4/10 | 9/10 | difetto riprodotto e test superati |
| Coerenza tipografica export in fixture | 6/10 | 9/10 | proprietà computed e immagini |
| Preservazione Canvas live | 9/10 | 9/10 | byte e hash identici |
| Batch screenshot in fixture | 8/10 | 9/10 | configurazioni e PNG, cleanup |
| Backend/misurazioni | non rivalutato | invariato | tutti i Go identici e unit test |
| RAM/CPU Windows prolungati | non rivalutato | da collaudare | nessun burn-in nuovo |
| Compatibilità reale Chrome/Edge portrait | insufficiente secondo utente | da collaudare | nessun tablet fisico |

## 9. Collaudo raccomandato (prima dell'adozione)
Installare in cartella nuova, copia a programma fermo dei dati della r9, verifica checksum prima della copia, lasciare originale intatto. Sul tablet: Chrome ed Edge aprendo direttamente in verticale, scroll dashboard/monitor/WinMTR/eventi/impostazioni, tap, rotazione ripetuta, refresh, sessione sito desktop e mobile; verificare Samsung Internet in entrambi gli orientamenti. Ripetere smartphone e notebook; confrontare export 6h/24h con stessa configurazione e valori. Verificare focus, scala, tooltip, ICMP/WinMTR IPv4/IPv6 reali, persistenzа impostazioni, HTTPS LAN/Tailscale, RAM/CPU in batch di molte destinazioni e durante almeno 20 ore. Se un blocco persiste, conservare video e dettaglio viewport/user agent, console e network; non promuovere la r10. Per rollback riavviare l'originale r9 a istanza chiusa.

## 10. Evidenze e riproducibilità
Evidenze sintetiche in `evidenze/`: log, PNG prima/dopo, JSON delle acquisizioni, script di verifica (solo path adattati, non una nuova esecuzione). Per rieseguire in Linux con Python, Playwright, Chromium, BeautifulSoup e Pillow: impostare `ATLAS_SOURCE` al percorso del SOURCE estratto r10 e `ATLAS_R9_SOURCE` alla r9 originale estratta, quindi lanciare `python capture_test.py`, `python compare.py`, `python probe-desktopua.py`, `python touch.py` da evidenze. Non sono distribuiti gli screenshot/video personali originali, solo materiale sintetico dei test. I log della prova HTTP bloccata non sono allegati perché contenevano un token monouso. Le liste di file modificati e gli hash sono inclusi. Gli archivi originali r9 sono rimasti intatti. Non sono state introdotte modifiche fuori ambito nel motore o nel font live.
