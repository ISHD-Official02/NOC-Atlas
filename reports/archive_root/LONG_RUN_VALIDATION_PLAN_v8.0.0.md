# Long-Run Validation Plan v8.0.0

## Scenario raccomandato
- 180–200+ monitor reali.
- Avvio con `AVVIA_LAN_PRODUZIONE.cmd`.
- Browser desktop aperto.
- Uno smartphone collegato.
- Opzionale: tablet o secondo browser.
- Almeno una sessione WinMTR periodica.
- Almeno uno screenshot e un export.
- Durata: prima 24 ore, poi 48 ore.

## Rilevazioni
Annotare a:
- avvio;
- 30 minuti;
- 1 ora;
- 3 ore;
- 6 ore;
- 12 ore;
- 24 ore;
- 48 ore.

Dalla sezione “Salute applicazione” registrare:
- RAM privata e working set;
- HeapAlloc, HeapInuse, HeapSys, HeapIdle;
- goroutine e GC;
- crescita stimata oraria;
- campioni RAM, pending, persistiti, compattati e scartati;
- writer storico;
- client, richieste e sessioni LAN;
- punti/sessioni WinMTR;
- dimensione storico/log e spazio libero;
- warning/errori.

## Criterio plateau
Dopo il warm-up:
- nessuna crescita lineare continua della RAM;
- HeapInuse oscillante ma non monotono;
- goroutine/ticker senza crescita ad ogni reconnect;
- pending history che torna verso zero dopo il flush;
- `droppedHistoryThisRun = 0` con storage sano;
- disconnessione smartphone senza aumento permanente di client/sessioni;
- picchi di screenshot/export/WinMTR temporanei.

## Parità funzionale
Confrontare alcuni target con la v7.0.6:
- Sent e Recv;
- Loss RAW;
- Current/Min/Avg/Max/Jitter;
- timeout e DNS error;
- WinMTR per-hop Best/Avg/Worst/Last e Loss RAW.

## Condizioni per promozione a stabile 24/7
- 24–48 ore completate senza crescita incontrollata;
- nessun blocco/freeze;
- nessun campione scartato con disco sano;
- nessuna regressione ICMP/WinMTR;
- dashboard desktop e mobile utilizzabili;
- login Admin/Read-only corretto;
- riavvio e recupero dati corretti.
