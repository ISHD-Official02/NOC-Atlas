# BUG AUDIT REPORT v7.0.3

Versione: `NOCMaterialPro_NetworkSuite_v7.0.3_Windows_Live_Screenshot_Exact_View_And_Monitor_Text_Fix`
Base: `v7.0.2 Windows Hybrid Ops Theme Safe Addon`
Scope: patch mirata su screenshot completo e leggibilità testi nella lista monitor laterale.

## Bug corretti

1. **Screenshot completo con stato scroll/lista non fedele**
   - Alcuni contenitori scrollabili e liste virtualizzate potevano essere serializzati senza il loro scroll reale, mostrando contenuti diversi dallo stato visibile al momento dello scatto.
   - Correzione: materializzazione dello stato di scroll nel clone screenshot e normalizzazione della finestra visibile delle liste virtualizzate.

2. **Testi lista monitor laterale sovrapposti o compressi**
   - Con 195/200+ monitor e nomi lunghi, titolo/sottotitolo potevano risultare troppo compressi.
   - Correzione: altezza card più stabile, griglia più robusta, line-height corretto, spaziatura tra titolo e sottotitolo, colonna metriche separata e troncamento controllato.

## File modificati

- `web/app.js`
- `web/style.css`
- `internal/core/app.go` solo versioning
- `VERSION.txt`
- `CHANGELOG.txt`

## Aree non modificate funzionalmente

- Motore ICMP
- Motore WinMTR/traceroute
- Import CSV
- LAN/smartphone
- Autenticazione/sicurezza
- Eventi/log
- Export dati
- Temi Light Ops / Dark Ops / Hybrid Ops come logica
- Virtualizzazione lista monitor come logica

## Test eseguiti

- `node --check web/app.js`: OK
- `go test ./...`: OK
- `go vet ./...`: OK
- Build Windows x64 GUI: OK
- Build Windows x64 DEBUG: OK
- Verifica integrità ZIP: OK

## Verifica screenshot

- Preservazione tema attivo: verificata a livello CSS/JS.
- Preservazione stato scroll interno: corretta con `materializeScrollableScreenshotState()`.
- Liste virtualizzate: finestra visibile stabilizzata nel clone screenshot.
- Toast temporanei: continuano a essere esclusi dallo scatto.

## Verifica lista monitor

- Card monitor laterali con altezza coerente.
- Titolo massimo 2 righe.
- Sottotitolo separato e troncato su una riga.
- Metriche latenza/loss in colonna dedicata.
- Pulsante X separato.
- Text-shadow/filter disattivati nelle card per evitare sdoppiamenti visivi.

## Limiti noti

Nessun bug rilevato nei test statici/build eseguiti. La verifica finale visuale con dataset reale 195/200+ monitor e screenshot WYSIWYG va confermata sul PC Windows dell'utente.
