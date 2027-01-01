# Checklist di collaudo sul campo — r9

Eseguire su una copia portable separata; r8 arrestata sul medesimo host, copia data eseguita a processo fermo. Nessun test di carico su destinazioni non autorizzate. Annotare data, host, browser/versione, orientamento, esito ed eventuale screenshot.

- [ ] Verifica SHA-256, avvio locale HTTPS, avvio LAN, firewall privato, Tailscale, singola istanza, nessuna console.
- [ ] Persistenza monitor, impostazioni, storico, riavvio; nessuna cancellazione dei dati.
- [ ] ICMP IPv4/IPv6 reale: RTT cur/min/avg/max, jitter, loss RAW, timeout, DNS, TTL/HopLimit, stabilità.
- [ ] WinMTR IPv4/IPv6: multi-destinazione, persistenza simultanei, hop, loss e stabilità; nessuna modifica prevista.
- [ ] Chrome smartphone verticale: scroll, tap, input, dialog, navigazione e ritorno in alto, dopo ricarica e rotazione ripetute.
- [ ] Chrome smartphone orizzontale; Samsung Internet smartphone verticale/orizzontale; entrambi browser tablet verticale/orizzontale. Verificare CSV, nome/IP, statistiche, pulsanti e checkbox, spazi, tooltip, Focus, tema, grafico Live e storico; desktop invariato.
- [ ] Soglie grafiche: server vicino, lontano stabile, picco, degrado persistente, reset baseline e soglie fisse; alert server invariati e nessuna perdita di valori.
- [ ] Screenshot singolo e batch: poche destinazioni, più periodi incl. personalizzato, 12 varianti, verifica PNG e percorsi, Stop e ripristino tema/scala/area. Verificare anche la resa da smartphone e tablet prima di code grandi.
- [ ] RAM/CPU: misurare working set e private bytes del processo Windows e memoria browser con carico comparabile r8, dopo 20/48/72 ore e 7 giorni; monitorare continuità, disco e log.
- [ ] Rollback provato e r8 preservata. Promuovere r9 solo dopo esiti soddisfacenti.
