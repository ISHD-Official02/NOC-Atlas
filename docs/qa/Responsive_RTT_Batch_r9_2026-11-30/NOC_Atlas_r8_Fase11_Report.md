# NOC Atlas v1.0.0 Stable Portable — Fase 11

Data: 30/11/2026. Candidata cumulativa Fasi 4–10. Collaudo parziale in ambiente Linux, non certificazione Windows/Android.

## Verifica della candidata Windows

- Checkpoint Fase 10 e report: SHA-256 verificati; ZIP: CRC senza errori.
- NOCAtlas.exe e NOCAtlas_DEBUG.exe nel checkpoint identici byte per byte ai binari della copia di lavoro. GUI PE x86-64, subsystem 2, Go 1.27.4, CGO=0; binario GUI identico alla ricompilazione riproducibile Fase 10.
- SHA-256 GUI: `f2b98d1e377204690df88a4162854cd105674bd0c6b2dab9a3228b547bc1bdc9`.
- Confronto della copia di lavoro con la r8 estratta: 1066 → 1068 file; 19 differenze già previste (17 file del checkpoint + 2 binari). Nessun file Go di produzione differente. Nessuna modifica al codice durante questa fase.
- SHA-256 SOURCE originale: `a7d5201c25f457c0cbceaa5b9c906ce81f7006d6729de3b1724464e74488b71d`.
- SHA-256 EXE_ONLY originale: `429ff63e07ee12cc93d596a7909ba83f1c7721c190a719d559a1beb277e4c9db`.

## Test runtime effettivi

Ricompilazione separata del medesimo sorgente per Linux AMD64 con Go 1.27.4, CGO=0, in una cartella di prova isolata, senza dati utente. Avvio sulla sola interfaccia loopback HTTPS. Nessun binario Linux destinato alla release. 26 asserzioni superate, 1 prova browser bloccata. Le prove PNG utilizzano i PNG sintetici prodotti dal renderer Chromium nella Fase 9, inviati alle API reali con sessione autenticata; non sono una nuova acquisizione live end-to-end da browser.

| Verifica | Esito | Dettaglio |
|---|---|---|
| Avvio Linux e bootstrap | PASS |  |
| Health pubblico HTTPS | PASS | 1.0.0-stable |
| API senza sessione rifiutata | PASS |  |
| HTTP in chiaro non utilizzabile | PASS | 400 |
| Bootstrap autenticato | PASS |  |
| Bootstrap monouso | PASS |  |
| Sessione amministratore | PASS |  |
| Asset incorporato index.html | PASS | 725080ba046331ebd067a426d91fb8112af00fb35e30d7890cbbacacbd659432 |
| Asset incorporato app.js | PASS | 21b73ddf4f1b3ed53d62a07bbf7f814759ea24148d70d2ae64aa556548764ae7 |
| Asset incorporato style.css | PASS | 4a6c25bd44dd6a46776d214700b049eb921904fc10504d728be8c8d743fb3c73 |
| Asset incorporato sw.js | PASS | 87bcfeaaa7d80745491e97c67a64ac4501f4b1f98bcda4038c8164b3483bc43d |
| Seconda istanza bloccata Linux | PASS |  |
| Scrittura cross-origin bloccata | PASS |  |
| Aggiunta Loopback IPv4 | PASS | m_12ca17b49af2289436f3 |
| Aggiunta Loopback IPv6 | PASS | m_eff8e7ca506627fe15dd |
| API stato monitor m_12ca17b49af2289436f3 | PASS | {"sent": 0, "received": 0, "state": "WARNING", "lastLatencyMs": 0, "lossPercent": 0} |
| API storico m_12ca17b49af2289436f3 | PASS | 5977 |
| API stato monitor m_eff8e7ca506627fe15dd | PASS | {"sent": 0, "received": 0, "state": "WARNING", "lastLatencyMs": 0, "lossPercent": 0} |
| API storico m_eff8e7ca506627fe15dd | PASS | 5129 |
| PNG batch salvato/scaricato hybrid_full_area-on | PASS | exports/Screenshot_Automatici/20261130_015100_a1b2c3d4/7d/hybrid_full_area-on_m_12ca17b49af2289436f3_7d_2026-11-30_00-54-57_000_494dcc4e.png |
| PNG batch salvato/scaricato light_full_area-on | PASS | exports/Screenshot_Automatici/20261130_015100_a1b2c3d4/30d/light_full_area-on_m_12ca17b49af2289436f3_30d_2026-11-30_00-54-57_000_51255061.png |
| PNG manuale separato | PASS | exports/screenshots/monitor_manual_2026-11-30_00-54-57_000_2fac6853.png |
| PNG non valido rifiutato | PASS |  |
| Browser Chromium HTTPS locale | BLOCK | Page.goto: net::ERR_BLOCKED_BY_ADMINISTRATOR at https://127.0.0.1:55419/ Call log:   - navigating to "https://127.0.0.1:55419/", waiting until "load"  |
| Arresto e salvataggio | PASS |  |
| Riavvio e persistenza delle destinazioni | PASS |  |
| Arresto finale | PASS |  |

