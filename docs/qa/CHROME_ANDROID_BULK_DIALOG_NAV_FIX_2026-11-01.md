# NOC Atlas v1.0.0 Stable — Correzione Chrome Android: screenshot automatici

**Data:** 01/11/2026  · **Build:** Go 1.27.3  · **Stato:** TEST CANDIDATE, non nuova baseline operativa.

## Evidenza e causa
Nel video reale `18222.mp4` l'app da Google Chrome Android mostra la barra inferiore fissa di NOC Atlas sovrapposta ai comandi **Avvia acquisizione** e **Interrompi** della finestra Screenshot automatici. Samsung Internet era stato segnalato funzionante.

La navigazione `#mobileBottomNav` e' un elemento fixed separato dalla shell, mentre il dialogo `#nocBulkOverlay` e' annidato nella shell: il contesto di sovrapposizione della nav puo' coprire i comandi del dialogo.

## Modifica circoscritta

In `web/style.css` aggiunta la regola:

```css
body:has(#nocBulkOverlay:not([hidden])) #mobileBottomNav {
  display: none !important;
}
```

La navigazione fissa e' nascosta **solo mentre** il dialogo e' visibile e si ripristina alla chiusura, senza usare un'ulteriore variabile JS. Il clone DOM usato per l'acquisizione PNG rimuove il dialogo e non soddisfa quindi questa regola. Nessuna modifica al codice di cattura, ICMP, WinMTR, HTTPS, scheduler, autorizzazioni o storico.

Revisione del cache-buster frontend da `bulk-android-r3` a `bulk-chrome-nav-r4` in `web/index.html`, `web/app.js`, `web/sw.js` e test corrispondenti, per limitare l'uso di CSS obsoleto in Chrome. Versione applicativa `v1.0.0 Stable` invariata.

## Verifiche eseguite

- `go test -count=1 ./...`: **PASS**.
- `go vet ./...`: **PASS**.
- `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...`: **PASS**.
- `CGO_ENABLED=1 go test -race -count=1 ./...` (Linux): **PASS**.
- Sei test frontend `node web/stable_v100_*test.js` e sintassi JS: **PASS**.
- Chromium con viewport **320×560, 360×660, 384×710, 412×850, 740×360, 1024×768**: **PASS** su nav nascosta, tasto raggiungibile e nav ripristinata.
- `NOCAtlas.exe` Windows x64 GUI e `NOCAtlas_DEBUG.exe` Windows x64 console ricompilati con Go 1.27.3: **PASS**.
- Riproducibilita' GUI tra due compilazioni indipendenti: **PASS**.

**Limiti:** emulazione Chromium, non una nuova prova diretta sul Samsung Galaxy S25 Ultra. Nessun nuovo burn-in Windows. Nessuna validazione IPv6.

## Criterio di accettazione su smartphone

1. Avviare la candidata da directory dedicata, senza sovrascrivere il programma operativo.
2. In Chrome aprire Screenshot automatici: la barra navigazione NOC Atlas in basso deve sparire.
3. Scorrere elenco e dialogo, verificando che Avvia e Interrompi siano raggiungibili.
4. Selezionare 1–3 destinazioni e 7 giorni; acquisire e controllare PNG realmente salvati.
5. Premere Chiudi: la barra di navigazione mobile deve riapparire.
6. Ripetere su Samsung Internet in verticale/orizzontale; verificare desktop Windows.

La versione Go 1.27.3 del 23/10/2026 resta la build di riferimento operativa fino a nuova conferma.
