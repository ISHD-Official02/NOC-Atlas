# NOC Material Pro Network Suite v6.0.5

## Windows Definitive Screenshot True Theme Exact UI Audit Fix

Base: v6.0.4 Windows True Current View Full Page Screenshot Fix

### Novità

- Correzione definitiva della funzione `Screenshot completo`.
- Screenshot WYSIWYG della UI reale corrente.
- Light Ops preservato correttamente: shell/topbar/sidebar scure e workspace chiaro.
- Dark Ops preservato correttamente senza palette artificiali.
- Screenshot full-page verticale senza cambiare larghezza viewport o breakpoint responsive.
- Nessuna apertura artificiale di menu, sidebar, right dock, drawer, modali, tabelle o liste.
- Esclusione toast temporanei dal PNG.
- Stato live di form, select, checkbox, radio, details e canvas/grafici preservato.
- Fix canvas tainted durante export PNG da SVG/foreignObject.

### Non modificato

- Motore ICMP.
- Motore WinMTR/traceroute.
- Calcolo latenze.
- Storico grafico.
- Import CSV.
- Gestione monitor.
- Accesso LAN/smartphone.
- Autenticazione/sicurezza.
- Alert/eventi.

### Verifiche

- `node --check web/app.js`: OK.
- `go test ./...`: OK.
- Build Windows x64 GUI: OK.
- Build Windows x64 DEBUG: OK.
- Test screenshot Light Ops/Dark Ops Dashboard, Latenze Live e WinMTR: OK.

Esito: nessun bug rilevato nei test eseguiti.
