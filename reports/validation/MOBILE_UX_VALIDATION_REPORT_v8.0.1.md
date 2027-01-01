# Mobile UX Validation Report v8.0.1

## Scope

La validazione riguarda solo frontend mobile/tablet. Desktop e backend restano in parity con v8.0.0.

## Breakpoint coperti dal CSS

- 320 px
- 360 x 800
- 375 x 812
- 390 x 844
- 393 x 873
- 412 x 915
- 430 x 932
- 768 x 1024
- smartphone portrait/landscape
- tablet portrait/landscape

## Aree rifinite

### Dashboard

- Hero più compatto.
- Pulsanti principali più proporzionati.
- Card statistiche più compatte.
- Card operative trasformate in righe più rapide da leggere.
- Liste peggiori destinazioni / incidenti recenti più dense ma leggibili.

### Latenze Live

- Hero target più compatto.
- Pulsanti principali meno verticali.
- Grafico e legenda con dimensioni più coerenti.
- Lista monitor con spaziatura e tipografia migliorate.

### WinMTR

- Card hop più leggibili.
- Last e Avg separati in due celle.
- Loss RAW e Sent/Recv sempre visibili.
- Dettagli hop espandibili con tap sullo stesso comportamento già esistente.
- Report limitato in altezza per evitare blocchi enormi su smartphone.

### Safe-area / bottom nav

- Bottom nav con posizione e padding migliorati.
- Padding contenuto mobile aumentato per non finire sotto la barra.
- Landscape gestito con nav più bassa.

## Browser da validare su dispositivo reale

- Samsung Browser Android.
- Chrome Android.
- Edge Android.
- Safari iPhone/iPad, se disponibile.

## Limiti residui

- La validazione visiva completa deve essere fatta sullo smartphone reale dell'utente, perché la dimensione effettiva della barra browser può variare.
