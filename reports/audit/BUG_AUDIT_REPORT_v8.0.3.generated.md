# BUG_AUDIT_REPORT_v8.0.3.generated

Build: 2026-07-13 12:42:20 UTC
Base: v8.0.2 Windows Mobile Landscape Rotation And WinMTR Decimal Precision Fix
Versione: v8.0.3 Windows 300Plus Targets Performance Profile And Scheduler Optimization

## Problemi trattati

- Uso reale con oltre 300 destinazioni e intervallo 30 secondi.
- Profilo 200+ non più sufficiente per liste oltre 300 server.
- Necessità di evitare burst simultanei di ping.
- Necessità di esporre diagnostica scheduler/backpressure.
- Necessità di mantenere nomi completi destinazione senza abbreviazioni aggressive.

## Fix applicati

- Aggiunti profili Large Scale / 300+ Targets e Large Scale / 500+ Targets.
- Normalizzazione profili 300+/500+ con intervallo minimo 30s, refresh UI più conservativo, grafici più leggeri e alert meno rumorosi.
- Migliorato spread deterministico iniziale: 300+ usa circa il 92% della finestra, 500+ circa il 95%.
- Aggiunto backpressure timeout per l'acquisizione worker, con retry breve e contatore skippedBackpressure.
- Aggiunti contatori diagnostici burstMax, burstTarget, skippedBackpressure.
- Aumentato limite nome monitor a 220 caratteri per preservare destinazioni lunghe.

## File principali modificati

- internal/core/app.go
- internal/core/health_v8.go
- internal/core/performance_300plus_v803_test.go
- web/app.js
- web/index.html
- web/sw.js
- VERSION.txt, README.txt, CHANGELOG.txt

## Non modificato

- ICMP RAW
- Packet loss RAW
- Sent/Recv
- WinMTR RAW
- Precisione decimale WinMTR v8.0.2
- LAN Production
- RAM/retention bounded
- Mobile UX v8.0.2
- Desktop layout, temi, screenshot WYSIWYG
- CSV import format

## Test eseguiti

- node --check web/app.js
- node --check web/sw.js
- go test ./...
- go vet ./...
- go test -race ./...
- build Windows x64 GUI
- build Windows x64 DEBUG
- verifica ZIP

## Limiti noti

La validazione 24/7 reale con 300+ destinazioni deve essere eseguita sul PC Windows dell'utente, con lista CSV reale e smartphone collegato via LAN.
