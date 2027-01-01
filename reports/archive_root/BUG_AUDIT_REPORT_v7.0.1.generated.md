# BUG_AUDIT_REPORT_v7.0.1.generated.md

## Versione

`NOCMaterialPro_NetworkSuite_v7.0.1_Windows_200Plus_Monitor_List_Readability_Performance_Fix`

## Base

`NOCMaterialPro_NetworkSuite_v7.0.0_Windows_Professional_Stable_Rebuild`

## Scope

Patch mirata su:

- Latenze Live
- Lista Monitor / Lista Operativa nel pannello destro
- Card monitor
- Titolo/sottotitolo del monitor selezionato
- Ricerca monitor e rendering lista
- CSS di leggibilità monitor list

Non sono stati modificati funzionalmente:

- motore ICMP
- motore WinMTR/traceroute
- import CSV
- screenshot completo WYSIWYG
- accesso LAN/smartphone
- autenticazione/sicurezza
- grafici live
- eventi/log

## Bug rilevati

### 1. Card monitor non leggibili con nomi lunghi

Con circa 195/200+ monitor, i nomi lunghi potevano sovrapporsi al sottotitolo/provider/host.

**Fix:** card monitor ridisegnata con griglia stabile, nome massimo su 2 righe, sottotitolo su 1 riga e metriche in colonna separata.

### 2. Metriche troppo vicine al testo

Latenza, packet loss e pulsante rimozione potevano occupare spazio della colonna testuale.

**Fix:** colonna metriche dedicata, min/max width espliciti e azione rimozione separata.

### 3. Re-render pesante con 200+ elementi

La lista renderizzava tutte le card contemporaneamente a ogni aggiornamento.

**Fix:** rendering virtualizzato sopra 120 elementi, con overscan e mantenimento scrollTop.

### 4. Ricerca troppo aggressiva

La ricerca poteva attivare render multipli durante digitazione veloce.

**Fix:** debounce 190 ms su ricerca principale, ricerca laterale e right dock search.

### 5. Titolo monitor selezionato troppo lungo

Il titolo principale poteva contenere nome, provider e IP concatenati in modo poco leggibile.

**Fix:** normalizzazione visuale in titolo + sottotitolo, con tooltip sul nome completo.

## File modificati

- `web/app.js`
- `web/style.css`
- `internal/core/app.go`
- `VERSION.txt`
- `CHANGELOG.txt`
- report v7.0.1

## Verifiche eseguite

- `node --check web/app.js`: OK
- `go test ./...`: OK
- `go vet ./...`: OK
- build Windows x64 GUI: OK
- build Windows x64 DEBUG: OK
- ZIP integrity: OK

## Esito

Nessun bug rilevato nei test eseguiti.

## Limiti noti

La prova runtime reale su Windows con ICMP nativo e dataset dell'utente da 200+ destinazioni deve essere confermata sul PC Windows dell'utente, perché in ambiente Linux non è possibile eseguire l'EXE Windows e validare il comportamento ICMP/WinMTR nativo.
