# NOC Atlas v1.0.0 Stable Portable — MemoryFix r8

## Ambito e diagnosi
Base esclusiva: SOURCE e EXE_ONLY r7 del 28/11/2026. SHA256 EXE r7: `80570f5d568af96dbe17366322a6f2de60461433452de9392d56b5dec9ed5504`. Screenshot utente: Task Manager 698,8 MB memoria, CPU 1,9%; una singola osservazione non identifica private bytes, heap vivo, andamento temporale o causa esclusiva. Nessun accesso alla macchina Windows reale.

Analisi mirata: `internal/core/app.go` (allocazione e cap storico, caricamento coda/persistenza, retry, API), `models.go` (HistoryPoint 448 byte su x64), `health_v8.go` (contatori e campioni memoria limitati a 60), `process_memory_windows.go` (GetProcessMemoryInfo), `internal/network/ping_windows.go` (chiusura handle mediante defer; buffer locali), `network.go` (cache DNS a scadenza), `router.go` (snapshot/API). MTR: storico e cache DNS già limitati nella logica corrente. L'analisi statica di handle/buffer non sostituisce test Windows; nessuna modifica a tali motori.

## Problemi riprodotti
1. `appendBoundedHistory`: se len=1800/cap=2400 e limite scende a 900, r7 conserva len=1800/cap=2400; r8 len/cap=900, ultimi 900 campioni. `newMonitor` preallocava capacità dipendente dal numero di destinazioni al momento dell'inserimento, lasciando capacità sovradimensionate. Allocazione progressiva e ridimensionamento del backing store; limiti di memoria già configurati invariati. Reset libera l'array; non modifica ritenzione persistente.
2. `runHistoryFlush` e `FlushLatencyHistory`: ripristino batch fallito + nuovi arrivi senza limite; r7 700 contro limite 600 al quarto ciclo del test, r8 limita esattamente e contabilizza scarti. In caso di disco indisponibile a lungo la politica già esistente prevede scarti quando si satura il buffer: non è garanzia di persistenza in assenza di storage. La nuova logica applica il limite anche al merge. Test recupero dopo errore effettivo di I/O; test sano 2.560 record, nessuno scarto.
3. `LatencyHistoryStatus`: costruiva copia e sort di tutti i campioni anche per conoscere min/max timestamp e count. Nuova scansione O(n), senza copia.
4. `LatencyHistory`: due mappe con chiavi HistoryPoint da 448 byte; indice timestamp e confronto integrale della stessa struttura normalizzata, molteplicità preservata, nessun hash probabilistico; RAW invertito in-place, nessun cambio di timestamp/precisione.
5. `streamHistoryJSONL`: allocava due buffer e una slice di righe per blocco; riuso buffer e scansione inversa. Scan span non necessario per intervalli a bucket fisso; per 7d/30d si interrompe soltanto oltre ultima soglia rilevante. Le successive scansioni effettive dei dati continuano integralmente.

## Test heap accelerato
Linux x64, Go 1.27.4; 590 destinazioni create progressivamente, 1.800 inserimenti per destinazione (1.062.000 totali; equivalenti a 15 ore di slot a 30 s, **non** 15 ore reali). Salvataggio disabilitato solo nel fixture per isolare memoria residente; test persistenza separati. Misure heap dopo runtime.GC nel test, non nell'applicazione.

| Ciclo | Residenti | Cap r7 | Cap r8 | Heap r7 MiB | Heap r8 MiB |
|---|---:|---:|---:|---:|---:|
|0|0|801000|0|346,07|0,82|
|450|265500|801000|302080|346,08|129,83|
|900|531000|801000|531000|346,08|231,24|
|1350|531000|801000|531000|346,08|231,24|
|1800|531000|801000|531000|346,08|231,25|

Riduzione heap a pieno carico: 33,18%; crescita dopo saturazione: 6,4 KiB (531.000 ulteriori inserimenti), 2 goroutine stabili nel fixture. Il risultato non è il working set/Private Bytes reale su Windows. Heap può salire durante riscaldamento e GC. Nessun GOMEMLIMIT arbitrario, EmptyWorkingSet, GC forzato o riduzione dei campioni nel prodotto.

## Allocazioni per operazione, benchmark 3 iterazioni
| Query | r7 B/op | r8 B/op | Riduzione |
|---|---:|---:|---:|
| Stato globale 590×900 |1247053400|264|>99,99%|
| 1h |3971064|1233645|68,93%|
| 24h |11212104|4012426|64,21%|
| 7d |11285250|5906282|47,66%|

B/op sono byte allocati complessivamente per richiesta, non picco RAM. Dataset query: 2.880 punti su disco e ultimi 900 in RAM. Benchmark breve locale, valori di latenza orientativi. Log grezzi inclusi.

## Parità funzionale
- Test mirati r7: due FAIL attesi; r8: PASS.
- 24/24 confronti SHA256 di risposte JSON dei bucket (8 intervalli, dataset 1/8/25 giorni) identici, inclusi timeout, DNS, record in ritardo, duplicati e picco 367ms.
- Lettura inversa su più blocchi JSONL: 2500 record, ordine e quantità corretti.
- Salvataggio sano: 2560/2560 record verificati, zero scarti. Recupero da errore con limite e ordine.
- Backend Go Linux e frontend incorporato: stesso hash Canvas e stessi KPI r7/r8 a dati invariati, tooltip completo, Live con loopback reale e 8 periodi + Focus. Chromium via ponte API HTTPS di test per restrizioni di navigazione locale. Nessuna chiamata manuale di binding tooltip.
- Intero albero `web/` identico; tutti i Go preesistenti identici eccetto `internal/core/app.go`; CMD, go.mod e VERSIONINFO identici. Nuovi test e script read-only solo nel SOURCE.

## Verifiche e build
- `go test ./...` PASS (4 package). `go test -race -skip '^TestRAMR8AcceleratedPlateau$' ./...` PASS (4 package); escluso solo il test di throughput non concorrente, eseguito senza race detector. La prima esecuzione race integrale è stata interrotta per costo dello stress sintetico.
- `go vet ./...` Linux e GOOS=windows GOARCH=amd64 PASS; `go mod verify` PASS.
- 13 script JS PASS.
- Windows x64 PE32+ GUI, CGO_ENABLED=0, Go 1.27.4, comando `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags=-H=windowsgui -o NOCAtlas.exe .`. Due compilazioni identiche: `3f5a8f67778eceb011acdbc8b6220f56afd771ea0f7f33492501b050912114ca`. DEBUG ricompilato nel SOURCE.
- EXE_ONLY mantiene esattamente i nomi e percorsi r7; aggiornati solo eseguibile, metadati, changelog cumulativo, guida rapida e manifest. File e cartelle preesistenti preservati; frontend e script identici.

## Stato e collaudo rimanente
CANDIDATA INTEGRATA, NON COMPLETAMENTE VALIDATA. Nessun test nativo Windows, nessuna misurazione reale della macchina dell'utente, nessun burn-in reale 24/48/72h. La causa esclusiva dei 698,8 MB non è dimostrabile. Necessari rilevamenti WorkingSet, PrivateBytes, heap e goroutine (diagnostica applicativa), handle e thread sulla stessa configurazione e sullo stesso carico. Il sampler PowerShell `scripts/MemoryQA_R8.ps1` è un ausilio separato, non aggiunto all'EXE_ONLY; non eseguito in Linux. Nessuna modifica ai dati reali.

Controllo finale struttura: 75 file preesistenti, 75 file r8; 0 rimossi, 0 spostati, 0 rinominati, 0 aggiunti in EXE_ONLY; 5 contenuti aggiornati.
