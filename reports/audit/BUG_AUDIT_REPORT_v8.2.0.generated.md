# BUG_AUDIT_REPORT_v8.2.0.generated

Base: v8.1.3 Screenshot WYSIWYG Long Name Layout Fix.
Build: 2026-07-16 11:07:01

## Obiettivo
Audit definitivo affidabilità misura ICMP/WinMTR e pulizia runtime.

## Problemi analizzati
- Possibili falsi packet loss da burst, backpressure, scheduler delay o job scaduti.
- DNS error conteggiato come errore operativo separato dalla perdita ICMP RAW.
- WinMTR: hop intermedi non rispondenti/ICMP filtered da non confondere con loss end-to-end.
- Cartella programma root troppo piena di audit/report storici.

## Fix applicati
- Aggiunti contatori per target: scheduler skip, backpressure skip, late sample, last scheduled/sent/received/completed, delay scheduler.
- Packet loss RAW rimane basato solo su Sent/Recv ICMP reali; DNS error e skip scheduler non incrementano Sent.
- Aggiunto Measurement Confidence: Alta, Media, Bassa, Non verificata.
- Aggiunta rilevazione Possible self-induced loss.
- Aggiunte API Reliability: summary, target, report, export CSV, external ping, external trace.
- Comandi esterni ping/traceroute eseguiti solo con host sanitizzato e senza shell injection.
- Dashboard con sezione Affidabilità misure.
- Dettaglio target / Packet Loss con spiegazione RAW e confidence.
- Packaging EXE-only con root pulita e report in sottocartelle.

## Non modificato
ICMP RAW semantico, WinMTR RAW, decimali WinMTR, sicurezza v8.1.1, Inventory v8.1.2, Screenshot v8.1.3, LAN, RAM retention, CSV nomi completi, temi e layout principale.

## Test
node --check web/app.js OK; node --check web/sw.js OK; go test ./... OK; go vet ./... OK; go test -race ./... OK; build Windows x64 GUI/DEBUG OK; PE x64 OK.

## Limiti
La conferma definitiva di packet loss reale richiede test sul PC Windows dell'utente con rete reale e confronto opzionale ping/tracert.
