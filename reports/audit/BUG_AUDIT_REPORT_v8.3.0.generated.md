# BUG AUDIT REPORT v8.3.0

Base: v8.2.2 Windows Definitive Timeline Chart WinMTR FinalHop Stability Fix.

## Problema affrontato
La sezione grafico latenze era diventata troppo tecnica nella vista principale: modalità Campioni, asse #1/#2/#3, controlli Asse X/Asse Y/Animazioni visibili e comportamento meno vicino alla reference operativa richiesta.

## Fix applicati
- Blocco reference del grafico latenze principale.
- Asse X principale con orari reali, mai #1/#2/#3 nella vista live.
- Modalità Campioni mantenuta solo come debug interno non visibile nella vista principale.
- Controlli grafico debug nascosti dalla toolbar principale.
- Footer del grafico con range e ultimo campione preciso.
- Rendering a posizione uniforme stile v8.1.0/reference screenshot, mantenendo timestamp reali in label e tooltip.
- Mantenuti gap/timeout/DNS/no-sample come eventi non trasformati in latenza 0.
- Mantenute soglie intelligenti e badge off-scale.

## File modificati
- web/app.js
- web/index.html
- web/style.css
- web/sw.js
- internal/core/app.go
- README.txt
- CHANGELOG.txt
- VERSION.txt
- SHA256.txt

## Test eseguiti
- node --check web/app.js: OK
- node --check web/sw.js: OK
- go test ./...: OK
- go vet ./...: OK
- go test -race ./...: OK
- go test ./... -cover: OK
- build Windows x64 GUI: OK
- build Windows x64 DEBUG: OK
- verifica PE Windows x64: OK
- verifica ZIP: OK

## Limiti residui
La validazione visuale definitiva deve essere confermata sul PC Windows reale dell'utente con storico 24h e 321 target importati.
