# Bug Audit Report v8.0.1

Build time: 2026-07-10 19:13:10 UTC

## Base

- Base utilizzata: v8.0.0 Windows Production 24x7 LAN Mobile Memory Stable Edition.
- Patch mirata solo a frontend mobile e versionamento.
- Nessuna modifica al core ICMP RAW, WinMTR RAW, scheduler, retention RAM, storico, LAN Production, sicurezza o API backend.

## Problemi UX mobile rilevati

- Dashboard mobile funzionante ma troppo lunga e dispersiva.
- Header mobile con altezza e spazio non ottimali.
- Card operative e statistiche troppo alte su smartphone.
- Bottom navigation migliorabile per safe-area e browser bar mobile.
- Latenze Live mobile con hero, filtri e controlli troppo verticali.
- WinMTR mobile troppo denso, con troppi campi visualizzati contemporaneamente.
- Report WinMTR troppo lungo da consultare su smartphone.
- Alcuni testi risultavano piccoli o troppo vicini su Samsung Browser.

## Correzioni applicate

- Aggiunto blocco CSS v8.0.1 isolato per mobile/tablet.
- Header mobile reso più compatto e meno invasivo.
- Dashboard mobile resa più compatta: hero, card statistiche, card operative, liste peggiori destinazioni e incidenti.
- Latenze Live mobile rifinita: hero target più compatto, controlli più ordinati, lista monitor più leggibile.
- WinMTR mobile rifinito con card hop più chiare: Last, Avg, Loss RAW e Sent/Recv in evidenza.
- Grafici e report WinMTR mobile limitati in altezza e più leggibili.
- Bottom navigation rifinita con padding safe-area e maggiore stabilità in Samsung Browser/Chrome/Edge/Safari.
- Modali e contenuto mobile protetti da sovrapposizione con bottom nav.
- Aggiornato service worker/cache PWA a v8.0.1 per evitare CSS/JS vecchi.

## File modificati

- web/style.css
- web/app.js
- web/index.html
- web/sw.js
- internal/core/app.go solo per versionamento
- VERSION.txt
- README.txt
- CHANGELOG.txt
- report e build info v8.0.1

## Test eseguiti

- node --check web/app.js: OK
- node --check web/sw.js: OK
- go test ./...: OK
- go test -race ./...: OK
- go vet ./...: OK
- build Windows x64 GUI: OK
- build Windows x64 DEBUG: OK
- file check PE32+ x86-64: OK
- ZIP integrity: OK

## Limiti noti

- La verifica finale su Samsung Browser, Chrome/Edge Android e Safari mobile deve essere eseguita sul dispositivo reale dell'utente.
- Non viene dichiarata stabilità 24/7 certificata: la patch è mirata alla UX mobile.
