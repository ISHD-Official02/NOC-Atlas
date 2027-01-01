# Migration and Rollback Report v8.0.0

## Backup pre-v8
Al primo avvio, se vengono rilevati file dati esistenti, la suite crea:
- backup ZIP `v7.0.6_pre_v8_migration`;
- marker `.v8_migration_backup_done` per evitare copie ripetute ad ogni avvio.

## Migrazione storico
Per ciascun monitor:
1. il file legacy JSON viene aperto in streaming;
2. viene creata una copia `*.v7.0.6.rollback.bak`;
3. i punti validi nella retention vengono convertiti in un file temporaneo JSONL;
4. il file temporaneo viene sincronizzato;
5. la sostituzione viene eseguita solo dopo completamento corretto;
6. l’originale non viene eliminato.

## Compatibilità
- Configurazioni, monitor, eventi, target WinMTR, temi e credenziali vengono letti dal formato v7.0.6.
- I nuovi campi Settings ricevono default conservativi se assenti.
- La v7.0.6 deve essere conservata in una cartella distinta come rollback operativo.

## Recupero errore
- Migrazione incompleta: il temporaneo viene rimosso e il legacy resta disponibile.
- JSONL già valido: la migrazione non viene ripetuta.
- Dati corrotti: i file originali/backup restano disponibili per analisi.
- Storage insufficiente: viene mostrato warning nella Salute applicazione.

## Raccomandazione
Estrarre la v8.0.0 in una nuova cartella, copiare la cartella `data` e non sovrascrivere la v7.0.6 prima del collaudo long-run.
