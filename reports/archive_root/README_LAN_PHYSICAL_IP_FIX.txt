NOC Material Pro Network Suite v4.1.4 LAN Physical IP AutoDetect Fix

Fix principale:
- evita di pubblicare come Dashboard LAN gli IP virtuali 172.x di WSL/Hyper-V/Docker/vEthernet quando esiste un IP fisico 192.168.x.x o 10.x.x.x.
- aggiunto override manuale --lan-ip=192.168.178.40 oppure variabile NOC_LAN_IP.
- corretti gli script START_NORMAL e START_DEBUG_CONSOLE che puntavano a nomi EXE vecchi.

Uso consigliato:
1. Esegui come amministratore ADD_FIREWALL_RULE_8080_ADMIN.cmd
2. Avvia START_LAN_8080_ONE_CLICK_STRICT.cmd
3. Dal telefono apri http://IP_FISICO_PC:8080/connect

Per il tuo caso: http://192.168.178.40:8080/connect
