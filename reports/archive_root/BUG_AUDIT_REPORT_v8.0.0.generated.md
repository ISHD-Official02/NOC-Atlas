# Bug Audit Report v8.0.0

## Base e vincoli
- Base esclusiva: `v7.0.6 Windows Safe Rollback Core Measurement WinMTR Audit Fix`.
- La v7.0.5 non è stata utilizzata.
- `internal/network/network.go` e `internal/network/ping_windows.go` risultano byte-identici alla v7.0.6.
- Nessuna modifica alla formula RAW Sent/Recv/Loss o al motore ICMP Windows.

## Anomalie individuate tramite audit del codice
1. La v7.0.6 calcolava una retention residente fino a **100.000 HistoryPoint per monitor**.
2. Ogni 30/60 secondi veniva costruita una copia completa della cronologia di tutti i monitor (`historySnapshotLocked`) e avviata una riscrittura JSON completa per ogni destinazione.
3. Writer periodici di grandi dimensioni potevano sovrapporsi, generando copie simultanee, allocazioni JSON e pressione sul garbage collector.
4. La lettura dello storico poteva rileggere l’intero file anche per una finestra breve.
5. Lo script LAN precedente preferiva `NOCMaterialPro_DEBUG.exe`, costringendo l’utente alla build diagnostica per l’uso multi-dispositivo.
6. Alcune strutture operative avevano limiti/cleanup non sufficientemente espliciti: sessioni WinMTR completate, client LAN, sessioni HTTP e rate bucket.

Questi elementi costituiscono una causa tecnica plausibile e concreta della crescita osservata; non vengono presentati come una profilazione forense di 10 ore sul PC dell’utente.

## Correzioni applicate
- Finestra recente bounded in RAM per monitor.
- Limiti automatici: massimo 1.800 punti con 100+, 1.200 con 200+, 900 con 300+ monitor.
- Archivio completo append-only JSONL su disco.
- Un solo writer storico per volta, con batch incrementali.
- Coda pending bounded; eventuali scarti dovuti a storage fermo vengono contati e mostrati come warning.
- Lettura inversa dal fondo del JSONL, arrestata al cutoff o al limite richiesto.
- Cache di 60 secondi per le metriche di dimensione cartelle, evitando scansioni storage ad ogni refresh diagnostico.
- Eventi RAM e cronologia WinMTR bounded.
- Timer di retention e cleanup per target WinMTR terminati.
- Cleanup periodico di client LAN, sessioni scadute e rate bucket.
- LAN Production spostata sul normale `NOCMaterialPro.exe`.
- Diagnostica Admin con heap, RAM processo, goroutine, code, campioni e storage.
- Responsive mobile e WinMTR mobile senza introdurre un secondo motore dati.

## File principali modificati
- `internal/core/app.go`
- `internal/core/models.go`
- `internal/core/health_v8.go`
- `internal/core/process_memory_windows.go`
- `internal/core/disk_free_windows.go`
- `internal/server/router.go`
- `web/index.html`
- `web/app.js`
- `web/style.css`
- `web/manifest.webmanifest`
- `web/sw.js`
- script di avvio/firewall e documentazione.

## Test eseguiti
- `node --check web/app.js`: OK.
- `node --check web/vendor/qrcode-local.js`: OK.
- `node --check web/sw.js`: OK.
- `go test ./...`: OK.
- `go test -race ./...`: OK.
- `go vet ./...`: OK.
- Test unitari su cap RAM, coda pending, migrazione, backup, compattazione, lettura tail, health e limite client: OK.
- API smoke locale su `/api/health`, `/api/app/status`, `/api/app/health-detailed`: OK.
- Render statico responsive 360×800, 390×844, 768×1024, 1920×1080: nessun overflow orizzontale rilevato.
- Confronto statico Dashboard desktop v7.0.6/v8.0.0: 0,00463% di pixel oltre soglia, riconducibili al testo versione; layout sostanzialmente invariato.
- Build Windows x64 GUI e DEBUG: OK.
- Binari: PE32+ x86-64, GUI e console: OK.

## Limiti noti
- Il test reale 24–48 ore su Windows con 180–200+ monitor, smartphone/tablet e WinMTR deve essere eseguito dall’utente.
- I target RAM non sono garantiti prima di tale collaudo.
- L’installazione PWA può richiedere HTTPS o localhost; la dashboard HTTP LAN continua a funzionare senza PWA.
- Safari iPhone/iPad e browser Samsung richiedono verifica fisica sui dispositivi.

**Esito:** nessun bug rilevato nei test eseguiti; build pronta per validazione long-run reale.
