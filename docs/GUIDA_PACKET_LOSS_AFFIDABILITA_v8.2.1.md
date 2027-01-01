# Guida Packet Loss e Affidabilità v8.2.1

Il Packet Loss RAW viene calcolato solo sui pacchetti ICMP realmente inviati.

Formula:

`Loss = (SentICMP - RecvICMP) / SentICMP * 100`

Non sono packet loss ICMP:

- DNS error prima dell'invio
- scheduler skip
- backpressure skip
- no sample
- job scaduto prima dell'invio
- target non schedulato

Sono packet loss ICMP:

- pacchetto ICMP inviato
- nessuna risposta entro timeout

Le finestre 5m, 1h, 6h e 24h usano la stessa logica del live.
