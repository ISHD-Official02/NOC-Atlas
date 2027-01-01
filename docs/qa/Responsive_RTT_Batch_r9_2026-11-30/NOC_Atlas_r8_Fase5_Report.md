# NOC Atlas v1.0.0 Stable Portable — Fase 5
## GUI responsive: checkpoint incrementale, non una release

### Base e perimetro
Lavoro effettuato su una copia del checkpoint Fase 4, mantenendo intatto l'archivio originale Signal MemoryFix r8. Verifica del manifesto originale: 1.065/1.065 file corretti. SHA-256 SOURCE originale: `a7d5201c25f457c0cbceaa5b9c906ce81f7006d6729de3b1724464e74488b71d`. Le modifiche di Fase 5 aggiungono 26 regole CSS circoscritte alla GUI Android live e aggiornano coerentemente la chiave cache di HTML, JS, service worker e relativi test. La versione visibile resta v1.0.0 Stable. Nessuna compilazione.

### Correzioni effettive
- Pannello controlli legacy: conservato il DOM di compatibilità già previsto dal layout consolidato Destinazioni, ma impedito che riservi righe/colonne nel Monitor responsive. Rimangono le azioni esistenti, i pulsanti Destinazioni/Eventi e il dock aperto su richiesta; nessuna duplicazione del sottosistema eventi.
- Navigazione telefono: una sola riserva inferiore nel contenuto, non doppia in body e main; safe-area rispettata; modalità fissa, statica e auto-nascondi conservate. Pulsanti non selezionati trasparenti con colore del tema; target minimi 44 CSS px. Durante auto-nascondimento non intercetta i tocchi.
- Pulsanti comandi: disposti in righe compatte, senza rimuovere azioni o modificare la loro visibilità preesistente. Selettore del periodo con larghezza effettiva in landscape; controlli avanzati già nascosti non vengono riattivati. Scorciatoie Destinazioni/Eventi affiancate.
- Grafico telefono: maggiore altezza utile, senza cambiare disegno, colori, dati, downsampling o motore. Mantiene altezza precedente su tablet e desktop e lascia esclusa la modalità Focus dalle nuove dimensioni.
- Tooltip telefono: più compatto, larghezza limitata al viewport, resta non-intercettante; funzione di posizionamento originale e testo invariati. Nessuna modifica ai dati RAW.
- Le regole nuove escludono sia la cattura screenshot sul documento live sia il clone di cattura. Non sono state cambiate API, misurazioni, WinMTR, gestione RAM o Go.

### Verifiche svolte
1. `node --check`: 17/17 file JS. Script regressione JS: 13/13 passati (log incluso).
2. Parsing tinycss2: 26/26 nuove regole valide, tutte con guardia Android, esclusione clone screenshot e screenshot-mode.
3. Chromium 144.0.7559.96 offline, HTML e CSS reali con script di boot e link esterni esclusi, dati dimostrativi e classi runtime impostate mediante il classificatore viewport estratto dal JS di produzione. 15 scenari prima/dopo: telefono 360×740, 384×832, 832×384; tablet 800×1280 e 1280×800; desktop 1440×900, temi Hybrid e Light; telefono modalità static e autohide; guardia screenshot. Per ridurre instabilità del fixture le transizioni vengono disattivate con CSS di test e il desktop ha un'attesa di assestamento. Le precedenti prove di uguaglianza totale del desktop erano instabili per la larghezza della sidebar durante l'assestamento; il test finale verifica altezza grafico e nav su desktop, non una certificazione pixel-perfect. Tutte le asserzioni del test finale sono passate. I file `layout_test.py`, `layout_test.log` e `layout_results.json` documentano l'esecuzione.
4. Nei 8 scenari smartphone non screenshot sono state verificate le dimensioni dei 5 pulsanti di navigazione (>=44×44 CSS px), la dimensione del periodo, l'assenza di ingombro del vecchio pannello e le dimensioni del tooltip con 10 righe di esempio, eseguendo la funzione reale `positionChartTooltip` a un bordo del viewport. Tooltip entro viewport, non tagliato nel caso provato, pointer-events none. Static/autohide rispettano le relative proprietà. Le 4 prove tablet confermano identica geometria del canvas e nav prima/dopo; le 2 prove desktop confermano identica altezza canvas e geometria nav. La prova di guardia screenshot (classe simulata, non esportazione reale) restituisce valori misurati identici.
5. Confronto SHA-256 di tutti i file: 14 modificati rispetto a Fase 4 e 14 cumulativi rispetto a r8, tutti in web/. `app.js` differisce da Fase 4 soltanto per la chiave cache. Nessun Go o altro componente è cambiato. Patch incrementale e cumulativa incluse; manifesto con SHA-256 prima/dopo.

### Esempi misurati nel fixture (non un test di traffico reale)
| Elemento | Fase 4 | Fase 5 |
|---|---:|---:|
| Telefono 384×832: vecchio pannello | 728 px in flusso | 1 px fuori flusso |
| Telefono 384×832: documento | 2166 px | 1268 px |
| Telefono 384×832: griglia azioni rapide | 127 px | 44 px |
| Telefono 384×832: toolbar periodo | 206 px | 102 px |
| Telefono 384×832: canvas | 366 px | 391 px |
| Telefono 832×384: selettore periodo | 0×0 px | 186×44 px |
| Telefono 832×384: canvas | 257 px | 276 px |
| Telefono 384×832: tooltip esempio | 280×205 px | 247×176 px |
| Telefono 832×384: tooltip esempio | 280×148 px | 226×148 px |

### Limiti, decisioni e punti successivi
- Il test offline è un test della cascata CSS e di alcune funzioni pure/isolabili. Non dimostra lo scrolling/tap nell'app avviata, il comportamento del motore di rendering reale, la correttezza degli screenshot salvati, oppure la compatibilità finale con Chrome e Samsung Internet su dispositivi fisici. Il precedente tentativo di navigazione a localhost era bloccato dall'ambiente. Non è stato eseguito alcun test Android reale, Go, Windows, burn-in o RAM. Nessuna dichiarazione definitiva di assenza regressioni.
- Il pulsante circolare di ritorno in alto visibile nei video non è stato identificato come elemento del sorgente HTML/JS/CSS dell'app: potrebbe appartenere al browser. Il fix della riserva e della navigazione migliora lo spazio app ma non può controllare un overlay nativo esterno alla pagina. La sovrapposizione specifica resta da verificare su Samsung Internet/Chrome reali.
- Nel rispetto della suddivisione in fasi, gestione Destinazioni, importazione CSV, checkbox, schede numeriche ICMP e ulteriore contenimento dei testi sono riservati alla Fase 6. La soglia RTT e l'export multi-configurazione sono Fasi 7 e 8. La correzione di Chrome della Fase 4 resta candidata da collaudare, non certificata.
- L'archivio allegato è un checkpoint cumulativo di sorgente, non un EXE e non il SOURCE finale. Per riprodurre le modifiche usare il SOURCE r8 verificato, sostituire i 14 file con quelli sotto `modified/` oppure applicare la patch cumulativa con `patch -p1`; NON applicare entrambi i metodi. La patch incrementale è destinata soltanto alla copia di Fase 4. Il manifesto interno originale non va scambiato per il manifesto della futura release; i nuovi hash sono nel manifesto del checkpoint. Non sostituire la build operativa.
