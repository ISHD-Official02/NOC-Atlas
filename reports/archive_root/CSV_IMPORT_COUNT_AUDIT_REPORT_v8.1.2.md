# CSV IMPORT COUNT AUDIT REPORT v8.1.3

## Formato supportato

`Nome,Host,Gruppo,IntervalloSec`

## Conteggi ora tracciati

- Righe lette
- Target validi
- Nuovi target
- Target aggiornati
- Duplicati nel CSV
- Duplicati già presenti
- Scartati
- IPv4 / FQDN
- IP sospetti
- Intervallo rilevato
- Gruppi rilevati
- Nomi completi preservati

## Persistenza audit

L'ultimo import viene salvato in `data/settings/last_import_audit.json` e mostrato nella Lista destinazioni, Operations Intelligence e report inventory.
