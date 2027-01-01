# NOC Atlas v1.0.0 Stable — Premium GUI DockFix, rapporto QA

**Data:** 20 novembre 2026  
**Versione applicativa:** `1.0.0-stable` — invariata  
**Target:** Windows x64 Portable, Go 1.27.3, EXE_ONLY GUI senza console  
**Stato:** **TEST CANDIDATE**, non ancora certificata su Windows e Android fisici.  
**Sorgente di riferimento:** `NOC_Atlas_v1.0.0_Stable_Premium_GUI_SOURCE_2026-11-20.zip`.

## Correzioni mirate

- Il pannello a comparsa **Destinazioni / Eventi** rimane attivo su smartphone e tablet; la UI desktop tradizionale rimane invariata.
- Il titolo dei monitor ora occupa una colonna flessibile invece di essere compresso da una griglia desktop a cinque tracce, eliminando le lettere disposte in verticale.
- Barra `N di N monitor` separata dal contenuto scorrevole, non sticky e mai dentro lo spacer della lista virtualizzata.
- Campo ricerca: un unico bordo visibile; input interno senza bordo duplicato.
- Altezza coerente per le card nel pannello responsive (82 px) con passo virtualizzato da 90 px e gestione della selezione multipla.
- Smartphone molto stretti (fino a 320 CSS px): colonne laterali ridotte, testo non spezzato in verticale.
- Smartphone in orizzontale a bassa altezza: ridotti esclusivamente gli spazi decorativi, mantenendo ricerca, filtri e comandi; esempio 930×430, altezza area lista da **7 px** a **113 px** in simulazione.
- Aggiornato in modo coordinato il service worker e i cache-buster (`responsive-premium-dockfix-20261120-r2`).

## Verifiche concluse

| Controllo | Risultato | Ambito |
|---|---|---|
| Test JavaScript | **PASS: 11** | WinMTR Android scroll, HTTPS/auth, screenshot singoli/multipli, grafici, gestione 1000–2000 target, tab Eventi e geometria Dock |
| `go test ./...` | **PASS: 4 package** | Linux, test Go |
| `go test -race ./...` | **PASS: 4 package** | Race detector su Linux |
| `go vet ./...` Linux e Windows | **PASS** | Analisi statica |
| Compilazione Windows x64 con Go 1.27.3 | **PASS** | PE32+ GUI senza console |
| Suite interattiva Chromium | **PASS: 12 viewport** | Smartphone, tablet, verticali, orizzontali, desktop |
| 533 e 2000 destinazioni simulate | **PASS** | Lista, contatore, selezione multipla, scroll virtuale fino all'ultima destinazione quando abilitato |
| Layout in orizzontale molto basso (568×320) | **PASS** | Lista scorrevole e comandi accessibili; il viewport lista misura 60 px |
| Confronto visivo desktop 1366×768 e 1920×1080 | **PASS** | Contenuto centrale pixel-identico alla precedente Premium GUI nei test simulati |
| HTTPS isolated smoke test | **PASS** | `/`, `style.css`, `app.js`, `sw.js`, `/api/health` rispondono 200 e API conferma `1.0.0-stable` |
| Confronto backend | **PASS** | 65 file `.go`, `go.mod` e `go.sum` byte-per-byte identici |
| Archivi ZIP e hash | **PASS** | Verificati dopo il packaging |

**Misure concrete in Chromium simulato:** su smartphone 320×568 la larghezza utile del nome è 112 px; 430×930: 178 px; tablet 800×1280: 228 px. Le righe mantengono un'anteprima ellittica dove il nome è lungo e i dati completi nel loro attributo di dettaglio. Nessun cambiamento al monitoraggio reale è implicato da questi test.

## Limiti e controlli necessari sul campo

- **Windows reale:** avvio dell'EXE, persistenza, singola istanza, LAN, Tailscale, certificato, ICMP IPv4/IPv6 e WinMTR IPv4/IPv6 con dati reali.
- **DOOGEE Tab E3 e Galaxy S25 Ultra:** verticalità, orizzontalità, campo di ricerca con tastiera, scroll touch, filtri, selezione, chiusura pannello, rotazione, Chrome con modalità sito desktop.
- **Altri browser:** test diretti non eseguiti su Firefox, Edge, Samsung Internet, Brave o Safari; qui è stato utilizzato Chromium.
- **Lungo periodo:** non eseguito burn-in con 500–2000 target reali; i controlli di virtualizzazione sono simulati. La lista non virtualizzata su alcuni viewport smartphone mantiene il comportamento già presente, quindi non si dichiara una nuova ottimizzazione prestazionale universale.
- **Grafico vuoto:** in caso di assenza di dati reali occorre diagnosticare la selezione del monitor e l'API; nessuna modifica ne altera acquisizione, aggregazione o grafico.
- **Scheduler «in pausa manuale» / «running»:** semantica non cambiata, da investigare con runtime reale.

## Integrità e percorso di rollback

- Tutti gli archivi originali sono rimasti invariati. File preesistenti modificati rispetto alla precedente Premium GUI: 14 (`NOCAtlas.exe, NOCAtlas_DEBUG.exe, web/stable_v100_batch_delete_test.js, web/sw.js, web/stable_v100_scale2000_profile_test.js, web/stable_v100_scale1000_profile_test.js, web/app.js, web/stable_v100_unified_tablet_qa_test.js, web/stable_v100_auth_transport_test.js, web/stable_v100_android_xscroll_test.js, web/stable_v100_bulk_screenshot_test.js, web/stable_v100_bulk_android_layout_test.js, web/style.css, web/index.html`). Nuovi file nel progetto prima di documentazione QA: 1 (`web/stable_v100_premium_dock_fix_test.js`). File rimossi: 0.
- **Nessuna modifica ai motori Go**, a dipendenze, scheduler, API, TLS, WinMTR, storico e gestione screenshot; sono state modificate soltanto UI/cache e verifiche.
- Compilazione `NOCAtlas.exe` SHA-256: `fa8f09fbeaf58bba46e74a9fe4654b2a9a2f450812beaa1fd3df32a33babb828`.
- Eseguire backup delle cartelle `data` e della configurazione, utilizzare una cartella separata, non avviare due istanze contemporaneamente e ripristinare la build precedente in caso di problemi.

**Conclusione:** i difetti responsive riprodotti sono corretti nelle prove automatiche; la release rimane una candidata da verificare sui dispositivi fisici.
