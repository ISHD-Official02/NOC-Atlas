# Fase 2 — 31/12/2026 — Build ID engineering-audit-f2-20261231

Versione invariata 1.0.0-stable. Build candidata: non eseguita su Windows, non sostituisce la baseline del 26/12/2026.

- BUG-F2-0001 (P1): WinMTR nasconde il Packet Loss reale verso il target e conta cambi percorso inesistenti. La sonda senza risposta resta in attesa di attribuzione. Se il target torna a rispondere a quel TTL è persa e viene aggiunta a Sent; se risponde un router, o il target risponde più lontano per 10 cicli, il percorso è cambiato e non viene aggiunta perdita.
- BUG-F2-0002 (P2): Scheduler: con intervalli diversi alcune sonde partono in ritardo e altre risultano 'saltate' senza esserlo. planSchedulerCycle: chi scade nel ciclo parte alla scadenza, chi non scade resta fuori senza essere conteggiato. Con intervalli uguali gli istanti sono identici a prima.
- BUG-F2-0003 (P1): Una perdita sotto lo 0,1% appare come 0,0%; una disponibilità del 99,96% come 100,0%. I decimali aumentano solo quando servono a distinguere il valore da 0 e da 100. I valori ordinari non cambiano aspetto.
- BUG-F2-0004 (P2): Report ed esportazioni WinMTR/ICMP stampano 0.0 per perdite piccole. FormatPercent e lossText: stesse regole della GUI, N/D senza sonde.
- BUG-F2-0005 (P2): Dopo una risposta da 0 ms la GUI continua a mostrare RTT e jitter precedenti. Lo snapshot ricevuto, che è completo, sostituisce quello precedente.
- BUG-F2-0006 (P2): Un RTT valido di 0 ms è trattato come dato mancante nella salute operativa. Decide CurrentRTTAvailable; media arrotondata e non troncata.
- BUG-F2-0007 (P2): Loss 0,0% mostrato senza alcuna sonda inviata. N/D quando Sent = 0; campi aggiuntivi lossAvailable e latencyAvailable.
- BUG-F2-0008 (P2): Verifica con ping esterno: 'Host di destinazione non raggiungibile' contato come risposta. Le righe con errore ICMP vengono sottratte dalle risposte. Con 0 risposte la GUI mostra 0 e N/D.
- BUG-F2-0009 (P2): WinMTR fonde le risposte di router diversi allo stesso TTL sotto l'ultimo indirizzo. Elenco degli indirizzi osservati con risposte e RTT propri (massimo 16), nel JSON e nel dettaglio hop. Le mancate risposte restano all'hop: non hanno mittente.
- BUG-F2-0010 (P3): PNG WinMTR: 0,0% per target non confermato o hop senza sonde. N/D.
- BUG-F2-0011 (P2): Grafico di sessione WinMTR disegna 0 ms quando nessuno ha risposto. Campo aggiuntivo noReply; il punto non viene disegnato. Algoritmo grafico invariato.
- BUG-F2-0012 (P2): Vista Advanced: colonne Timeout e DNS err azzerate dopo il recupero. timeoutCount e dnsErrorCount.
- BUG-F2-0013 (P3): Destinazioni: il filtro 'Senza gruppo' non trova nulla. destinationGroupLabel usata sia nell'elenco sia nel filtro.
- BUG-F2-0014 (P3): Intervallo di 90 s mostrato come 2m. 1m 30s.
- BUG-F2-0015 (P3): 'Trend ultimi 15 min' confronta circa 15 secondi. Primo valore degli ultimi 15 minuti; il testo riporta i minuti effettivi.
- BUG-F2-0016 (P2): Eventi e incidenti di monitor omonimi mescolati. Il nome vale solo per le voci salvate senza ID.
- BUG-F2-0017 (P3): Dopo ridimensionamento o rotazione la latenza media diventa N/D fino all'aggiornamento seguente. Il ridisegno usa l'ultimo stato ricevuto.
- BUG-F2-0018 (P3): WinMTR: selettore Vista vuoto. 'auto' seleziona Comfort, che è il suo significato.
- BUG-F2-0019 (P2): Disattivando lo storico la durata di conservazione diventa 1 giorno. La durata scelta viene conservata.
- BUG-F2-0020 (P3): Ping esterno con molte sonde interrotto a 45 secondi. Limite proporzionale: sonde + 15 s, minimo 45.
- BUG-F2-0021 (P3): Elenco target WinMTR non aggiornato dopo un cambio nome o una variazione piccola. Chiave con valori esatti, nome, indirizzo e gruppo.
- SEC-F2-0001 (P3): ping, tracert e rundll32 cercati nel PATH. Percorso completo di System32 da GetSystemDirectoryW
- SEC-F2-0002 (P2): Una sola richiesta di storico completo occupa 1,3-2 GB di RAM. Invio di una destinazione alla volta, stesso contenuto

Campi aggiunti alle API: `lossAvailable`, `latencyAvailable`, `responders`, `noReply`, `endToEndLostBeforeReply`, `endToEndPendingProbes`, `endToEndUnattributedProbes`. Nessun campo rimosso.

Invariati: renderer Atlas Signal Master, `style.css`, `ping_windows.go`, script CMD, formati di configurazione e storico.
