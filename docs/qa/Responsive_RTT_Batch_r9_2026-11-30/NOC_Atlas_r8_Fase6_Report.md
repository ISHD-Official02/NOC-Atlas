# NOC Atlas v1.0.0 Stable Portable — Fase 6
## Destinazioni, CSV, checkbox e schede ICMP

### Base, modifiche e perimetro
Partenza dal checkpoint Fase 5 (SHA-256 6fbe1c9194ec922c4b7b37c25615bdb980e660e6328773f1066479b0296418fc). Il SOURCE originale r8 è immutato; 1.065/1.065 file verificati con il manifesto originale. Il checkpoint contiene i 14 file cumulativi cambiati rispetto alla r8; tutti sotto web/. Nessun file Go, motore ICMP, WinMTR, algoritmo RTT, storico, ottimizzazioni memoria o renderer canvas modificato. Nessuna compilazione.

- 40 regole CSS nuove, circoscritte alla GUI Android live, con esclusione screenshot-mode e noc-screenshot-body. Griglie contenute nel viewport, dimensioni naturali, rimozione righe forzate, testo e indirizzi su più righe, inventario/CSV con nome file completo, azioni Live/Duplica/Rimuovi su tre colonne e controlli da almeno 44 px di altezza. In orizzontale telefono il pannello comandi precede la lista, invece di lasciare una colonna inutilizzata durante lo scrolling. Il tablet conserva la disposizione generale ma riceve correzioni di contenimento e riepilogo.
- Checkbox nativa coerente con il tema, area 44×44 CSS px, etichetta accessibile. Click sull'etichetta non propaga alla scheda, mentre la selezione resta affidata alle funzioni esistenti. Nessuna modifica alle procedure di eliminazione.
- Schede ICMP con colonne flessibili e valori a capo quando necessario, senza ellissi o perdita di unità. Nessuna modifica alla formattazione numerica o alle misurazioni.
- Riepilogo inventario: il valore 'renderizzate ora' è ora pari alle righe DOM create dal renderer della pagina (prima era limitato artificialmente a 40 benché la funzione creasse tutte le righe filtrate). Non è stata modificata la strategia di rendering. Contatori CSV: preservato lo zero esplicito, anziché sostituirlo con un precedente valore o un trattino. Nessuna modifica al parsing/importazione CSV e alle API di export.
- Chiave cache aggiornata coerentemente in HTML, JS, service worker e relativi test; versione visibile invariata.

### Verifiche svolte
- SHA-256 manifesto originale 1.065/1.065. Confronto di tutti i file: 14 modifiche locali e 14 cumulative, esclusivamente frontend/test.
- Sintassi Node: 17/17 file JS (incluso riferimento documentale). Tutti i 13 script di regressione JS eseguiti dalla radice sorgente, passati. Parsing CSS tinycss2: 40/40 regole nuove senza errori di sintassi di parsing, tutte con le guardie sopra indicate.
- Chromium 144.0.7559.96 offline: 12 scenari prima/dopo, 6 viewport in Hybrid e Light (360×740, 384×832, 832×384, 800×1280, 1280×800, 1440×900). HTML/CSS reali, funzioni produzione di render delle destinazioni/CSV, formattazione e selezione estratte da app.js. Backend, boot e handler di rete non eseguiti; azioni di rete simulate. Tre righe demo: hostname lungo, IPv6 lungo, IPv4 in timeout. Valori ICMP demo fino a 2000,9 ms e 100,0% loss. Verifiche bounding box su campi, pulsanti e valori ICMP, nessuna fuoriuscita nei 10 scenari Android. Due scenari desktop confermano identica geometria delle metriche misurate. Sei scenari telefono verificano click sul label, selezione/deselezione senza attivazione della scheda e click Duplica senza duplicazione reale. Confermato zero importati anche con fallback diverso. Test, log e misure allegati al checkpoint.

### Misure indicative, non un test runtime
| Elemento | Fase 5 | Fase 6 |
|---|---:|---:|
| CSV telefono verticale | 464,53 px | 195,75 px |
| Riepilogo telefono verticale | 775,67 px | 467,61 px |
| Scheda destinazione telefono 384 px | 584,31 px | 298 px |
| Scheda destinazione telefono 832 px | 558 px | 748 px |
| Offset sinistro scheda telefono orizzontale | 329,05 px | 39 px |
| Riepilogo tablet verticale | 275,86 px | 290,75 px |
| Riepilogo tablet orizzontale | 235,02 px | 290,75 px |

Nel tablet verticale, i sei valori di esempio prima superavano il bordo delle rispettive schede; dopo tutti rientrano. Nel riepilogo tablet e orizzontale telefono, un lieve aumento di altezza è una scelta deliberata per non tagliare il nome CSV e mantenere azioni leggibili. La visualizzazione del nome resta quella del formatter già presente (non viene alterato il criterio preesistente di compattazione dei nomi). Non sono stati verificati tutti i possibili valori o dimensioni schermo.

### Limiti e prossime fasi
- Non è un collaudo di Chrome Android/Samsung Internet reali, non prova lo scrolling/tap dell'app completa né la rete. Non è stato eseguito il burn-in, test RAM, Go/Windows o import/export su dati reali. Lo screenshot guard è verificato staticamente, non attraverso una cattura reale. Il click Duplica verifica il collegamento al relativo handler simulato, non l'API.
- Nessuna certificazione di assenza regressioni; la Fase 4 resta da collaudare su dispositivi reali. WinMTR e memoria restano byte-per-byte invariati lato backend.
- La logica Warning/Critical RTT e le opzioni screenshot automatici appartengono alle Fasi 7 e 8. Non installare il checkpoint sulla build operativa.
- Per ricostruire il lavoro: estrarre il SOURCE r8 verificato e sostituire i file sotto modified/ oppure applicare la patch cumulativa con `patch -p1`; NON entrambi. La patch incrementale è destinata soltanto alla copia Fase 5. Manifesto del checkpoint con hash prima/dopo. Nessun EXE prodotto.