## Regressioni rieseguite

- 15/15 script di test JavaScript, eseguiti sulla copia usata per la compilazione Windows.
- 8/8 test Go mirati: TestBulkScreenshotPathsAndValidation, TestBulkScreenshotSaveDownloadAndManualIsolation, TestBulkScreenshotRejectsInvalidMonitorAndPeriod, TestHTTPSOnlyDashboardAccessExposesNoHTTPService, TestHTTPSOnlyDiagnosticsParsesPrimaryPort, TestStableV100TailscaleServeHTTPSProxyOriginAndSecureCookie, TestStableV100ForwardedHTTPSHeadersIgnoredFromLANClient, TestStableV100HTTPAndHTTPSSessionsRemainSeparated.
- Le evidenze della Fase 9 (180 test Go, race detector 4 package, prove Chromium offline 15+12+12 scenari e 21 PNG) restano valide per il medesimo sorgente, ma non sono state tutte rieseguite nella Fase 11.

## Limiti e criteri di accettazione sul campo

- Windows/Wine assente: nessun avvio effettivo del PE, nessuna prova dei CMD, della gestione mutex Windows, di ICMP Windows o WinMTR reale.
- Il backend Linux ha riconosciuto IPv4 e IPv6 e prodotto storico, ma entrambi i monitor riportavano 0 inviati/0 ricevuti e `noSample`: il sorgente Linux restituisce «ICMP Windows API disponibile solo nella build Windows». Nessuna prova RTT/loss reale. Non conteggiare questa prova come validazione del motore ICMP.
- Chromium ha bloccato la navigazione HTTPS locale con ERR_BLOCKED_BY_ADMINISTRATOR. Rimangono le prove offline della Fase 9, non una conferma della GUI live né di Chrome/Samsung Internet su Android reale.
- RAM: nessun nuovo burn-in; conservate le ottimizzazioni r8 e i risultati del test accelerato Fase 9. Verificare working set, memoria privata e stabilità dopo 20/48/72 ore e 7 giorni con carico reale comparabile.
- Baseline RTT per browser (decisione Fase 7), alert lato server invariati. Verificare sul campo una destinazione stabile ad alto RTT, un picco, un degrado persistente e il cambio fra soglie adattive e fisse. Controllare anche la resa delle esportazioni mobili.
- Collaudo reale: testare copia portable separata con i dati copiati a programma arrestato; verificare avvio locale/LAN HTTPS, Tailscale, singola istanza, persistenza, ICMP IPv4/IPv6, WinMTR IPv4/IPv6, screenshot manuali e batch, stop job e ripristino preferenze. Verificare Chrome e Samsung Internet in verticale/orizzontale, su smartphone/tablet, senza tagli o blocchi. Non sostituire la r8 operativa prima di questi controlli.

## Esito

Collaudo disponibile superato, con verifiche Windows e Android reali ancora aperte. La candidata può passare alla preparazione dei pacchetti finali come candidata da validare sul campo, non come build certificata priva di regressioni. Nessuna nuova compilazione Windows necessaria per il solo confezionamento, salvo problemi emersi nel collaudo.
