# SCHEDULER_AND_BACKPRESSURE_REPORT_v8.0.3

## Scheduler distribuito

Lo spread iniziale dei monitor è deterministico per ID, così i target non partono tutti nello stesso istante.

- 100+: spread circa 70% intervallo.
- 200+: spread circa 85% intervallo.
- 300+: spread circa 92% intervallo.
- 500+: spread circa 95% intervallo.

## Backpressure

Quando tutti i worker ICMP sono occupati, il monitor entra in attesa bounded. Se l'attesa supera la soglia del profilo, il controllo viene rimandato con retry breve invece di accumularsi in coda indefinita.

Contatori esposti:

- activeWorkers
- queueLength
- maxConcurrentPings
- completedPings
- delayedChecks
- skippedBackpressure
- burstMax
- burstTarget

## Fairness

La distribuzione è basata su hash deterministico ID monitor; mantiene stabilità tra riavvii e riduce burst locali.

## Timeout e target lenti

Il timeout raw non viene modificato. La patch evita solo che target lenti/offline accumulino job o saturino la coda.
