# PERFORMANCE AUDIT REPORT v7.0.6

## Scope
Audit mirato su stabilità misure ICMP/WinMTR e rollback sicuro dalla v7.0.5.

## 50/100/200+ monitor
- Scheduler distribuito della v7.0.4 mantenuto.
- Limite concorrenza esistente mantenuto.
- Nessun nuovo retry aggressivo introdotto.
- Nessuna modifica alla lista monitor virtualizzata 200+.

## ICMP worker
- Confermato: ogni ping inviato incrementa `Sent`.
- Confermato: solo una risposta valida incrementa `Recv`.
- Timeout e DNS error non generano latenza finta.
- Loss calcolato con helper RAW difensivo.

## WinMTR multi target
- Sessioni target indipendenti mantenute.
- Hop indipendenti mantenuti.
- Loss per-hop calcolato da Sent/Recv.
- Best/Avg/Worst/Last calcolati solo su risposte reali.

## Impatto UI
- Nessun cambio layout.
- Nessun cambio temi.
- Nessun cambio screenshot.
- Nessun cambio grafici.

## Limiti noti
- Test reale di lungo periodo con 200+ monitor va eseguito su Windows con rete reale.
- ICMP può essere filtrato o limitato dai target: il programma mostra i dati raw ricevuti, non li maschera.
