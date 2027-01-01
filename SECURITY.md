# Security Policy

## Supported release

The currently supported public baseline is **NOC Atlas v1.0.0 Stable** (`1.0.0-stable`).
Historical NOC Material Pro Network Suite build reports are retained for traceability,
but they are not separate supported products.

## Reporting a vulnerability

For a public GitHub repository, use **GitHub Private Vulnerability Reporting / Security
Advisories** whenever it is enabled. Do not publish credentials, tokens, private network
addresses, proof-of-concept exploit details, or other sensitive material in a public issue.

If Private Vulnerability Reporting is not available, open only a minimal public issue asking
the maintainer to provide a private reporting channel. Do **not** include exploit steps,
secrets, private addresses, attachments containing sensitive data, or weaponized proof-of-concept
material in that public issue.

A useful private report should include:

- affected component and operating system;
- exact steps needed to reproduce the issue;
- expected and observed behavior;
- whether local, LAN, VPN, authentication, or administrator access is required;
- logs or screenshots with secrets and personal data removed;
- an assessment of realistic impact, separating confirmed impact from speculation.

## Security boundaries

NOC Atlas is designed primarily for local/LAN/private-VPN operation. Public Internet
exposure is not an intended deployment model. LAN mode requires the Admin authentication
flow and Windows Firewall should remain restricted to the appropriate private scope.

## Secrets

Never commit runtime `data/`, password hashes copied from a real installation, API/session
tokens, exported diagnostics containing private information, certificates, private keys,
or real user credentials.

## HTTP/HTTPS e reverse proxy Tailscale Serve (10/09/2026, storico precedente)

NOC Atlas v1.0.0 puo mantenere HTTP e, opzionalmente, esporre un secondo listener HTTPS nativo.
Quando viene usato un reverse proxy locale (ad esempio Tailscale Serve), gli header
`X-Forwarded-Proto`, `X-Forwarded-Host` e `X-Forwarded-For` vengono considerati attendibili
soltanto se la connessione TCP immediata proviene da loopback. Non esporre un reverse proxy
non fidato sulla stessa macchina senza preservare questo confine.

Per accesso Tailscale privato usare Serve e non Funnel. La modalita Dashboard "Solo questo PC"
continua intenzionalmente a rifiutare un client remoto anche se inoltrato da un proxy loopback.

## HTTPS-first default transport (10/09/2026)

La configurazione di rete predefinita e ora `dashboardTransportMode=https`: il listener HTTPS nativo e
il solo listener esposto sul bind di rete. Il listener HTTP viene vincolato a `127.0.0.1` ed e mantenuto
come backend di servizio per Tailscale Serve/recovery. Le richieste HTTP dirette vengono reindirizzate
verso HTTPS quando TLS e operativo; un reverse proxy HTTPS loopback fidato puo raggiungere il backend.
L'utente puo selezionare esplicitamente `http_https` o `http` dalle Impostazioni. Un errore TLS in modalita
HTTPS non provoca un downgrade HTTP sulla LAN: resta soltanto recovery loopback.

## HTTPS-only transport definitivo (11/09/2026)

Lo stato corrente di NOC Atlas v1.0.0 e HTTPS-only. Il runtime non avvia listener HTTP,
neppure su loopback, e non implementa fallback plaintext in caso di errore TLS. Le vecchie
modalita `http` e `http_https` vengono normalizzate a `https` e non possono riattivare HTTP.
LAN/VPN/Tailscale accedono al listener TLS nativo. Le sezioni precedenti sul dual transport
sono mantenute soltanto come cronologia della release e risultano superate.
