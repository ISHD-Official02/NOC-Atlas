# WinMTR Reference Lock v9.0.0

## Regola operativa
WinMTR è diagnostica secondaria. Il monitor ICMP principale ha priorità superiore.

## Semantica
- Hop intermedio senza risposta ma hop successivi OK = ICMP filtered/rate limited.
- Hop intermedio con loss ma final hop OK = warning intermedio, non loss end-to-end.
- Final hop con loss = end-to-end degraded/loss.
- Route change non equivale automaticamente a packet loss.

## Protezione scheduler
In Reliability Mode, se lo scheduler principale è sotto carico, WinMTR viene rallentato e marcato come throttled.
