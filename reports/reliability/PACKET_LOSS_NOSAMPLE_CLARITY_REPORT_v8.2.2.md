# Packet Loss No-Sample Clarity Report v8.2.2

## Regola

Se `SentICMP = 0`, il packet loss della finestra non è una misura valida e deve essere mostrato come N/D.

## Implementazione

- `HistoryBucket.PacketLossAvailable`
- `HistorySummary.PacketLossAvailable`
- campi snapshot `Loss5MinAvailable`, `Loss1HourAvailable`, `Loss6HourAvailable`, `Loss24HourAvailable`

## Non sono packet loss ICMP

- DNS error prima dell'invio
- scheduler skip
- backpressure skip
- no sample
- expired before send

## È packet loss ICMP

- ICMP inviato e nessuna risposta entro timeout.
