# BUG AUDIT REPORT v8.2.2

Base: v8.2.1 Windows Packet Loss Window And WinMTR EndToEnd Accuracy Fix.

## Problemi corretti

- Asse X grafico: gli orari potevano sembrare casuali perché le etichette venivano ricavate dai punti decimati invece che da tick temporali regolari.
- Gap/timeout/DNS: eventi senza latenza potevano non essere rappresentati in modo sufficientemente esplicito nel grafico principale.
- Soglie fuori scala: Warning/Critical potevano essere indicati nel testo ma non visibili nella scala del grafico.
- Packet Loss con SentICMP=0: aggiunto indicatore `packetLossAvailable` per permettere alla UI di mostrare N/D.
- WinMTR final hop no-reply: se l'hop finale coincide con il TargetIP ma non risponde, ora viene classificato come perdita end-to-end/degraded e non come stato ambiguo.

## File principali modificati

- internal/core/app.go
- internal/core/models.go
- internal/core/timeline_winmtr_v822_test.go
- web/app.js
- web/index.html
- web/sw.js
- README.txt
- CHANGELOG.txt
- VERSION.txt

## Test eseguiti

- node --check web/app.js
- node --check web/sw.js
- go test ./...
- go vet ./...
- go test -race ./...
- go test ./... -cover
- build Windows x64 GUI
- build Windows x64 DEBUG
- verifica PE Windows x64

## Limiti residui

La validazione grafica reale con browser Windows e monitoraggio 24/7 resta da confermare sulla macchina dell'utente.
