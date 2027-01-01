# NOC Atlas v1.0.0 Stable - Premium GUI Responsive: Report QA

**Data:** 20 novembre 2026  
**Versione visualizzata:** `1.0.0-stable` (invariata)  
**Build:** Windows x64 EXE_ONLY, Go 1.27.3, PE32+ GUI senza console  
**Stato:** **TEST CANDIDATE**, collaudo nativo Windows e dispositivi fisici ancora necessario.

## 1. Base e integrita'

La base di confronto e' la candidata **NOC_Atlas_v1.0.0_Stable_GUI_Unificata_SOURCE_2026-11-20.zip** gia' funzionante. Gli archivi originali sono rimasti intatti. Il lavoro e' avvenuto in una copia separata. **Nessun file Go e nessuna dipendenza** sono stati modificati: motori ICMP IPv4/IPv6, WinMTR, scheduler, persistenza, gestione storici, API e TLS non sono stati riscritti.

- File originali confrontati: 929.
- File preesistenti modificati (14): `NOCAtlas.exe`, `NOCAtlas_DEBUG.exe`, `web/stable_v100_batch_delete_test.js`, `web/sw.js`, `web/stable_v100_scale2000_profile_test.js`, `web/stable_v100_scale1000_profile_test.js`, `web/app.js`, `web/stable_v100_unified_tablet_qa_test.js`, `web/stable_v100_auth_transport_test.js`, `web/stable_v100_android_xscroll_test.js`, `web/stable_v100_bulk_screenshot_test.js`, `web/stable_v100_bulk_android_layout_test.js`, `web/style.css`, `web/index.html`.
- File rimossi: 0; file aggiunti al codice applicativo prima del packaging: 0.
- Eseguibile `NOCAtlas.exe` SHA-256: `9475b767339322a3ac20f47cec303dfb52cd183ffb327923da11b653a0eda861`.

## 2. Correzioni eseguite

1. **Live Monitor responsive:** occupa una singola colonna e cede tutta la larghezza utile al grafico sui dispositivi smartphone/tablet, compresa la modalita' sito desktop Android con viewport piu' ampia; eliminata la colonna permanentemente riservata alla lista sotto queste condizioni.
2. **Destinazioni ed Eventi su richiesta:** due pulsanti nel Live Monitor aprono il pannello Monitor/Eventi **esistente**, senza duplicare il motore eventi o i dati. Il pannello puo' essere chiuso con pulsante, tocco sullo sfondo oppure `Esc`.
3. **Pannello portale responsive:** il pannello originale viene temporaneamente collocato direttamente nel body quando si usa il layout mobile/tablet, prevenendo gli stacking context che rendevano il pulsante di chiusura non cliccabile. Al ritorno a desktop, viene ripristinata la posizione originaria.
4. **Selezione/rotazione:** la selezione di una destinazione chiude il pannello a comparsa; durante il cambio orientamento il layout e la posizione vengono aggiornati.
5. **Altezza dei grafici:** CSS dedicato a smartphone/tablet nei due orientamenti; nessuna modifica alla raccolta dati, ai periodi 24h/7d/30d o al downsampling.
6. **Service worker:** namespace cache aggiornato in HTML, JS e SW; aggiornata la relativa aspettativa dei test automatici, senza rimuovere le altre verifiche.
7. **Desktop:** non modificata la disposizione del pannello laterale nella modalita' desktop ordinaria.

## 3. Test conclusi

| Test | Risultato | Limite |
| --- | --- | --- |
| `go test ./...` (4 package) | PASS | Simulazione / unit test, non carico operativo reale |
| `go test -race` (4 package, eseguito in gruppi) | PASS | Race detector Linux, non Windows nativo |
| `go vet ./...` Linux | PASS | Static analysis |
| `GOOS=windows GOARCH=amd64 go vet ./...` | PASS | Static analysis cross target |
| 10 test JS esistenti (WinMTR Android, HTTPS, grafici, screenshot, batch delete, 2000 monitor, ecc.) | PASS | Prove automatiche esistenti |
| Chromium browser: 8 viewport simulati (smartphone/tablet, verticale/orizzontale e desktop) | PASS | Modello GUI con dati simulati, non misure hardware |
| Apertura/cambio scheda/chiusura del pannello | PASS | Chromium simulato |
| Rotazione 800x1280 -> 1200x800 -> 800x1280 | PASS | Chromium simulato |
| Selezione di un monitor e richiusura del pannello | PASS | Mock dati monitor con codice `selectMonitor` reale |
| Ritorno alla modalita' desktop e ripristino della struttura originale | PASS | Chromium simulato |
| Confronto screenshot desktop 1366x768 e 1920x1080 | PASS, contenuto principale invariato | Area x>=235, y>=80 pixel identica; non dichiarata identita' dell'intera schermata |
| Build Windows x64 con Go 1.27.3, formato PE32+ GUI | PASS | EXE non avviato in Windows qui |
| Build Linux isolata di verifica e richieste HTTPS | PASS | Runtime Linux, non Windows |
| HTTPS `/`, `/app.js`, `/style.css`, `/sw.js`, `/api/health` | PASS (HTTP 200) | Certificato locale temporaneo in safe mode |
| Risposta `/api/health` versione | `1.0.0-stable` | Conferma versione runtime Linux |

**Misure altezza canvas in simulazione:** tablet verticale 800x1280: 480px; tablet orizzontale 1200x800: 416px; viewport tablet compatta 960x600: 285px; smartphone verticale 430x930: 316px; smartphone orizzontale 930x430: 232px. Le altezze sono *misure Chromium con classi responsive simulate*, non valori hardware garantiti su DOOGEE.

## 4. Verifiche ancora necessarie

- **DOOGEE Tab E3 e Galaxy S25 Ultra fisici**: GUI verticale/orizzontale, gesture touch, viewport e modalita' sito desktop Chrome Android.
- **Browser reali**: Edge, Firefox, Brave, Samsung Internet e Safari non direttamente collaudati in questa sessione (solo Chromium simulato).
- **Windows reale**: apertura EXE, LAN/Tailscale, singola istanza, persistenza, WinMTR IPv4/IPv6 e ICMP reali.
- **Lungo periodo / prestazioni**: carico sostenuto a 500–2000+ destinazioni, CPU, memoria, eventi, screenshot reali e grafici storici non certificati da questa suite.
- **Grafico originariamente vuoto**: verificare con una destinazione effettivamente selezionata e con dati ricevuti. L'intervento recupera lo spazio del pannello; non inventa dati ne' nasconde un problema di acquisizione del grafico.
- Stato «In pausa manuale»/«Scheduler operativo»/«running»: da verificare semanticamente con dati reali, senza modificare la logica scheduler.

## 5. Precauzioni per collaudo e rollback

1. Conservare integralmente le precedenti build e fare backup della cartella `data` e delle configurazioni.
2. Estrarre la nuova ZIP in una cartella separata; **non** avviare contemporaneamente due istanze.
3. Provare prima il Live Monitor con una destinazione realmente selezionata, poi i pulsanti Destinazioni/Eventi, la rotazione e WinMTR (scroll touch e statistiche).
4. Se il frontend mostra il vecchio layout dopo l'aggiornamento, verificare che il service worker/cache del browser abbia acquisito la nuova revisione, prima di attribuirlo al programma.
5. Qualsiasi difetto sul campo comporta il ritorno alla precedente build senza alterare i dati.

**Conclusione:** candidata correttiva compilata e QA automatica completata con esito positivo. Nessuna certificazione di assenza totale di regressioni: restano indispensabili collaudi Windows e Android reali.
