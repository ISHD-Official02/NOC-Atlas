# BUG AUDIT REPORT v7.0.6

Versione: `NOCMaterialPro_NetworkSuite_v7.0.6_Windows_Safe_Rollback_Core_Measurement_WinMTR_Audit_Fix`

## Base usata
- `v7.0.4 Windows Reliability Hardening Script Cleanup Monitor List Typography Polish`

## Base esclusa
- `v7.0.5 Windows Measurement Reliability Packet Loss Confidence Fix`

La v7.0.5 non è stata usata come base. La v7.0.6 è stata costruita da v7.0.4 per evitare di ereditare logiche di confidence/retry non approvate.

## Bug/anomalie verificate

### 1. Packet loss potenzialmente non trasparente con logiche confidence/retry
- Esito: evitato tramite safe rollback.
- Correzione: nessuna logica v7.0.5 viene portata in v7.0.6.
- Stato: risolto per esclusione dalla base.

### 2. Formula loss RAW duplicata in più punti
- Esito: trovata formula ripetuta in monitor, history e WinMTR.
- Correzione: aggiunta funzione difensiva centralizzata `rawLossPercent(sent, received)`.
- Risultato: evita underflow se dati corrotti avessero `received > sent` e mantiene formula RAW.

### 3. Lost packets difensivo
- Esito: calcolo `sent - received` sostituito con helper difensivo.
- Correzione: aggiunta `rawLostPackets(sent, received)`.

### 4. WinMTR legacy route changes
- Esito: nello snapshot legacy il totale route changes poteva sommare lo stato già presente più i contatori hop.
- Correzione: reset del totale route changes prima del ricalcolo snapshot.

### 5. Doppia assegnazione limite WinMTR target
- Esito: trovata doppia riga `limit = 4` non critica.
- Correzione: rimossa duplicazione.

## File modificati
- `internal/core/app.go`
- `internal/core/measurement_raw_test.go`
- `web/app.js`
- `README.txt`
- `CHANGELOG.txt`
- `VERSION.txt`
- `docs/BUILD_INFO.txt`
- script `.cmd` solo per aggiornamento versione
- report v7.0.6

## Test eseguiti
- `node --check web/app.js`: OK
- `go test ./...`: OK
- `go vet ./...`: OK
- build Windows x64 GUI: OK
- build Windows x64 DEBUG: OK
- verifica ZIP: OK

## Limiti noti
- L'ambiente di build non può verificare ICMP reale Windows su rete dell'utente.
- La validazione finale con 100/200+ target, `ping -n 100`, `tracert` e WinMTR esterno va fatta sul PC Windows reale.
