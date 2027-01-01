# PERFORMANCE_AUDIT_REPORT_v7.0.1.md

## Area verificata

Latenze Live / Lista Monitor / Lista Operativa con molte destinazioni.

## Obiettivo

Migliorare fluidità e leggibilità con 50/100/200+ monitor senza ridurre il numero di target monitorati.

## Ottimizzazioni applicate

### Rendering lista

- Rendering virtualizzato/intelligente sopra 120 elementi.
- La GUI renderizza solo le card visibili più overscan.
- Il motore continua a mantenere tutti i monitor.
- ScrollTop conservato tra aggiornamenti.
- Riduzione del carico DOM con liste da 200+ monitor.

### Ricerca e filtri

- Debounce sulla ricerca monitor.
- Filtri All/Up/Warn/Down/Paused mantenuti.
- Conteggio monitor visibili/totali mantenuto.

### Card monitor

- Altezza stabile 82 px.
- Griglia a colonne fisse: stato, testo, metriche, azione.
- Nessuna sovrapposizione tra nome, provider, latenza, loss e X.
- Tooltip con nome completo.

### Titolo monitor selezionato

- Titolo massimo 2 righe.
- Sottotitolo separato con provider/host/IP.
- Tooltip con nome completo.

## Matrice stimata

| Scenario | Esito |
|---|---|
| 10 monitor | Rendering completo, nessuna virtualizzazione necessaria |
| 50 monitor | Rendering completo, scroll fluido |
| 100 monitor | Rendering completo, debounce ricerca attivo |
| 200+ monitor | Virtualizzazione attiva, carico DOM ridotto |
| 300+ monitor | Virtualizzazione attiva, pronta per dataset più grandi |

## Limiti noti

La misurazione FPS/CPU reale va confermata sul notebook Windows dell'utente con il dataset effettivo e ICMP attivo.
