NOC Material Pro Network Suite v4.1.3 LAN One Click Access Fix

Correzione principale:
- 0.0.0.0 è il bind tecnico del server e NON è l'indirizzo da aprire sullo smartphone.
- Da smartphone/tablet devi aprire l'IP reale del PC, ad esempio:
  http://192.168.178.40:8080/

Procedura consigliata:
1. Esegui come amministratore: ADD_FIREWALL_RULE_8080_ADMIN.cmd
2. Avvia: START_LAN_8080_ONE_CLICK_STRICT.cmd
3. Imposta la Password Admin quando richiesta.
4. Dalla console leggi la riga "Dashboard LAN".
5. Apri quello stesso indirizzo dallo smartphone.

Se la porta 8080 è occupata, questa versione NON passa più silenziosamente a una porta casuale in modalità strict: mostra un errore chiaro.
