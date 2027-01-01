# IMPORT EXPORT HARDENING REPORT v8.1.1

## CSV
- Supporto formato `Nome,Host,Gruppo,IntervalloSec` preservato.
- Nomi completi con pipe `|` preservati.
- Limite contenuto testuale import applicato.

## DOCX/ZIP
- DOCX trattato come ZIP e letto senza estrazione su filesystem.
- Limiti: numero entry, dimensione entry singola, dimensione decompressa totale.
- Rifiutati path assoluti, `../` e path ZIP sospetti.

## Screenshot
- Endpoint accetta solo JSON con PNG base64 valido.
- Limite payload JSON e PNG rafforzato.
- File salvato solo in cartella screenshot interna con nome generato e sanitizzato.

## Markdown
- Operations Report 300+ fa escaping di pipe, backslash, newline e backtick nelle celle tabellari.
