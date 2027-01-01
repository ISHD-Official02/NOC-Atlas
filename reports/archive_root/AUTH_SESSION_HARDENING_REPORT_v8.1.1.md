# AUTH SESSION HARDENING REPORT v8.1.1

- Login Admin/Read-only preservato.
- Password dashboard nuove salvate con PBKDF2-HMAC-SHA256, 210000 iterazioni, salt univoco e formato versionato.
- Password legacy SHA-256 salate accettate e migrate automaticamente dopo login riuscito.
- Rate limit login per IP/ruolo con blocco temporaneo progressivo.
- Errori login generici: `credenziali non valide`.
- Cookie sessione: HttpOnly, SameSite=Lax, Secure quando HTTPS.
- Logout invalida la sessione lato server e rimuove cookie.
- Read-only resta bloccato sugli endpoint di scrittura.
- Endpoint `/status` protetto da token/sessione.
- Token/Authorization/password non vengono stampati nei report generati.
