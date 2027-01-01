# Memory Audit and Retention Report v8.0.0

## Evidenza trovata nella v7.0.6
La funzione legacy `persistentHistoryLimit` poteva portare la cronologia residente a 100.000 elementi per monitor. Con 180–200 monitor ciò consentiva teoricamente decine di milioni di strutture residenti.

Il salvataggio periodico eseguiva inoltre:
1. copia completa di ogni slice storico;
2. costruzione di una mappa snapshot di tutti i monitor;
3. serializzazione JSON completa;
4. scrittura completa dei file ogni 30/60 secondi;
5. avvio asincrono senza un vincolo esplicito di singolo writer.

Questa combinazione spiega plausibilmente l’aumento di RAM e GC osservato dopo molte ore, soprattutto nella build DEBUG e con numerosi monitor. La conclusione deriva dall’audit del codice, non da un profilo heap di 10 ore acquisito sul PC dell’utente.

## Nuova architettura
### RAM recente bounded
- Default: 2.400 punti/monitor.
- 100+ monitor: cap 1.800.
- 200+ monitor: cap 1.200.
- 300+ monitor: cap 900.
- Minimo configurabile sicuro: 120; massimo assoluto: 20.000.

### Persistenza completa su disco
- Un file append-only JSONL per monitor.
- Scrittura dei soli nuovi punti.
- Un solo writer attivo.
- `fsync` e chiusura ordinata.
- Migrazione streaming dei vecchi array JSON.
- Compattazione per retention.

### Lettura efficiente
- Lettura dal fondo del file.
- Stop al cutoff temporale o al numero di punti richiesto.
- Nessuna scansione necessaria di tutti i giorni conservati per una semplice vista recente.
- Aggregazione soltanto della finestra richiesta.

### Backpressure e fault containment
- La coda pending è bounded per monitor.
- In condizioni normali viene svuotata ogni 30/60 secondi.
- In caso di storage fermo per molto tempo, la suite protegge il processo da crescita infinita; gli eventuali punti rimossi dalla coda sono conteggiati in `droppedHistoryThisRun` e mostrati come warning Admin.

### Altre strutture bounded
- Eventi residenti.
- Punti ed eventi WinMTR per target.
- Retention WinMTR terminati.
- Client LAN recenti.
- Sessioni scadute.
- Rate bucket.
- Metriche storage cache per 60 secondi.

## Diagnostica integrata
La sezione Admin mostra:
- memoria privata e working set;
- HeapAlloc, HeapInuse, HeapSys, HeapIdle, StackInuse;
- GC e goroutine;
- crescita stimata oraria;
- campioni residenti, pending, persistiti, compattati e scartati;
- writer storico;
- WinMTR residenti;
- client, richieste e sessioni LAN;
- spazio e dimensioni storage.

## Test automatici
- Cap e mantenimento dei campioni più recenti.
- Cap automatici 100/200/300+.
- Flush incrementale dei soli pending.
- Coda pending bounded.
- Migrazione legacy, rollback e caricamento tail.
- Compattazione retention.
- Lettura inversa più recente e stop al limite.
- Race detector.

## Obiettivi, non garanzie
Per circa 180–200 monitor il target indicativo è 0,8–2,5 GB, dipendente da intervalli, WinMTR, client e storico aperto. Il requisito principale è l’assenza di crescita lineare e il raggiungimento di un plateau dopo il warm-up.

La prova definitiva richiede 24–48 ore sul sistema Windows reale dell’utente.
