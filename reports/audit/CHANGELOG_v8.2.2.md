# CHANGELOG v8.2.2

## Timeline Chart Accuracy Fix

- Asse X deterministico con tick regolari.
- Modalità asse X: Timeline pulita, Tempo reale, Campioni.
- Ordinamento difensivo dei campioni per timestamp.
- Gap temporali visibili quando mancano campioni.

## Threshold Visibility Fix

- Modalità asse Y: Auto zoom, Auto + soglie, Manuale.
- Badge soglie fuori scala per Warning/Critical.

## Packet Loss N/D

- Quando SentICMP=0, la UI può mostrare N/D invece di 0,0%.
- DNS/backpressure/no-sample non diventano packet loss ICMP.

## WinMTR Final Hop Fix

- Final hop identificabile ma non rispondente classificato come end-to-end degraded/loss.
- Hop intermedi filtrati restano separati dal final hop.

## Nessuna regressione prevista

ICMP RAW live, Sent/Recv, WinMTR RAW per hop, sicurezza, Target Inventory, Measurement Reliability, LAN, RAM, screenshot e temi sono stati preservati.
