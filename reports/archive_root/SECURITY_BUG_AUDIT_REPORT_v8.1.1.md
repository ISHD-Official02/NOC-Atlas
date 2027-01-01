# SECURITY BUG AUDIT REPORT v8.1.1

## Base verificata
- v8.1.0 Windows Operations Intelligence 300Plus Edition.

## Fix applicati
1. **Token in URL**: il frontend legge `?token=...`, lo salva come prima in `sessionStorage` e rimuove immediatamente token/secret/password dalla barra indirizzi tramite `history.replaceState()`.
2. **/status**: la pagina `/status` non è più pubblica in LAN; usa `withToken`, quindi richiede token/sessione valida.
3. **Password Admin iniziale**: `NOC_ADMIN_PASSWORD` viene eliminata dall'ambiente del processo con `os.Unsetenv()` dopo la lettura durante `--lan-setup`.
4. **Password hashing**: introdotto PBKDF2-HMAC-SHA256 con 210000 iterazioni, salt univoco e formato versionato `pbkdf2-sha256$v1$...`. Gli hash legacy SHA-256 salati vengono migrati al primo login riuscito.
5. **Rate limit login**: aggiunto blocco progressivo per IP/ruolo dopo fallimenti ripetuti, con errori generici per ridurre enumerazione.
6. **Session hardening**: cookie sessione `HttpOnly`, `SameSite=Lax`, `Secure` su HTTPS; cleanup sessioni esistente preservato.
7. **Security headers**: aggiunti header anti-sniffing, anti-framing, referrer policy e permissions policy.
8. **CORS**: rimosso header permissivo `Access-Control-Allow-Origin: null` dagli endpoint autenticati.
9. **Screenshot**: payload ridotto/validato, solo JSON/PNG, path interno sanitizzato e limite dimensione PNG controllato.
10. **DOCX/ZIP**: limiti su entry ZIP, dimensione decompressa, entry singola e path traversal.
11. **Markdown report**: escaping pipe/backslash/newline/backtick nelle tabelle Operations.
12. **Group Coverage**: conteggio target abilitati/disabilitati/schedulati corretto.

## Endpoint verificati logicamente
- `/api/auth/login`, `/api/auth/logout`, `/api/auth/me`.
- `/status`.
- `/api/screenshots/save`, `/api/screenshots/list`.
- `/api/operations/*`.
- Endpoint import/export/monitor protetti da `withToken`.

## Limiti residui
- La v8.1.1 è una patch locale/LAN; per esposizione Internet diretta resta consigliato usare VPN/reverse proxy HTTPS con protezioni dedicate.
- Il token locale può ancora autenticare API tramite header `X-NOC-Token`, ma non resta più nella barra indirizzi dopo il bootstrap.
- La validazione cross-browser reale su tutti i dispositivi deve essere confermata sulla macchina dell'utente.
