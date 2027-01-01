# Changelog — v1.0.0 RTT Native / Route Clean (13/12/2026)

- FIX WinMTR IPv4/IPv6: continuità statistica cumulativa destinazione finale al cambio TTL, una riga corrente, dettaglio traceHop separato, historicalHops, gestione cambio ruolo e osservazioni sconosciute; nessuna sonda aggiuntiva.
- FIX GUI: eliminazione reale Strumenti & Export e riferimenti desktop/mobile; fallback vecchia navigazione, cache aggiornata.
- FIX download contestuali: binding al download autenticato per collegamenti residui data-href.
- FIX semantica indicatori: NO REPLY anziché attribuzione certa a rate limiting; jitter media anziché low fisso.
- TEST nuovi casi route IPv4/IPv6 e confronto base/candidata; aggiornamento asserzioni GUI interessate dalla rimozione/cache.
- PRESERVATI: motori nativi ICMP e RTT, scheduler, aggregazione, renderer Atlas Signal Master, temi, screenshot, HTTPS/TLS, avvii, API condivise e struttura portable.
- BUILD: Go 1.27.4 Windows AMD64, GUI/DEBUG; stessi byte a ricompilazione GUI. Vedere REPORT.md per prove e limiti.
