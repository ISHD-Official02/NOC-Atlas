README SECURITY - NOC Material Pro Network Suite v1.8 Security Stable
====================================================================

Controlli principali applicati:

1. Localhost only
   Il server ascolta solo su 127.0.0.1. Le richieste non-loopback sono bloccate.

2. Token API locale
   Le API, tranne /api/health, richiedono token locale. Il token non viene mostrato nei dati app/diagnostica: viene mostrato solo un fingerprint.

3. Rate limit locale
   Aggiunto rate limit leggero sugli endpoint, più restrittivo su operazioni sensibili come export, reset, delete e POST.

4. Validazione input
   Monitor, host, target WinMTR, gruppi, tag, intervalli e timeout sono normalizzati e validati lato backend.

5. Export sicuri
   I nomi file di download vengono sanitizzati. Gli export CSV mitigano CSV injection sui campi testuali.

6. Config e storico robusti
   Scrittura atomica con file .tmp, backup .bak e recovery già presente sui JSON corrotti.

7. Logging sicuro
   Log sanitizzati, security.log e rotazione fino a 5 MB x 5 file.

8. Safe Mode security
   Lo script RESET_SECURITY_SAFE_MODE.cmd avvia il programma con --security-safe-mode, disabilitando apertura browser automatica e rigenerando token runtime.

Verifica consigliata:
- Eseguire VERIFY_SHA256.cmd.
- Avviare START_NORMAL.cmd.
- Controllare in diagnostica: bind 127.0.0.1, remote access disabled, token fingerprint presente.
