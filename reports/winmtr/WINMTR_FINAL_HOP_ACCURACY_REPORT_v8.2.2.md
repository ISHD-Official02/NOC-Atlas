# WinMTR Final Hop Accuracy Report v8.2.2

## Fix principale

Quando il TargetIP coincide con un hop e questo hop ha `Sent > 0` ma `Recv = 0`, viene identificato come final hop anche senza risposta.

## Risultato corretto

- FinalHop valorizzato.
- FinalHopLoss = 100% se Sent>0 e Recv=0.
- EndToEndStatus = DEGRADED.
- RouteDegraded = true.
- Explanation esplicita.

## Hop intermedi

Un hop intermedio senza risposta ma seguito da hop successivi che rispondono viene classificato come `ICMP FILTERED` e non come perdita end-to-end.
