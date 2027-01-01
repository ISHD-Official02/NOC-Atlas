# Latency Chart Reference Lock v8.3.0

## Reference
La sezione grafico latenze è stata bloccata come vista operativa semplice: linea latenza pulita, legenda essenziale, asse X con orari reali, asse Y in ms, ultimo campione visibile.

## Asse X
- Vista principale: orari reali.
- Formato asse: HH:mm.
- Tooltip/footer: timestamp più preciso.
- Modalità campioni non visibile nella vista principale.

## Asse Y
- Auto zoom operativo.
- Soglie incluse solo quando utili alla leggibilità.
- Soglie lontane indicate come badge off-scale.

## Gap e problemi
- Timeout: marker/evento, non latenza 0.
- DNS error: marker/evento, non packet loss ICMP.
- No sample/backpressure: gap o marker operativo, non latenza 0.

## Footer
Mostra range visibile e ultimo campione preciso, ad esempio:
`Range: 10:46:00 → 20:45:18 · Ultimo campione: 15/07/2026 20:45:18`.

## Screenshot
Lo screenshot eredita i fix v8.1.3/v8.2.2 e mostra il grafico reference senza controlli debug nella vista principale.
