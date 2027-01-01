# MEASUREMENT_RELIABILITY_AUDIT_REPORT_v8.2.0

## Formula RAW confermata
`Loss % = ((Sent - Recv) / Sent) * 100`

## Separazioni introdotte
- Packet Loss RAW: solo pacchetti ICMP realmente inviati.
- DNS error: nessun ICMP inviato, non incrementa Sent.
- Backpressure skip: test non eseguito, non incrementa Sent.
- Job scaduto prima dell'invio: non incrementa Sent.
- Timeout dopo invio: Sent incrementato, Recv no.
- Late sample: segnalato in diagnostica e confidence.

## Confidence
Alta: scheduler regolare, contatori coerenti, nessun backlog.
Media: ritardi o backpressure sporadici.
Bassa: packet loss con backpressure/ritardo/burst potenzialmente locale.
Non verificata: nessun campione.

## Test case coperti
Sent/Recv 100/100; 100/75; DNS error prima dell'invio; backpressure skip; timeout dopo invio; host sanitization; summary confidence.
