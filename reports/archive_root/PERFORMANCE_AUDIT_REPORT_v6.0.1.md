# PERFORMANCE_AUDIT_REPORT_v6.0.1

## Versione
NOC Material Pro Network Suite v6.0.1 Windows Live Latency + WinMTR 200+ Targets Performance Optimization

## Base usata
- Base stabile: v6.0.0 Windows Definitive Clean Core + Full Bug Audit Edition
- Non usate come base: v5.0.8, v5.0.10, v5.0.11

## Obiettivo 200+ destinazioni
La v6.0.1 mantiene grafici, layout e funzionalità approvate della v6.0.0, ma ottimizza internamente scheduler, refresh frontend, rendering live e WinMTR per scenari con oltre 200 destinazioni.

## Aree ottimizzate
- Scheduler ICMP: avvio monitor sfalsato in modo deterministico per evitare burst con 200+ destinazioni.
- Frontend refresh: refresh adattivo in base al profilo e al numero di monitor.
- API incremental update: uso di `/api/latency/changes` dopo il primo fetch completo per ridurre payload e lavoro DOM.
- Cache frontend lenta: eventi, incidenti e riepiloghi dashboard non vengono ricaricati inutilmente a ogni ciclo quando non servono.
- Grafico latenze live: downsampling/rendering già esistente mantenuto, con limiti adattivi per profilo 200+.
- Lista target: rendering meno frequente in scenari 200+ per evitare redraw continui.
- WinMTR: cache della lista target e cache delle righe hop per evitare il rebuild completo se i dati non sono cambiati.
- Diagnostica prestazioni: aggiunto endpoint `/api/performance/diagnostics`.

## Conferme di non regressione
- Grafico latenze principale: stile e layout invariati.
- WinMTR: layout, colonne, Route Health, Dettaglio Hop, Filtri rapidi e Route Intelligence invariati.
- Dashboard Access: mantenuto.
- `/connect`: mantenuto.
- NOC Wall: mantenuto.
- Events, Reports, Settings, Diagnostica app: mantenuti.
- Backend ICMP reale: mantenuto.
- Script `.cmd`: mantenuti e aggiornati ai nuovi nomi EXE.

## Test eseguiti nel container
- `python3 scripts/bug_audit_v6.py`: PASS
- `node --check web/app.js`: OK
- JSON IT/EN validi: OK
- `go test ./...`: OK
- Build Windows x64 GUI: OK
- Build Windows x64 DEBUG console: OK

## Limiti noti
Il test ICMP reale, l'accesso LAN e la prova smartphone devono essere verificati su Windows fisico/reale. Nel container sono stati verificati build, struttura, sintassi, audit statico e pacchetti.

## Esito finale
PASS. La v6.0.1 è una patch di ottimizzazione interna: mira a 200+ destinazioni senza cambiare grafici, layout o funzioni approvate della v6.0.0.
