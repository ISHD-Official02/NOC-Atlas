# Chart Timeline Accuracy Report v8.2.2

## Timestamp

Il grafico usa timestamp reali del bucket/campione (`start`, `sampleTimestamp`, `completedAt`, `sentAt`, `end`) e non l'indice array come tempo.

## Tick asse X

La modalità predefinita `Timeline pulita` genera label temporali arrotondate e regolari:

- <=10 minuti: 1 minuto
- <=20/30 minuti: 5 minuti
- <=1 ora: 10 minuti
- <=6 ore: 1 ora
- <=24 ore: 3 ore

## Gap

Se due campioni distano più di `max(2 * intervallo target, 90s)`, la linea viene interrotta.

## Timeout/DNS

Timeout, DNS error, backpressure e no sample sono marker/gap: non sono disegnati come 0 ms e non vengono collegati alla linea di latenza.

## Soglie

Se Warning/Critical sono fuori scala, vengono mostrate come badge. La modalità `Auto + soglie` include almeno Warning nell'asse Y.

## Screenshot

La logica mantiene dataset e tick coerenti durante la cattura già stabilizzata in v8.1.3.
