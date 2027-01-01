# NOC Atlas v1.0.0 Stable Portable — Fase 2
## Audit statico mirato della Signal MemoryFix r8

Base: SOURCE ZIP del 28/11/2026, SHA-256 `a7d5201c25f457c0cbceaa5b9c906ce81f7006d6729de3b1724464e74488b71d`. Nessuna modifica al progetto; nessuna compilazione. Inventario: 1.066 file, 71 Go (20.182 righe), 17 JS, app.js 6.632 righe, style.css 14.291 righe. Sono state ispezionate le aree di codice rilevanti e i report preesistenti; non si certifica una revisione manuale riga per riga di ogni file.

## Risultati e interventi da progettare

| ID | Evidenza nel sorgente r8 | Decisione proposta |
|---|---|---|
| GUI-01 | `web/app.js:5201` attiva `android-document-xscroll-v1098` per Android. `web/style.css:13325–13400` impone un documento con larghezza minima del workspace di 760px in verticale, 1180px in orizzontale, oltre a precedenti regole di scroll. | Correggere ownership dello scroll e larghezze per le sezioni responsive; non sopprimere lo scroll nativo delle tabelle WinMTR. La causa esatta del blocco completo Chrome deve essere riprodotta in browser. |
| GUI-02 | `web/app.js:2669–2674` costruisce righe destinazioni con checkbox, testo, metriche, azioni; `web/style.css:1680, 7796–7907, 8082–8124` contiene diverse griglie e vincoli di larghezza/line clamp, alcuni associati a classi legacy. | Controllare cascata effettiva, impaginare testi/IP, metriche e pulsanti senza tagli, controllare import CSV, vuoti e nav; non dedurre che tutte le regole legacy siano attive. |
| GUI-03 | `web/index.html:307` e seguenti, `web/style.css` strati storici delle schede statistiche e layout Live. | Verificare contenimento valori e unità con viewport reali/simulati e numeri lunghi, preservando il renderer. |
| GUI-04 | `web/app.js:4307–4324` posiziona il tooltip usando viewport e dimensioni; CSS finale `#chartTooltip` limita altezza e usa overflow hidden. | Verificare viewport visuale mobile e leggibilità delle informazioni, senza perdere hover/Live/Focus. |
| RTT-01 | `web/app.js:4667–4700` (drawPrecisionChart) usa settings.highLatencyMs (default 150), Critical=max(1.8*Warning,250). Colora picchi e bande con soglia assoluta. `internal/core/app.go:4799` determina HIGH LATENCY mediante soglia configurata per monitor. | Baseline per destinazione con campioni sufficienti, robusta ai picchi e protetta da deriva; preservare soglie assolute esplicite e semantica degli eventi, separare eventuali cambi alla classificazione globale dalla sola resa grafica. Verificare coerenza tra grafico e timeline. Nessun algoritmo definitivo scelto in questa fase. |
| EXP-01 | `web/app.js:6376,6428–6508` combina destinazioni × periodi, serializza i render, controlla corrispondenza monitor/periodo, gestisce stop ed errori; salva/ripristina vista, monitor, periodo. `web/index.html:673–680` non offre configurazioni grafiche multiple. `internal/server/router.go:1059–1067,1368–1425` salva con sessione/periodo e nome monitor-ID-periodo-timestamp. | Aggiungere configurazioni selezionabili (tema, scala, riempimento, secondo specifica), conteggio comprensivo e nomi univoci; ripristinare preferenze iniziali anche dopo stop/errori. Conservare percorso, elaborazione seriale e screenshot singolo. |
| RAM-01 | `internal/core/app.go:930–975,1211–1263` limita capacità storico e coda, anche nei retry; `memory_r8_test.go` contiene 6 test mirati. | Proteggere queste funzioni; nessun cambiamento non necessario, test mirati prima di release. Feedback reale utente: 367,8 MB dopo >20 h; singolo rilevamento, non prova assenza leak. |
| MTR-01 | `internal/core/app.go:1767–1771,3947–3948` normalizzazione concorrenza e capacità; `internal/network/ping_windows.go` handle ICMP IPv4/IPv6 chiusi con defer; esistono test dedicati. | WinMTR dichiarato funzionante dall'utente, nessun intervento al motore. Verifiche di non regressione obbligatorie. |
| SEC-01 | `internal/server/router.go` controlli origin/sessione/rate limit e validazione salvataggio screenshot; `main.go`, `tls_local.go` e file single_instance presenti. | Mantenere HTTPS-only, singola istanza e controlli export; non allentare la sicurezza. Audit di sicurezza esaustivo e test runtime ancora da effettuare. |

## Test eseguiti in questa sessione
- SHA-256 del SOURCE originale ricalcolato: corrisponde al valore di fase 1.
- `sha256sum -c SHA256SUMS.txt`: exit 0, 1.065/1.065 file verificati dopo audit.
- `node --check` per 17 JS: nessun errore. Node v22.16.0.
- 13/13 script JS eseguiti con Node: PASS (phase2_history_race_test, android_xscroll, auth_transport, batch_delete, bulk_android_layout, bulk_screenshot, graph, phone_compact_qa, premium_dock_fix, scale1000_profile, scale2000_profile, screenshot_program_folder, unified_tablet_qa).
- Nota: `stable_v100_android_xscroll_test.js` impone esplicitamente le larghezze 760/1180px. Il PASS dei test esistenti non è prova di compatibilità con il requisito di eliminare overflow indesiderato, né un test su dispositivo reale.
- `GOTOOLCHAIN=local go test ./...`: bloccato prima dell'esecuzione; Go locale 1.23.2, go.mod richiede almeno 1.27.1. Nessun esito Go nuovo. Il report storico r8 dichiara Go 1.27.4 e test Go positivi, ma non costituisce ripetizione di quei test oggi.

## Limiti e prossima fase
Non eseguiti test nativi Windows, Chrome Android/Samsung Internet reali, burn-in, misurazioni live o esportazioni PNG. Non esaminati ancora integralmente i tre video e il RAR (fase 3). Audit statico mirato concluso; audit integrale runtime non certificato. Nessuna nuova build, nessun file originale modificato. Prossimo passo: analisi del materiale visivo separatamente, iniziando dal video smartphone e dalla riproduzione del blocco Chrome in verticale.
