# BUG AUDIT REPORT v8.1.3

Build: 2026-07-16 09:55:36 UTC
Base: v8.1.1 Windows Security Hardening And Bug Audit Fix
Release: v8.1.3 Windows Screenshot WYSIWYG Long Name Layout Fix

## Problema verificato

La GUI mostrava una frase ambigua come `241 destinazioni visibili` anche quando il CSV completo conteneva 321 target. Il backend poteva avere tutti i target, ma la UI non distingueva chiaramente totale, visibile, filtrato e virtualizzato.

## Fix applicati

- Aggiunto riepilogo inventario nella pagina Destinazioni.
- Aggiunto contesto `visibili su totali`, abilitati, disabilitati, schedulati, nascosti da filtri e renderizzati ora.
- Aggiunto filtro gruppo e badge filtri attivi.
- Aggiunto pulsante `Reset filtri / Mostra tutto`.
- Aggiunto endpoint protetto `/api/targets/inventory`.
- Aggiunti export inventory CSV/Markdown.
- Aggiunta persistenza audit ultimo CSV importato.
- Migliorati conteggi import: righe lette, validi, nuovi, aggiornati, duplicati, scartati, intervallo e gruppi.
- Aggiornata Operations Intelligence con nodo `inventory`.

## Non modificato

ICMP RAW, packet loss, Sent/Recv, WinMTR RAW, sicurezza v8.1.1, RAM retention, LAN Production, scheduler 300+, mobile/desktop layout e temi non sono stati modificati.

## Test eseguiti

- node --check web/app.js: OK
- node --check web/sw.js: OK
- go test ./...: OK
- go vet ./...: OK
- go test -race ./...: OK
- build Windows x64 GUI: OK
- build Windows x64 DEBUG: OK
- verifica PE Windows x64: OK
- verifica ZIP: OK
