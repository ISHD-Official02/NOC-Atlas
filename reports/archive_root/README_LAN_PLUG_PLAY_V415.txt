NOC Material Pro Network Suite v4.1.7 True Plug & Play LAN Auto Port Fix

Avvio consigliato:
1. Esegui AVVIA_LAN_PLUG_PLAY.cmd
2. Inserisci Password Admin quando richiesta
3. Il programma prova 8080 e, se bloccata, passa automaticamente a porte alternative
4. Usa il link mostrato come "Dashboard LAN" o "Apri da smartphone/tablet"
5. Test rapido: apri /connect dal telefono

Note importanti:
- 0.0.0.0 e' solo il bind tecnico, non va aperto nel browser.
- Da smartphone/tablet va usato l'IP reale del PC, ad esempio http://192.168.178.40:18080
- La porta puo' non essere 8080 se Windows la blocca o la riserva.
- Se il telefono non raggiunge /connect, controlla rete ospiti, isolamento client/AP isolation e Windows Firewall su rete privata.

File utili:
- AVVIA_LAN_PLUG_PLAY.cmd: avvio LAN automatico
- ABILITA_ACCESSO_LAN_FIREWALL.cmd: regole firewall con UAC automatico
- TEST_LAN_CONNECTIVITY.cmd: diagnostica rapida LAN
- RESET_DASHBOARD_ACCESS.cmd: reset impostazioni dashboard access
- START_DEBUG_CONSOLE.cmd: avvio debug console
