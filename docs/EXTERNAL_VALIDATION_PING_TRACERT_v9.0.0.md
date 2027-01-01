# External Validation ping/tracert v9.0.0

## Sicurezza
La diagnostica esterna usa comandi con argomenti separati e non usa shell.

Host malevoli con caratteri come `&`, `&&`, `|`, backtick, `$()`, `;` o path traversal vengono rifiutati.

## Uso
- Ping esterno: confronta loss programma vs ping di sistema.
- Tracert esterno: confronta percorso reale con WinMTR.

## Conclusioni possibili
- Coerente: nessuna perdita.
- Perdita confermata.
- Possibile falso positivo locale.
- Non verificabile.
