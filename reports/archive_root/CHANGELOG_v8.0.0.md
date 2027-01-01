# Changelog v8.0.0

## Production LAN
- Accesso LAN disponibile direttamente in `NOCMaterialPro.exe`.
- La build DEBUG è ora riservata alla diagnostica.
- Nuovi script Locale, LAN Production, DEBUG, firewall privato, rimozione regola e verifica porta.
- I vecchi script LAN vengono reindirizzati alla modalità Production per evitare l’avvio involontario della DEBUG.

## Stabilità memoria
- Sostituita la cronologia residente fino a 100.000 punti/monitor con una finestra bounded.
- Sostituiti snapshot e riscritture JSON complete con persistenza JSONL incrementale.
- Un solo writer storico attivo.
- Coda pending bounded e contatore degli eventuali scarti durante errori prolungati dello storage.
- Lettura tail inversa e stop anticipato per grafici/avvio.
- Retention e compattazione su disco.
- Eventi e WinMTR bounded; cleanup sessioni completate.
- Cleanup client LAN, sessioni e rate bucket.

## Multi-client e diagnostica
- Limite client LAN configurabile.
- Stato runtime Admin: memoria privata, working set, heap, goroutine, GC, campioni, writer, WinMTR, client e storage.
- Metriche directory memorizzate per 60 secondi per evitare I/O diagnostico ripetitivo.

## Mobile
- Bottom navigation dedicata.
- Dashboard e card responsive.
- Lista monitor virtualizzata.
- WinMTR mobile a card espandibili con gli stessi dati RAW del desktop.
- Sospensione refresh/rendering quando il browser è in background.
- PWA opzionale con API escluse dalla cache.

## Compatibilità
- ICMP RAW e WinMTR RAW preservati dalla v7.0.6.
- UI desktop, temi e screenshot WYSIWYG preservati.
- Backup pre-migrazione e rollback dei file storico legacy.
