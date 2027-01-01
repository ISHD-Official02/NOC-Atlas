# Guida Diagnostica Ping/Tracert v8.2.1

Nel dettaglio Packet Loss puoi lanciare una verifica esterna:

- ping esterno
- tracert/traceroute

Serve per confrontare la misura del programma con gli strumenti di sistema.

Sicurezza:

- nessuna shell
- host/FQDN validato
- caratteri shell bloccati
- timeout comando
- output limitato

Se il programma mostra perdita ma ping esterno no, controlla scheduler delay/backpressure e Measurement Confidence.
