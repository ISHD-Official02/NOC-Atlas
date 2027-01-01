# WINMTR_RELIABILITY_AUDIT_REPORT_v8.2.0

## Regole confermate
- Sent/Recv per hop rimangono per probe realmente inviati al TTL.
- Loss per hop resta `((Sent - Recv) / Sent) * 100`.
- Best/Avg/Worst/Last usano solo RTT validi.
- Timeout esclusi dalle medie RTT.
- N/D quando non ci sono risposte valide.
- Hop intermedio non rispondente con hop successivi/finale OK deve essere interpretato come possibile ICMP filtered, non automaticamente come loss end-to-end.

## Non interferenza
WinMTR mantiene concorrenza separata tramite semaforo MTR e la diagnostica Reliability evidenzia carichi/ritardi invece di alterare i raw.
