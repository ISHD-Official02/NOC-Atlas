# CHANGELOG v7.0.6

## NOCMaterialPro_NetworkSuite_v7.0.6_Windows_Safe_Rollback_Core_Measurement_WinMTR_Audit_Fix

### Base
- Ripartenza esclusiva dalla v7.0.4 stabile.
- La v7.0.5 è stata esclusa dalla linea stabile.

### Safe rollback
- Non sono state ereditate le logiche v7.0.5 di packet loss confidence, retry che modifica il loss raw o classificazioni invasive.
- Il packet loss resta un dato RAW derivato dai contatori reali.

### ICMP raw measurement
- Confermata formula RAW: `Loss % = ((Sent - Recv) / Sent) * 100`.
- DNS error mantenuto separato dal packet loss ICMP.
- Timeout conteggiato come mancata risposta reale.
- Aggiunta funzione difensiva centralizzata per evitare underflow su contatori corrotti.
- Aggiunti test sui contatori Sent/Recv e sul packet loss RAW.

### WinMTR audit
- Confermata formula per-hop: `Loss % = ((Sent - Recv) / Sent) * 100`.
- Best/Avg/Worst/Last sono calcolati solo sulle risposte reali valide.
- Hop senza risposta non riceve latenza inventata.
- Fix difensivo: route changes nello snapshot WinMTR legacy non vengono più conteggiati due volte.
- Aggiunti test su Sent/Recv/Loss per-hop e route change.

### Invariato
- UI generale.
- Light Ops / Dark Ops / Hybrid Ops.
- Screenshot completo WYSIWYG.
- CSV.
- LAN/smartphone.
- Lista monitor 200+ e typography polish v7.0.4.
- Grafici come stile/logica.
- Sicurezza e script, salvo versioning.
