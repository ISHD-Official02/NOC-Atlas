# NOC Atlas — Screenshot automatici su Android (Chrome e Samsung Internet)

**Stato:** candidata di test, versione `v1.0.0 Stable` invariata. Compilatore Go 1.27.3.

## Difetto corretto
La regola responsive generale `.panel,.card {overflow:hidden!important}` prevaleva
sulla regola `.noc-bulk-dialog{overflow:auto}`, impedendo lo swipe su schermi bassi.
Nel file `web/style.css` è stato aggiunto un override **limitato a** `#nocBulkOverlay`,
senza cambiare il comportamento degli altri pannelli.

## Comportamento ora previsto
- `Chiudi` resta su una riga.
- Ricerca utilizzabile sull'intera larghezza sui telefoni.
- Comandi di filtro su riga propria, caselle 7 e 30 giorni leggibili.
- Dialogo e lista destinazioni dispongono di scroll indipendenti.
- In modalità orizzontale, la sezione intervalli resta compatta.
- I pulsanti `Avvia acquisizione` e `Interrompi` sono raggiungibili.

## Verifiche
- Go test e go vet Linux/Windows, race detector Linux: PASS.
- Node: sei test di regressione e syntax check: PASS.
- Chromium DOM/CSS a viewport 320×640, 360×740, 384×824, 412×915,
  740×360, 915×412, 768×1024, 1024×768: PASS.
- Gesti touch su viewport basse/orizzontali, simulati tramite CDP: PASS.
- Profilo Chrome Android: emulazione Chromium.
- Profilo Samsung Internet: **solo user agent emulato su Chromium**.

## Limiti e prove da fare sul Galaxy S25 Ultra
1. Aprire HTTPS MagicDNS prima con Chrome, poi con Samsung Internet.
2. Aprire Screenshot automatici in verticale e orizzontale.
3. Verificare scorrimento lista, scorrimento finestra, Chiudi e ricerca.
4. Selezionare 1-3 target per 7d e 30d; verificare contabilità PNG e file salvati.
5. Ripetere col browser senza toolbar e con toolbar espansa.
6. Verificare che Screenshot completo e pulsante Screenshot multipli nella topbar
   conservino comportamento e posizione.

Non sono stati eseguiti test integrati nativi Windows, Samsung Internet reale,
prova 429 target, burn-in di durata o IPv6. Nessuna promozione automatica alla
build di riferimento operativa.
