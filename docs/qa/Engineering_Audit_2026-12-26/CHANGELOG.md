# Changelog — Engineering Audit 26/12/2026

NOC Atlas v1.0.0 Stable Portable Windows x64. Versione invariata: 1.0.0-stable. Base: RTT Native / Route Clean 13/12/2026. Stato: **candidata**, non eseguita su Windows.

## Dati
- Configurazione salvata in un solo passo atomico, con recupero all'avvio dopo un arresto improvviso.
- Riparazione automatica della riga finale incompleta dello storico.
- Ritenzione dello storico funzionante anche con le regole di Windows. Al primo passaggio i campioni scaduti vengono spostati in `data/history/archive`.
- Il reset si ferma se il backup dello storico non riesce. Eventi salvati ogni 5 minuti.
- Blocco sulla cartella dati contro due istanze in sessioni Windows diverse.

## Precisione
- Tabella IP_STATUS completa: gli errori ICMP remoti contano come mancata risposta, quelli locali no.
- Opzioni TTL passate alle API ICMP secondo le regole di memoria di Go, IPv4 e IPv6.
- Risultati del vecchio host mai attribuiti al nuovo; statistiche azzerate al cambio di host; reset coerente di tutti i contatori.
- Una sonda interrotta dalla sospensione del PC non diventa Packet Loss.
- Ricerche DNS condivise senza propagare gli annullamenti.
- WinMTR: nessun rallentamento causato da monitor fermi, eventi recenti conservati, destinazione irraggiungibile conteggiata.
- Eliminare destinazioni non fa più saltare cicli alle altre.

## Prestazioni
- Riepiloghi e grafici calcolati dallo storico in memoria, con risultati identici. CPU con 380 destinazioni: 91,8% → 5,0% di un core (laboratorio).
- Avvio più rapido: la compattazione non blocca più la partenza.
- Export JSON scritto a flusso.

## Sicurezza
- Limite dei tentativi di login valido anche con richieste parallele.
- Host che iniziano con `-` rifiutati in ping/tracert.
- Hash della password inviati dal client ignorati.
- Il PC locale non può essere escluso dai client LAN.
- Toolchain Go 1.27.5 (6 correzioni di sicurezza della libreria standard).

## Interfaccia
- Timeout adeguati per le scritture lunghe; layout corretto sui pieghevoli aperti.
- Renderer Atlas Signal Master e `style.css` identici.

## Non incluso
- L'autostart 5 min / 120 s non è presente negli archivi di partenza e non è stato aggiunto.
