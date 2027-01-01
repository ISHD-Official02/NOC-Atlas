# EXTERNAL_VALIDATION_REPORT_v8.2.0

## Diagnostica opzionale
- `/api/reliability/external-ping?host=HOST&count=20`
- `/api/reliability/external-trace?host=HOST`

## Sicurezza
- Host validato come IP/FQDN.
- Nessun uso della shell.
- `exec.CommandContext` con argomenti separati.
- Timeout comando e output limitato.
- Endpoint eseguibili solo Admin.

## Uso
Serve per confrontare il dato interno con `ping` e `tracert/traceroute`. Non sostituisce il motore ICMP interno.
