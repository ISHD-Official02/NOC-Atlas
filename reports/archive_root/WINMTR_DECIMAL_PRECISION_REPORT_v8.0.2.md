# WinMTR Decimal Precision Report v8.0.2

## Tipo dati RTT
Il backend Windows ICMP produce già `RTTMsExact` come float64. La patch v8.0.2 conserva questo valore anche nel runtime WinMTR e nello snapshot JSON.

## Campi exact aggiunti
- HopSnapshot.bestMsExact
- HopSnapshot.avgMsExact
- HopSnapshot.worstMsExact
- HopSnapshot.lastMsExact
- HopSnapshot.jitterMsExact
- MTRStatus.avgLatencyMsExact
- MTRStatus.bestMsExact
- MTRStatus.worstMsExact
- MTRPoint exact per storico sessione

## Calcolo
- Best = minimo delle risposte reali valide.
- Avg = media delle risposte reali valide.
- Worst = massimo delle risposte reali valide.
- Last = ultima risposta reale valida.
- Timeout esclusi dai calcoli numerici.
- Hop senza risposte = N/D.

## Formattazione
- UI italiana: virgola decimale, esempio 11,9 ms.
- UI inglese: punto decimale, esempio 11.9 ms.
- Report backend: formato tecnico con 1 decimale e N/D quando assente.

## Test aggiunti
- Test conservazione precisione decimale WinMTR.
- Test coerenza N/D su hop senza risposta.
- Test già esistenti su Sent/Recv/Loss RAW mantenuti.

## Invariato
Sent, Recv, Loss RAW, route changes, stato hop e scheduler non sono stati alterati.
