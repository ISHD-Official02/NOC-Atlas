# NOC Atlas v1.0.0 Stable — Tablet GUI corrective test candidate
Data: 20 novembre 2026. Base: sorgente LARGE_SCALE_2000_TARGETS_BATCH_DELETE_FIX (02/11/2026).

Questa release mantiene il numero di versione v1.0.0 Stable, e la modalità portable Windows x64 EXE_ONLY. Non è una release Windows Native Service.

## Correzioni
- CSS limitato alla classe Android tablet: testata del grafico e controlli su righe separate; titolo non più limitato dalla riserva desktop di 470 px.
- Quando il pannello laterale viene nascosto non deve lasciare una riga vuota; quando aperto è posizionato come overlay su tablet.
- Live Monitor: area grafico e pannello destro in una colonna su tablet, anche orizzontale, per evitare colonne troppo strette.
- Topbar tablet: layout esplicito dei due pulsanti screenshot, stato motore, tema e refresh senza sovrapposizioni.
- Identificatori di cache aggiornati e relativi test automatici allineati, senza modificare gli handler delle funzionalità.

## Verifiche completate in ambiente di compilazione Linux
- Go: `go test ./...` superato in 4 package.
- Go: `go vet ./...` superato.
- JavaScript: 9 test di regressione esistenti superati. I test con cache-key attesa sono stati adeguati alla nuova chiave; l'asserzione sull'ordine del CSS è stata limitata ai blocchi precedenti.
- Node: verifica sintattica `app.js` e `sw.js` superata.
- Cross-compilazione: Go 1.27.3, GOOS=windows GOARCH=amd64, GUI (PE32+ Windows x64) superata.
- Controllo browser Chromium in pagina sintetica (non con backend in funzione): title-width 594 CSS px a 800x1280, 994 a 1200x800; pannello nascosto senza occupare righe; elementi della topbar nelle rispettive celle, senza overflow del viewport nelle risoluzioni simulate.

## Limiti e verifiche da eseguire sul dispositivo reale
- Il programma Windows non è stato eseguito nativamente; no burn-in reale con 500/2000 monitor e nessuna verifica delle prestazioni con rete reale.
- Lo scroll touch WinMTR su DOOGEE, il cambio orientamento, HTTPS/Tailscale e gli screenshot con contenuti reali richiedono collaudo su Windows + tablet.
- I test CSS in browser sintetico non dimostrano da soli la completa assenza di regressioni: questa è una TEST CANDIDATE da valutare in cartella separata.

## Integrità rispetto al sorgente originale
File modificati (inclusi quelli relativi alla cache e ai test): 13.
- `NOCAtlas.exe`
- `NOCAtlas_DEBUG.exe`
- `web/style.css`
- `web/index.html`
- `web/app.js`
- `web/stable_v100_scale2000_profile_test.js`
- `web/stable_v100_bulk_screenshot_test.js`
- `web/stable_v100_auth_transport_test.js`
- `web/stable_v100_android_xscroll_test.js`
- `web/stable_v100_batch_delete_test.js`
- `web/stable_v100_scale1000_profile_test.js`
- `web/sw.js`
- `web/stable_v100_bulk_android_layout_test.js`

File aggiunti: []
File rimossi: []

Non sovrascrivere la cartella operativa senza un backup verificato di `data/` e configurazione. Non avviare contemporaneamente due istanze.
