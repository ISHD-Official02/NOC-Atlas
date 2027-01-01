# Performance Audit Report v8.0.0

## Backend
- Worker ICMP e motore network preservati dalla v7.0.6.
- Storico residente limitato in funzione della scala.
- Scrittura incrementale dei soli nuovi campioni.
- Singolo writer storico e lock I/O separato.
- Lettura tail inversa per evitare scansioni complete.
- Cleanup di target WinMTR terminati e mappe runtime LAN.
- Metriche storage cache per 60 secondi.

## Frontend
- Refresh monitor delta già presente preservato.
- Liste monitor virtualizzate.
- Render delle sezioni pesanti soltanto quando visibili.
- Aggiornamento storico adattivo per profilo/numero monitor.
- Page Visibility: heartbeat/rendering non necessari sospesi in background.
- WinMTR mobile con card generate dagli stessi dati backend.
- Nessun secondo dataset permanente per dispositivo.

## Test di scala disponibili
- Import/test esistente fino a 500 destinazioni: superato.
- Cap logici verificati per 50, 100, 200 e 300 monitor.
- Test client LAN bounded: superato.
- Test race/concorrenza del codice Go: superato.
- API smoke locale: superato.

Questi test sono unitari/sintetici. Non sostituiscono un carico ICMP reale con 200–300 host e dispositivi LAN per 24–48 ore.

## Criteri di accettazione sul PC utente
- Goroutine senza crescita progressiva.
- Pending history normalmente vicino a zero dopo ogni flush.
- Client/sessioni eliminati dopo inattività/logout.
- RAM privata e HeapInuse in plateau.
- Nessun cambiamento in Sent/Recv/Loss RAW.
- Nessun rallentamento crescente di API, grafici o WinMTR.
