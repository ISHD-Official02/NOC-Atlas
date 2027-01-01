# Stability Test Plan 24/48/72h v9.0.0

Questo piano va eseguito sulla macchina reale dell'utente.

## Durate consigliate
- 24h: validazione iniziale.
- 48h: validazione stabilità memoria/scheduler.
- 72h: validazione 24/7 candidata stabile.

## Metriche da controllare
- RAM processo.
- CPU processo.
- Goroutine.
- Queue depth.
- Scheduler delay medio/max.
- Backpressure.
- Target missed.
- Packet Loss RAW.
- DNS error.
- WinMTR active sessions.
- Log errori.
- Export e screenshot.
- Accesso LAN.

## Criteri pass/fail
PASS se:
- nessun memory leak evidente;
- scheduler delay stabile;
- backpressure non persistente;
- WinMTR non interferisce con ICMP principale;
- packet loss sospetto viene classificato correttamente.

FAIL se:
- scheduler delay cresce senza rientrare;
- molti target hanno falsi loss simultanei con confidence bassa;
- WinMTR degrada il monitor principale;
- RAM/goroutine crescono indefinitamente.
