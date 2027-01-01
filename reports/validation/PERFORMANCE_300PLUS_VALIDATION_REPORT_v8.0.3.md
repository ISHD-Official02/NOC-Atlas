# PERFORMANCE_300PLUS_VALIDATION_REPORT_v8.0.3

## Scenario target

- 300+ target attivi.
- Intervallo consigliato: 30 secondi.
- Profilo consigliato: Large Scale / 300+ Targets.
- Scenario conservativo: Large Scale / 500+ Targets.

## Validazioni implementate

- Test Go su profilo 300+.
- Test Go su profilo 500+.
- Test distribuzione iniziale su finestra 30 secondi.
- Test diagnostica scheduler/backpressure.
- Test esistente import CSV 500 destinazioni.

## Parametri 300+

- Default minimo 30s.
- UI refresh minimo 2600 ms.
- Max ping controllato fino a 24/28.
- Graph points massimo 150.
- Alert dopo almeno 3 fallimenti.
- Cooldown alert almeno 120 secondi.

## Parametri 500+

- Default minimo 30s.
- UI refresh minimo 3200 ms.
- Max ping massimo 20.
- MTR simultaneo massimo 1.
- Graph points massimo 120.
- Cooldown alert almeno 180 secondi.

## Limiti

I valori CPU/RAM reali dipendono da host, firewall, rete, DNS, server remoti e client LAN collegati.
