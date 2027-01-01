# Bug Audit Report v8.1.0

Base: v8.0.3.

## Problemi affrontati
- Dubbi sulla copertura reale dei target importati.
- Health globale troppo severo con liste geografiche mondiali.
- Warning/incidenti rumorosi quando i target sono lontani o VPN.
- Assenza di audit import CSV dettagliato per liste 300+.

## Correzioni applicate
- API Operations Intelligence: `/api/operations/summary`, `/coverage`, `/scheduler`, `/groups`, `/targets`, `/report`.
- Dashboard con Copertura monitoraggio, Scheduler Audit, Health per gruppo e Target in ritardo.
- Classificazione group-aware e warning geografico.
- Incidenti arricchiti con category, reason, rawValue e appliedThreshold.
- Import CSV con audit e supporto esplicito `Nome,Host,Gruppo,IntervalloSec`.

## Non modificato
ICMP RAW, packet loss RAW, Sent/Recv, WinMTR RAW, decimali WinMTR, LAN Production, RAM retention, mobile v8.0.2/v8.0.3, desktop layout, temi e screenshot WYSIWYG.
