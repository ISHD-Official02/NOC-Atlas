# BUG AUDIT REPORT v8.1.3

Release: v8.1.3 Windows Screenshot WYSIWYG Long Name Layout Fix
Base: v8.1.2 Windows Target Inventory Visibility And CSV Count Fix

## Problemi rilevati

- Hero Monitor con nomi completi lunghi poteva sovrapporre breadcrumb, titolo, label e stato/latency badge.
- Nomi con pipe `|` e provider lunghi potevano comprimere la riga superiore della vista Monitor e produrre screenshot poco professionali.
- Lo screenshot completo non offriva modalità più pulite per condividere solo il monitor selezionato o la vista senza pannello laterale.
- La cattura poteva avvenire mentre il frontend stava aggiornando grafici/lista/eventi, aumentando il rischio di layout shift.

## Fix applicati

- Hero Monitor riscritta per usare nome completo preservato, breadcrumb separato, subtitle/host separati e stato/latenza non sovrapposti.
- Aggiunte regole CSS dedicate per wrapping controllato, massimo 2 righe in vista normale e 3 righe in screenshot-mode.
- Aggiunto menu screenshot con modalità: completo, solo monitor selezionato, senza pannello laterale, solo grafico.
- Aggiunta modalità `screenshot-mode` temporanea con animazioni/transizioni disattivate, resize grafici e attesa font/repaint prima della cattura.
- Aggiunta classe `screenshot-no-right-panel` per cattura temporanea senza pannello destro.
- Clonazione screenshot migliorata per catture scoped del monitor/grafico senza includere sidebar/topbar/pannello destro.

## File modificati

- `web/app.js`
- `web/style.css`
- `web/sw.js`
- `internal/core/app.go`
- `README.txt`, `VERSION.txt`, `CHANGELOG.txt`
- script `.cmd` e metadati versione

## Test eseguiti

- `node --check web/app.js`: OK
- `node --check web/sw.js`: OK
- `go test ./...`: OK
- `go vet ./...`: OK
- `go test -race ./...`: OK
- Build Windows x64 GUI: OK
- Build Windows x64 DEBUG: OK
- Verifica PE Windows x64: OK
- Verifica ZIP: OK

## Limiti residui

La cattura full-page su browser mobile può dipendere dalle limitazioni del motore browser/WebView. La patch stabilizza DOM, canvas e layout, ma la validazione definitiva degli screenshot va confermata sul PC/smartphone dell'utente con la lista reale.
