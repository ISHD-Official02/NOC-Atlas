# NOC Material Pro Network Suite v7.0.0

**Nome build:** Windows Professional Stable Rebuild  
**Base:** v6.0.5 Windows Definitive Screenshot True Theme Exact UI Audit Fix

## Rebuild controllata
Questa versione riorganizza e stabilizza la base v6.0.5 senza rimuovere funzionalità. La v6.0.5 rimane il riferimento funzionale e grafico.

## Miglioramenti
- Versioning backend/frontend aggiornato alla linea v7.
- Hardening sicurezza su token API e password dashboard con confronto constant-time.
- Lista screenshot ordinata in modo deterministico dal più recente.
- Endpoint screenshot/export mantenuti con limiti payload già validati.
- Rimosso codice morto in un endpoint dello storico latenze.
- Aggiunti test server per screenshot save, validazione PNG, sanitizzazione filename e lista screenshot.

## Funzioni mantenute
Dashboard, Latenze Live, WinMTR Lite Multi Target, gestione destinazioni, import CSV, export dati, screenshot completo, Light Ops, Dark Ops, Auto theme, topbar/sidebar/right dock, grafici, eventi/log, report, LAN/smartphone, autenticazione/sicurezza e modalità debug.

## Compatibilità
Pacchetto Windows x64 portable, senza installazione richiesta. La struttura data/logs/exports/reports/backups/config viene mantenuta.

## Esito
Nessun bug rilevato nei test automatici eseguiti.
