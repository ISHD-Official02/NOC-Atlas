# CHANGELOG v8.3.0

## Definitive Latency Chart Reference Lock
- Grafico latenze principale stabilizzato come reference operativa.
- Asse X con orari reali nella vista principale.
- Rimosso #1/#2/#3 dalla vista live.
- Modalità Campioni spostata fuori dalla vista principale.
- Controlli Asse X/Asse Y/Animazioni nascosti dalla toolbar principale.
- Aggiunto footer con range e ultimo campione preciso.
- Tooltip mantenuto tecnico ma non invasivo.
- Timeout/DNS/no-sample/backpressure non vengono disegnati come 0 ms.
- Soglie Warning/Critical intelligenti: linee se utili, badge off-scale quando lontane.

## Core invariato
- ICMP RAW invariato.
- Packet Loss RAW invariato.
- Packet Loss storico e N/D della v8.2.2 invariati.
- WinMTR final hop fix invariato.
- Measurement Reliability invariata.
- Security hardening, Target Inventory, LAN, RAM, CSV, screenshot e temi invariati.
