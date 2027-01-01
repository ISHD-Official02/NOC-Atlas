# Scheduler 300+ Reliability Lock v9.0.0

## Obiettivo
Proteggere il monitor principale da burst, backpressure e falsi positivi con 300+ target.

## Principi
- Distribuzione dei target lungo la finestra temporale.
- Priorità al monitor ICMP principale.
- Backpressure e scheduler skip tracciati, ma non conteggiati come packet loss.
- Delay scheduler reso visibile.
- WinMTR limitato quando il monitor principale è sotto carico.

## Metriche
- activeWorkers
- queueLength
- completedPings
- delayedChecks
- skippedBackpressure
- burstMax
- maxSchedulerDelayMs
- schedulerConfidence
