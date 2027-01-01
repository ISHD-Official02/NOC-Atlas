# Measurement Core Reference Lock v9.0.0

## Regola centrale

`Packet Loss RAW = ((SentICMP - RecvICMP) / SentICMP) * 100`

Se `SentICMP = 0`, il packet loss è `N/D` e non deve generare allarme packet loss.

## Eventi esclusi dal packet loss
- DNS error prima dell'invio.
- Backpressure.
- Scheduler skip.
- Job non inviato.
- Expired before send.
- No sample.
- Ritardo scheduler.
- Dato UI mancante.
- Hop WinMTR intermedio filtrato.

## Eventi inclusi nel packet loss
- Timeout dopo invio ICMP reale.
- ICMP inviato senza risposta entro timeout.

## Campi campione v9
- sampleTimestamp
- scheduledAt
- sentAt
- receivedAt
- completedAt
- schedulerDelayMs
- workerDelayMs
- queueDelayMs
- reliabilityReason
