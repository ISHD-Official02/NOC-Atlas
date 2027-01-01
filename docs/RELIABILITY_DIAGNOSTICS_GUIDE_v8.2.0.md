# Guida Reliability Diagnostics v8.2.0

Usa la sezione Affidabilità misure per capire se il packet loss è reale o sospetto.

- Alta: scheduler regolare e contatori coerenti.
- Media: qualche ritardo/backpressure da verificare.
- Bassa: possibile falso positivo locale/scheduler.

Nel dettaglio target apri il tab Packet Loss per vedere Sent/Recv RAW, DNS error, backpressure, scheduler delay e report target.
