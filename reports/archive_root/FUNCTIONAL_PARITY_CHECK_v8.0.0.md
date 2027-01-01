# Functional Parity Check v8.0.0

| Area | Esito | Verifica |
|---|---|---|
| ICMP Windows RAW | Preservato | File `internal/network/network.go` e `ping_windows.go` byte-identici alla v7.0.6 |
| Sent / Recv / Loss RAW | Preservato | Test RAW esistenti superati |
| WinMTR per-hop RAW | Preservato | Test Sent/Recv/Loss e route-change superati |
| Scheduler ICMP | Non riscritto | Modifiche limitate a retention/persistenza/lifecycle |
| Dashboard desktop | Reference lock mantenuto | Confronto statico 1920×1080: differenza 0,00463% oltre soglia, principalmente testo versione |
| Light / Dark / Hybrid Ops | Mantenuti | CSS desktop esistente preservato; nuovi override mobile scoped |
| Screenshot WYSIWYG | Mantenuto | Test screenshot backend esistenti superati |
| CSV/import/export | Mantenuti | Endpoint e test import esistenti superati |
| Lista monitor 200+ | Mantenuta | Virtualizzazione esistente preservata e usata anche mobile |
| LAN Admin/Read-only | Mantenuta | Controlli backend e test health Admin-only superati |
| Storico | Migliorato senza rimozione | Recenti in RAM, archivio completo JSONL su disco |
| WinMTR desktop | Mantenuto | Vista mobile aggiunta senza alterare quella desktop |

Nessuna funzionalità della v7.0.6 è stata intenzionalmente rimossa. Le nuove impostazioni e la sezione “Salute applicazione” sono aggiunte isolate.
