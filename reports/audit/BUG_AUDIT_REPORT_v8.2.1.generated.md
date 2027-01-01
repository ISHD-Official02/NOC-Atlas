# BUG AUDIT REPORT v8.2.1

Base: v8.2.0 Windows Definitive Measurement Reliability Clean Runtime Stable Edition.

## Bug corretti

1. Packet loss storico: le finestre 5m/1h/6h/24h ora contano solo `SentICMP` e `RecvICMP` reali. DNS error, backpressure skip, scheduler skip, no sample e job non inviati restano contatori operativi separati.
2. WinMTR end-to-end: il valore globale non deriva più dalla loss aggregata di tutti gli hop quando il final hop è identificabile. Sono stati aggiunti Final Hop Loss, End-to-End Status, Intermediate Filtered Count, Route OK/Degraded e WinMTR Confidence.
3. Diagnostica esterna: ping/tracert ora restituiscono anche parsing sintetico e conclusione base.
4. Modalità Affidabilità: toggle esposto nella GUI.
5. Packaging: reports ordinati in sottocartelle.

## File principali modificati

- internal/core/app.go
- internal/core/models.go
- internal/core/reliability_v820.go
- internal/core/reliability_v821_test.go
- web/app.js
- web/index.html
- web/sw.js
- README.txt
- CHANGELOG.txt

## Limiti residui

La verifica con ping/tracert è diagnostica opzionale e dipende dall'output del sistema operativo. Non sostituisce il motore ICMP del programma.
