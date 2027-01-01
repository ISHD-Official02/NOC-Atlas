# Target Coverage Audit Report v8.1.0

La nuova sezione Copertura monitoraggio espone:

- Target importati/totali.
- Target abilitati/disabilitati.
- Target schedulati/non schedulati.
- Testati negli ultimi 30/60/120 secondi.
- Mai testati.
- In ritardo.
- Saltati/backpressure.
- DNS error, timeout, offline.

Il controllo usa `LastCheck`, `NextCheck`, `Running`, `Enabled`, `Sent`, `TimeoutConsecutive`, `DNSErrorConsecutive` e stato del monitor senza alterare i dati RAW.
