# BUG AUDIT REPORT v9.0.0

Generated: 2026-07-16T17:13:26Z
Base: v8.3.0 Windows Definitive Latency Chart Reference Lock
Version: 9.0.0-windows-definitive-stable-measurement-core-and-winmtr-reference-edition

## Problema trattato
L'obiettivo è ridurre falsi positivi di packet loss e rendere verificabile la misura, soprattutto con 300+ target e WinMTR attivo.

## Fix applicati
- Semantica RAW centralizzata: Packet Loss RAW = ICMP inviati - ICMP ricevuti.
- Aggiunta classificazione per target: no loss, not sent, dns only, suspicious local, confirmed/probable, needs external validation.
- Campioni arricchiti con timestamp reali e delay scheduler/worker/queue.
- Backpressure/scheduler skip/expired/no sample separati dal packet loss.
- Reliability dashboard ed export CSV più espliciti.
- WinMTR throttling in Reliability Mode quando lo scheduler principale è sotto carico.
- Test anti shell-injection per ping/tracert esterni.

## File principali modificati
- internal/core/app.go
- internal/core/models.go
- internal/core/reliability_v820.go
- internal/core/measurement_v900.go
- internal/core/measurement_v900_test.go
- web/app.js

## Test eseguiti
- node --check web/app.js: OK
- node --check web/sw.js: OK
- go test ./...: OK
- go vet ./...: OK
- go test -race ./...: OK
- go test ./... -cover: OK
- build Windows x64 GUI: OK
- build Windows x64 DEBUG: OK
- PE Windows x64: OK

## Limiti residui
Il test 24/48/72h non è stato eseguito in questo ambiente: è stato preparato il piano di validazione reale per l'utente. La conferma finale 24/7 va fatta sulla macchina e rete reali.
