# NOC Material Pro v7.0.0 Bug Audit Report

**Versione:** v7.0.0 Windows Professional Stable Rebuild  
**Base:** v6.0.5 Windows Definitive Screenshot True Theme Exact UI Audit Fix  
**Scope:** rebuild controllata, stabilizzazione, audit, hardening sicurezza e parity funzionale.

## File modificati
- `internal/core/app.go`
- `internal/server/router.go`
- `internal/server/router_test.go`
- `web/app.js`
- `web/index.html`
- `README.txt`
- `CHANGELOG.txt`
- `VERSION.txt`
- `CHANGELOG_v7.0.0.md`
- `FUNCTIONAL_PARITY_CHECK_v7.0.0.md`
- `PERFORMANCE_AUDIT_REPORT_v7.0.0.md`

## Bug / rischi corretti
1. **Confronto password dashboard non constant-time**
   - Corretto in `internal/core/app.go` usando `crypto/subtle.ConstantTimeCompare`.
   - Riduce differenze temporali su verifica password Admin/Read-only in LAN/VPN.

2. **Confronto token API locale non constant-time**
   - Corretto in `internal/server/router.go` usando `crypto/subtle.ConstantTimeCompare`.
   - Mantiene compatibilità con token query/header esistente.

3. **Lista screenshot non ordinata in modo deterministico**
   - Corretto in `screenshotList`.
   - Ora conserva gli ultimi 50 screenshot per data modifica e li restituisce dal più recente al meno recente.

4. **Codice morto in endpoint retention storico latenze**
   - Rimosso un `return` duplicato in `latencyHistoryRetention`.
   - Nessun cambio funzionale, solo pulizia/stabilità.

5. **Copertura test screenshot lato server migliorata**
   - Aggiunti test su sanitizzazione filename, accettazione PNG, rifiuto payload non PNG e ordinamento lista screenshot.

## Funzioni non rimosse
La rebuild mantiene tutte le aree funzionali della v6.0.5: Dashboard, Latenze Live, WinMTR Lite Multi Target, gestione destinazioni, import CSV, export dati, screenshot completo, Light Ops, Dark Ops, Auto theme, topbar/sidebar/right dock, grafici, eventi/log, report, accesso LAN/smartphone, autenticazione/sicurezza, modalità debug e script Windows.

## Test eseguiti
- `node --check web/app.js`: **OK**
- `go test ./...`: **OK**
- `go vet ./...`: **OK**
- Build Windows x64 GUI `NOCMaterialPro.exe`: **OK**
- Build Windows x64 DEBUG `NOCMaterialPro_DEBUG.exe`: **OK**
- Verifica presenza file principali: **OK**
- Verifica ZIP finale: da eseguire dopo packaging e registrata in `SHA256.txt`.

## Verifica screenshot
- Logica screenshot v6.0.5 mantenuta come base approvata.
- Nessun override nuovo che altera Light Ops / Dark Ops.
- Endpoint salvataggio screenshot e lista screenshot testati lato server.
- Limite noto: il runtime visuale completo in Chromium è soggetto alle policy sandbox dell'ambiente di test; la verifica definitiva degli screenshot WYSIWYG va ripetuta sull'EXE Windows reale.

## Limiti noti
- I test automatici in sandbox non sostituiscono il collaudo reale su Windows per ICMP nativo, firewall, browser embedded e privilegi di rete.
- La verifica prestazionale con 200+ target è stata auditata staticamente sulla configurazione/scheduler e tramite test esistenti, ma il carico reale dipende da rete, firewall, antivirus e privilegi ICMP del PC.

## Esito
Nessun bug rilevato nei test automatici eseguiti. I limiti runtime Windows/ICMP sono documentati sopra.
