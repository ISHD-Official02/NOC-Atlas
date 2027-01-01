# External Diagnostics UI Report v8.2.1

Aggiunti pulsanti nel tab Packet Loss:

- Verifica con ping esterno
- Verifica con tracert

La diagnostica esterna usa:

- exec.Command con argomenti separati
- nessuna shell
- validazione host/IP/FQDN
- timeout
- output limitato
- parsing base di ping/tracert

Gli host malevoli con caratteri shell vengono rifiutati dalla validazione già presente.
