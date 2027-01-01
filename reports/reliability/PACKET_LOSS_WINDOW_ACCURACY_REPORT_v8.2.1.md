# Packet Loss Window Accuracy Report v8.2.1

Formula definitiva:

`Loss % = ((SentICMP - RecvICMP) / SentICMP) * 100`

Sono esclusi dal loss ICMP:

- DNS error
- scheduler skip
- backpressure skip
- no sample
- expired before send
- target non schedulato

Sono inclusi nel loss ICMP:

- pacchetto ICMP inviato
- timeout dopo invio

Test automatici aggiunti:

- DNS escluso dalla finestra.
- Backpressure escluso dalla finestra.
- Timeout after send contato come loss.
- Finestra con soli eventi non-ICMP non produce 100% loss.
