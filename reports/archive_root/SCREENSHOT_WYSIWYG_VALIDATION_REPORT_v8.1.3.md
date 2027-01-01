# SCREENSHOT WYSIWYG VALIDATION REPORT v8.1.3

## Modalità screenshot validate a livello codice

- Screenshot completo: clona la vista attiva mantenendo sidebar, topbar e pannello destro quando visibili.
- Solo monitor selezionato: cattura la `latency-detail-pane` con hero, metriche e grafico.
- Senza pannello laterale: applica temporaneamente `screenshot-no-right-panel` e ridimensiona la vista principale.
- Solo grafico: cattura il pannello storico/grafico del monitor selezionato.

## Stabilizzazione applicata

- Attesa `document.fonts.ready`.
- Doppio `requestAnimationFrame` prima della cattura.
- Disattivazione transizioni/animazioni in screenshot-mode.
- Ridisegno grafici prima della cattura.
- Conversione canvas live in immagini PNG nella clone DOM.
- Rimozione toast/menu temporanei dalla clone.

## Target con nomi lunghi usati come casi di test logico

- AVG Secure VPN | Danimarca | Copenhagen | Amazon.com Inc. | 96.0.24.174
- AVG Secure VPN | Francia | Parigi | Amazon Technologies Inc. | 15.237.24.198
- Mullvad VPN | Finlandia | Helsinki | Blix | 193.138.7.197
- Proton VPN | Australia | Sydney | HostRoyale Technologies Pvt Ltd | AU#250 | 180.149.228.74
- AWS | Francia | Parigi | 52.46.68.60

## Esiti tecnici

- CSS long-name: OK
- screenshot-mode: OK
- menu screenshot: OK
- JS syntax: OK
- Go backend: OK
- Build Windows x64: OK

## Nota

La validazione visuale definitiva deve essere confermata dall'utente sulla UI reale, con tema attivo e monitor reali.
