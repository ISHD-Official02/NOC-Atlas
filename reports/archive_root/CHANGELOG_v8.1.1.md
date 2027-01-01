# CHANGELOG v8.1.1 - Windows Security Hardening And Bug Audit Fix

Base: v8.1.0 Windows Operations Intelligence 300Plus Edition.

## Security hardening
- Rimosso il token sensibile dalla URL del browser dopo il bootstrap frontend con `history.replaceState()`.
- Endpoint `/status` protetto tramite lo stesso controllo token/sessione degli endpoint operativi.
- Hash password dashboard migrato a PBKDF2-HMAC-SHA256 con salt univoco e formato versionato; gli hash legacy SHA-256 salati restano accettati e vengono migrati automaticamente al primo login riuscito.
- Variabile `NOC_ADMIN_PASSWORD` rimossa dall'ambiente del processo dopo il setup LAN.
- Rate limit login più severo con blocco temporaneo progressivo dopo tentativi falliti.
- Cookie sessione con `HttpOnly`, `SameSite=Lax` e `Secure` quando il server è servito via HTTPS.
- Header sicurezza HTTP aggiunti/rafforzati: `X-Content-Type-Options`, `X-Frame-Options`, `Referrer-Policy`, `Permissions-Policy`, `Cache-Control` per dati sensibili.
- Rimozione `Access-Control-Allow-Origin: null` dagli endpoint autenticati.

## Import/export hardening
- Limiti più severi su payload JSON generici e screenshot.
- Screenshot WYSIWYG vincolato a `application/json`, PNG reale, path interno e dimensione massima controllata.
- Import DOCX/ZIP protetto con limiti su dimensione file, numero entry, dimensione singola entry, dimensione decompressa totale e path traversal.
- Report Markdown Operations con escaping celle per nomi destinazione contenenti pipe `|`, backslash, newline e backtick.

## Bugfix
- Corretto conteggio `enabled/disabled/scheduled/notScheduled` nella Group Coverage per target disabilitati.
- Script `.cmd`, `VERSION.txt`, frontend/backend version e cache PWA aggiornati alla v8.1.1.

## Non modificato
- ICMP RAW, packet loss RAW, Sent/Recv, WinMTR RAW, decimali WinMTR, N/D WinMTR.
- LAN Production, RAM retention, scheduler 300+, Operations Intelligence, CSV import nomi completi.
- Layout desktop/mobile, temi, screenshot WYSIWYG e logica principale di monitoraggio.
