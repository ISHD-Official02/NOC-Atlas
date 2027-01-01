# CHANGELOG v9.0.0

## Definitive Stable Measurement Core
- Consolidata la regola RAW: il packet loss è calcolato solo sui pacchetti ICMP realmente inviati.
- Aggiunte classificazioni leggibili e coerenti per target.
- N/D quando SentICMP = 0 resta obbligatorio.

## Packet Loss RAW Reference Lock
- DNS error, backpressure, scheduler skip, expired before send e no sample sono separati dal loss.
- I timeout dopo invio ICMP restano packet loss RAW.

## Scheduler 300+ Reliability Lock
- Reliability Mode di default più conservativa sui nuovi profili.
- Campioni arricchiti con schedulerDelayMs, workerDelayMs e queueDelayMs.
- Scheduler confidence nella dashboard affidabilità.

## WinMTR Reference Lock
- WinMTR resta diagnostica separata dal monitor ICMP principale.
- WinMTR viene rallentato se il monitor principale è sotto carico.
- Mantenuta distinzione final hop loss / hop intermedio filtrato / end-to-end.

## External validation
- Ping/tracert esterni con host validation e senza shell.
- Test anti injection aggiunti.

## No chart changes
- Grafico v8.3.0 invariato.
