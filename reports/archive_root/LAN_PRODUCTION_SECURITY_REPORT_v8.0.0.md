# LAN Production Security Report v8.0.0

## Modalità operative
- `AVVIA_LOCALE.cmd`: bind forzato a `127.0.0.1`.
- `AVVIA_LAN_PRODUZIONE.cmd`: avvia esclusivamente `NOCMaterialPro.exe` in LAN.
- `AVVIA_DEBUG.cmd`: diagnostica locale; non necessaria per smartphone/tablet.

## Firewall
- Regola associata al percorso di `NOCMaterialPro.exe`.
- Protocollo TCP.
- Profilo esclusivamente `Private`.
- Edge traversal bloccato.
- Nessuna regola `Public`.
- Nessuna regola per la DEBUG nella nuova procedura Production.

## Esposizione rete
- Nessun port forwarding automatico.
- Nessuna configurazione UPnP.
- Nessuna esposizione WAN automatica.
- Il middleware ammette loopback, IPv4/IPv6 privati, link-local e VPN private supportate.

## Autenticazione e ruoli
- Password con salt/hash mantenute.
- Confronto constant-time mantenuto.
- Admin e Read-only verificati nel backend.
- Le scritture sono bloccate per Read-only.
- “Salute applicazione” è Admin-only; test dedicato superato.
- Sessioni scadute ripulite.
- Rate bucket ripuliti.
- Limite client LAN configurabile.

## Profiling
- Nessun endpoint pprof aggiunto o esposto.
- La diagnostica restituisce solo contatori aggregati e non password, token o file di configurazione.

## Nota bind
La modalità plug & play usa l’ascolto sulle interfacce locali per consentire contemporaneamente accesso PC e LAN; la superficie è limitata da middleware privato, autenticazione e firewall `Private`. L’indirizzo da aprire sul telefono è l’IPv4 privata mostrata dalla suite, mai `0.0.0.0`.
