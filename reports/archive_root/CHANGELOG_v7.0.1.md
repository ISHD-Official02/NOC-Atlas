# NOC Material Pro Network Suite v7.0.1

## Windows 200Plus Monitor List Readability Performance Fix

Base stabile: `v7.0.0 Windows Professional Stable Rebuild`.

Questa patch è mirata alla sezione **Latenze Live / Lista Monitor / Lista Operativa** con molte destinazioni, senza modificare i motori ICMP, WinMTR, screenshot, CSV, LAN o sicurezza.

## Fix principali

- Riprogettazione visuale delle card monitor nel right dock operativo.
- Nome monitor massimo su 2 righe con line-clamp e tooltip con nome completo.
- Sottotitolo separato con provider/host/IP in una singola riga troncata in modo pulito.
- Colonna metriche stabile con latenza e packet loss sempre allineati a destra.
- Pulsante rimozione separato, senza sovrapporsi a testo o metriche.
- Correzione line-height, overflow, word-wrap e text-shadow per evitare sovrapposizioni in Dark Ops.
- Titolo monitor selezionato più pulito: titolo e sottotitolo separati.
- Visualizzazione nomi lunghi normalizzata senza modificare dati originali, CSV, export o configurazione.
- Ricerca monitor con debounce per ridurre re-render ripetuti durante la digitazione.
- Rendering virtualizzato/intelligente delle liste monitor sopra 120 elementi per ridurre carico DOM e migliorare lo scroll.
- Contatore lista coerente: monitor visibili rispetto al totale.

## Compatibilità

- Nessuna funzione della v7.0.0 è stata rimossa.
- Screenshot completo WYSIWYG true-theme mantenuto.
- WinMTR, CSV, LAN/smartphone, grafici, eventi/log e sicurezza non modificati funzionalmente.
