# NOC Atlas v1.0.0 Stable — Unified Responsive GUI, TEST CANDIDATE

**Data:** 20 novembre 2026  
**Base della correzione:** `NOC_Atlas_v1.0.0_Stable_Tablet_GUI_SOURCE_2026-11-20.zip` (che deriva dalla candidata LARGE_SCALE 2000 del 02/11/2026).  
**Target:** Windows x64, portable, modalità EXE_ONLY, senza servizio Windows.  
**Compiler:** Go 1.27.3 (`GOOS=windows`, `GOARCH=amd64`, `CGO_ENABLED=0`, `-trimpath`, `-ldflags=-H=windowsgui`).  
**Versione interna invariata:** `1.0.0-stable`.

## Correzioni effettivamente integrate

1. **Grafico Live Monitor tablet**: rimosso il limite eccessivamente basso in orizzontale attraverso regole CSS responsive mirate. Dimensioni indicative misurate in Chromium: 800×1280 da 368 a 430 px; 1200×800 da 346 a 360 px; 960×600 da 204 a 340 px; 600×960 da 368 a 380 px. Canvas, calcoli, campionamenti, storico e screenshot non modificati.
2. **Monitor sotto il grafico**: mantenuta la selezione rapida. Il contatore/collegamento Destinazioni del layout tablet viene visualizzato in un footer separato dalla lista scorrevole, senza sovrapporsi alla finestra virtualizzata. La geometria virtualizzata tablet viene calibrata a 90 px per le schede del dock e a 104 px per il pannello laterale; valori desktop preservati.
3. **Eventi sotto il grafico**: pannello collegato alle cache reali di eventi e incidenti esistenti, con filtri funzionanti *Monitor selezionato*, *Tutti gli eventi*, *Critical* e *Recovery*. Il filtro specifico usa `monitorId` quando presente, per evitare associazioni errate tra nomi simili. Visualizzati massimo 12 eventi recenti; informazioni escapate. Mantenuta la pagina Eventi principale e aggiunto il collegamento rapido tablet **Apri Eventi**. Non sono introdotti nuovi endpoint né dati sintetici.
4. **Barra screenshot tablet**: nascosto il testo dei pulsanti di dimensioni ridotte lasciando icona, titolo e etichetta accessibile. I gestori degli screenshot restano invariati.
5. **Ricerca Monitor tablet**: correzione mirata dei bordi interni e degli spazi, senza alterare i filtri o il database.
6. **Cache frontend**: aggiornate in modo coerente le versioni di `style.css`, `app.js`, `sw.js` e il namespace del service worker, con riallineamento delle asserzioni di regressione sul valore atteso.

**Nessun cambiamento** ai file Go, al modulo Go, al motore ICMP IPv4/IPv6, al motore WinMTR IPv4/IPv6, alle API, allo scheduler, ai file di dati, ai formati di esportazione, alle funzioni di backup o alle librerie esterne.

## QA automatico eseguito

| Verifica | Risultato |
|---|---|
| Go 1.27.3 `go test ./...` su 4 package | PASS |
| `go test -race ./...` su 4 package | PASS |
| `go vet ./...` Linux | PASS |
| `GOOS=windows GOARCH=amd64 go vet ./...` | PASS |
| Cross-compilazione Windows x64 portable con sottosistema GUI | PASS |
| Cross-compilazione eseguibile diagnostico Windows x64 separato | PASS |
| 9 test di regressione JavaScript esistenti (WinMTR scroll, grafici, screenshot, HTTPS, 1000/2000+, eliminazione multipla, ecc.) | PASS |
| Nuovo test JavaScript: cache coerente, filtri Eventi, escaping log, identificazione monitor | PASS |
| Sintassi JavaScript (`node --check app.js`, `sw.js`) | PASS |
| Browser Chromium con HTML/CSS e classi responsive simulate | PASS per geometria specificata sotto |
| Differenze tra sorgente precedente e nuova candidata | 0 file Go modificati; 0 dipendenze modificate; 0 file eliminati |

### Riscontri responsive Chromium

Viewport CSS simulati: tablet 800×1280, 1200×800, 960×600, 600×960; smartphone 430×930 e 930×430; desktop 1366×768 e 1920×1080. Nelle prove con layout sintetico non è stato rilevato overflow orizzontale del documento; l'altezza calcolata del canvas smartphone e desktop è rimasta invariata. I confronti di screenshot desktop non sono certificazioni di identità pixel-per-pixel, poiché il layout contiene effetti grafici e condizioni di simulazione.

### Perché rimane una TEST CANDIDATE

Non è stato possibile eseguire il nuovo `NOCAtlas.exe` nativamente in Windows, né effettuare test manuali sul DOOGEE Tab E3, Galaxy S25 Ultra o sugli altri browser reali (Firefox, Edge, Samsung Internet, Safari, Brave). Sono inoltre **da confermare** in ambiente reale la fluidità con 533–2000 monitor attivi, il comportamento touch/rotazione, HTTPS da LAN e Tailscale, WinMTR reale e gli screenshot con storico reale. L'incongruenza visiva *In pausa manuale / Scheduler operativo / running* non è stata modificata senza un caso riproducibile e log di stato: resta da diagnosticare sul campo.

**Conclusione:** build correttiva unica compilata e testata automaticamente, da collaudare in parallelo alla cartella attuale. Le verifiche automatiche non dimostrano l'assenza assoluta di regressioni su tutti i dispositivi.

## Collaudo suggerito

1. Conservare gli archivi e un backup completo della cartella dati/configurazione funzionante.
2. Estrarre la nuova EXE_ONLY in **cartella separata**; non avviare contemporaneamente due istanze.
3. Verificare prima Live Monitor tablet verticale/orizzontale (grafico, monitor/eventi e filtri), quindi WinMTR touch e screenshot; controllare Samsung e desktop.
4. Verificare monitoraggio e dati reali, eventi, storico, report, HTTPS LAN/Tailscale e performance durante uso prolungato prima di sostituire la build stabile.
