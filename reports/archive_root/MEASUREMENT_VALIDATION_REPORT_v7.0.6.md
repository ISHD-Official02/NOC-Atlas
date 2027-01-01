# MEASUREMENT VALIDATION REPORT v7.0.6

## Principio
La v7.0.6 usa dati RAW reali e trasparenti. Nessuna logica di confidence/retry modifica i numeri mostrati.

## Formula packet loss

```text
Loss % = ((Sent - Recv) / Sent) * 100
```

Regole:
- se `Sent = 0`, Loss = 0/N/D a seconda della vista.
- se `Recv` è maggiore di `Sent` per dati corrotti, il calcolo viene clamped a 0 per evitare underflow.
- il valore RAW resta prioritario.

## ICMP Dashboard / Latenze Live

- `Sent`: incrementa quando il programma esegue una misurazione ICMP.
- `Recv`: incrementa solo quando arriva una risposta valida.
- `Timeout`: mancata risposta entro timeout.
- `DNS error`: errore di risoluzione nome, separato dal packet loss ICMP.
- `N/D`: usato quando non esiste una latenza reale valida.

## WinMTR

Per ogni hop:
- `Sent`: probe inviati verso quell'hop/TTL.
- `Recv`: risposte reali dell'hop/TTL.
- `Loss %`: calcolato da Sent/Recv.
- `Best/Avg/Worst/Last`: solo risposte valide.
- Hop non rispondente: nessuna latenza inventata.
- Hop che filtra ICMP: i contatori raw non vengono alterati.

## Procedura confronto esterno consigliata

### ICMP singolo target
1. Scegliere un target che mostra loss.
2. Eseguire su Windows:
   ```cmd
   ping -n 100 <IP_o_host>
   ```
3. Confrontare Sent/Recv/Loss del programma con il risultato del ping.
4. La coerenza attesa è logica, non identità assoluta al millisecondo.

### ICMP molti target
1. Testare con 10 target.
2. Testare con 50 target.
3. Testare con 100/200+ target.
4. Se il loss appare solo con 200+ target, valutare rate-limit remoto o scheduling/timeout.

### WinMTR
1. Eseguire WinMTR interno su un target.
2. Eseguire `tracert <target>` come confronto percorso.
3. Se disponibile, confrontare con WinMTR/PingPlotter esterno.
4. Verificare che Sent/Recv/Loss per-hop siano coerenti con il comportamento ICMP reale.

## Nota su ICMP filtering
Alcuni router o provider cloud possono filtrare o limitare ICMP. In quel caso un hop intermedio può mostrare loss anche se gli hop successivi rispondono. La v7.0.6 non altera i contatori raw: mostra i risultati reali della misurazione.
