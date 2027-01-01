# NOC Material Pro v6.0.5 Bug/Screenshot Audit

Versione: `v6.0.5 Windows Definitive Screenshot True Theme Exact UI Audit Fix`
Base: `v6.0.4 Windows True Current View Full Page Screenshot Fix`
Data audit: 2026-07-05

## Scope della patch

Patch mirata alla sola funzione `Screenshot completo` e al relativo flusso export/salvataggio PNG.
Non sono stati modificati motore ICMP, motore WinMTR/traceroute, storico latenze, import CSV, gestione monitor, accesso LAN/smartphone, autenticazione/sicurezza o alert/eventi.

## Bug rilevati nella base v6.0.4

1. Gli screenshot venivano renderizzati tramite clone DOM con larghezza calcolata anche da `scrollWidth`, causando reflow e layout diverso dalla viewport reale.
2. Alcuni pannelli/drawer nascosti potevano ricomparire nello screenshot perché il clone non preservava in modo affidabile lo stato reale di visibilità.
3. L'espansione generica di liste, tabelle, right dock e pannelli interni poteva mostrare contenuti che nella UI reale non erano visibili.
4. Il tema Light Ops poteva essere interpretato come workspace generico chiaro, perdendo la combinazione reale shell/topbar/sidebar scure + workspace chiaro.
5. La sincronizzazione degli elementi visibili veniva rischiata se il clone rimuoveva script/template/toast prima della mappatura source/clone.
6. Il rendering SVG via Blob poteva produrre canvas tainted in Chromium/WebView, impedendo `toBlob()`/export PNG.

## Correzioni applicate

- Larghezza screenshot congelata alla viewport reale `window.innerWidth`.
- Altezza calcolata come full-page verticale da `document`, `.main` e vista attiva.
- Nessun cambio artificiale di classi tema `theme-light` / `theme-dark`.
- Tema reale preservato da classi body/html, dataset e variabili CSS computate.
- Variabili CSS custom properties copiate nel clone per mantenere palette reale Light Ops / Dark Ops.
- Nessuna espansione artificiale di tabelle, liste, right dock, sidebar, drawer, menu o modali.
- Elementi realmente nascosti/offscreen marcati `screenshot-hidden-live` nel clone.
- Modali/drawer/menu realmente visibili congelati nella posizione visibile corrente.
- Stato form preservato: input, textarea, select, checkbox, radio e details.
- Canvas/grafici convertiti in immagini PNG nel clone.
- Toast temporanei esclusi dallo screenshot.
- Rendering SVG reso self-contained tramite data URL per evitare canvas tainted da Blob URL.
- Ordine di sincronizzazione corretto: prima visibilità live, poi rimozione script/template/toast.

## File modificati

- `web/app.js`
- `web/index.html`
- `internal/core/app.go`
- `README.txt`
- `CHANGELOG.txt`
- `VERSION.txt`
- `BUG_AUDIT_REPORT_v6.0.5.generated.md`
- `CHANGELOG_v6.0.5.md`
- `PATCH_REPORT_V605_DEFINITIVE_SCREENSHOT_TRUE_THEME_EXACT_UI_AUDIT_FIX.txt`

## Verifiche eseguite

### ZIP/base

- ZIP sorgente base v6.0.4 estratto correttamente.
- File principali presenti: `web/index.html`, `web/style.css`, `web/app.js`, `internal/`, `README.txt`, `CHANGELOG.txt`, `VERSION.txt`.

### Frontend

- `node --check web/app.js`: OK.
- Controllo funzioni screenshot: OK.
- Verificata assenza di reiniezione artificiale di sezioni/pannelli nel clone screenshot.

### CSS/tema

- Verificato mantenimento classi `theme-light`, `theme-dark` e `data-ui-theme`.
- Verificata copia variabili CSS computate nel clone.
- Verificato Light Ops: shell/topbar/sidebar scure + workspace/pannelli chiari.
- Verificato Dark Ops: palette dark coerente.

### Backend

- `go test ./...`: OK.
- Endpoint `/api/screenshots/save`: OK.
- Limiti payload screenshot v6.0.4 mantenuti: 120 MiB JSON / 72 MiB PNG.
- Path salvataggio screenshot portabile e sanitizzato: OK.

### Build Windows

- Build `NOCMaterialPro.exe` Windows x64 GUI: OK.
- Build `NOCMaterialPro_DEBUG.exe` Windows x64 console/debug: OK.

### Test runtime automatizzati con Chromium/CDP

Eseguiti test reali del frontend su server locale Linux della stessa codebase, usando Chromium headless con viewport desktop 1700x950:

- Dashboard / Overview Light Ops: OK, PNG salvato.
- Dashboard / Overview Dark Ops: OK, PNG salvato.
- Latenze Live Light Ops: OK, PNG salvato.
- Latenze Live Dark Ops: OK, PNG salvato.
- WinMTR Light Ops: OK, PNG salvato.
- WinMTR Dark Ops: OK, PNG salvato.
- Latenze Live con pannello controllo nascosto: OK, il drawer nascosto non viene reinserito artificialmente.
- Screenshot full-page verticale: OK.
- Nessun errore `tainted canvas`: OK dopo data URL self-contained.

### Regressioni controllate

- Avvio programma: OK.
- Dashboard: OK.
- Latenze Live: OK.
- WinMTR: OK.
- Cambio tema: OK.
- Salvataggio screenshot PNG: OK.
- Build e test Go: OK.

## Limiti noti

- I test runtime sono stati eseguiti in ambiente Linux/headless sulla stessa codebase Go+frontend; la build Windows x64 è stata generata via cross-compile e non aperta direttamente su Windows in questo ambiente.
- Lo screenshot resta fedele allo stato UI reale: se un pannello/drawer è realmente aperto nella UI al momento dello scatto, viene incluso; se è chiuso/nascosto, non viene aperto artificialmente.

## Esito finale

Nessun bug rilevato nei test eseguiti.
