# Bug Audit Report v8.0.2

Build time: 2026-07-10 20:11:44 UTC

## Base
- Base esclusiva: v8.0.1 Windows Mobile UX Polish And Touch Readability Fix.
- v8.0.1 mantenuta come rollback.

## Problemi riscontrati / obiettivo patch
- Dashboard mobile da ottimizzare in landscape e durante rotazione automatica.
- Viewport mobile cross-browser da rendere più stabile con Samsung Browser, Chrome/Edge Android e Safari.
- Grafici mobile da ridimensionare dopo resize/orientationchange/visualViewport.
- WinMTR mostrava principalmente RTT arrotondati/interi nella UI e nei report.
- Possibile incoerenza visuale N/D su Best/Avg/Worst/Last quando non ci sono risposte valide.

## Fix applicati
- Aggiunta gestione viewport dinamica con visualViewport, variabili CSS --noc-vh/--noc-vw e classi mobile-landscape.
- Rafforzata gestione resize/orientationchange con debounce e redraw mirato di grafici e WinMTR.
- Aggiunto blocco CSS v8.0.2 isolato per mobile/tablet landscape.
- Ottimizzata dashboard landscape: header compatto, card statistiche su più colonne, sezioni principali più compatte.
- Ottimizzati Latenze Live e WinMTR in landscape senza cambiare dati o backend operativo.
- Aggiunta precisione RTT WinMTR exact con campi JSON *MsExact.
- Best/Avg/Worst/Last/Jitter WinMTR usano valori decimali reali quando disponibili.
- Report TXT/MD/CSV/Png WinMTR aggiornati per mostrare 1 decimale o N/D coerente.
- Aggiornata cache PWA a v8.0.2.

## File principali modificati
- internal/core/app.go
- internal/core/models.go
- internal/core/measurement_raw_test.go
- web/app.js
- web/style.css
- web/sw.js
- web/index.html
- README.txt / VERSION.txt / docs/BUILD_INFO.txt

## Cosa NON è stato modificato
- ICMP RAW, packet loss, Sent/Recv, scheduler, RAM/retention, LAN Production, sicurezza, CSV/export generale, storico, desktop layout, temi e screenshot WYSIWYG.

## Test eseguiti
- node --check web/app.js: OK
- node --check web/sw.js: OK
- go test ./...: OK
- go test -race ./...: OK
- go vet ./...: OK
- build Windows x64 GUI: OK
- build Windows x64 DEBUG: OK
- ZIP integrity: OK

## Limiti noti
- La validazione reale su Samsung Browser/Chrome/Edge/Safari con rotazione automatica deve essere confermata sul dispositivo dell'utente.
- I valori WinMTR decimali dipendono dalla precisione disponibile dal backend/Windows ICMP API; se il sistema restituisce solo valori interi, la UI mostra comunque 1 decimale coerente.
