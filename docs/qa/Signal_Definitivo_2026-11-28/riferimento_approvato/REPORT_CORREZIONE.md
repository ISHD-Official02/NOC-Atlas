# NOC Atlas — Correzione definitiva del prototipo Atlas Signal

## Ambito e scelte
Intervento esclusivo sul RAR Live & Hover allegato, copiato in una directory distinta. Nessun intervento su NOC Atlas.exe o sulla build sorgente originale. Nessuna nuova variante. Le sole modifiche funzionali sono in prototipo/app.js, style.css e index.html (nota dimostrativa); APRI_PROTOTIPO.html incorpora esattamente questi tre file. Le immagini dei precedenti riferimenti rimangono inalterate. I file precedenti non rappresentano test di questa revisione.

## Correzioni
- Rimosso il ciclo requestAnimationFrame che avanzava l’asse in modo continuo prima dell’arrivo di un nuovo campione. Un solo timer di simulazione genera un probe ogni 3 secondi reali (30 secondi simulati). Tra due campioni non si alterano scala temporale, curve, statistiche o pixel del Canvas. Nessuna interpolazione. Nuovo disegno sincrono esclusivamente all’arrivo dei campioni o per operazioni esplicite (ridimensionamento, cambio intervallo, tema o controlli). requestAnimationFrame rimane solo per accorpare notifiche di ridimensionamento. Il timer si arresta su pausa, storico personalizzato o scheda nascosta; riparte con un intervallo completo, senza recupero accelerato.
- Hover aggiornato senza ridisegnare il Canvas. Un unico riquadro DOM con posizionamento X/Y rispetto al puntatore e ai limiti del viewport, nessuna transizione CSS o animazione, nessuna sostituzione del DOM. Il riquadro resta visibile durante il nuovo disegno Live se il puntatore rimane nel grafico. Selezione per timestamp RAW e priorità al marker di picco vicino al puntatore, mantenute.
- Ripristinate le sei etichette tecniche del tooltip di NOC Atlas: Bucket, Campioni (totale e validi), Media bucket, Min/Max bucket, Ultimo valido bucket, Packet Loss RAW. Anche nei range RAW (bucket di un solo campione), sono sempre presenti. Aggiunti/conservati eventi, timestamp e RTT del campione selezionato, stato, contatori di invio/risposta e timestamp del massimo del bucket. Nessun dato inventato: N/D quando non c’è un RTT valido o nessun probe è stato inviato. Loss del bucket = timeout / (validi + timeout); DNS e campioni non eseguiti esclusi dal denominatore. Le misurazioni sono sintetiche; non ci sono tempi di invio/ricezione effettivi del motore nativo.
- Il tooltip è un overlay fisso e non modifica il layout; posizionamento adeguato ai viewport corti, stili compatibili con Dark/Light. Touch e tastiera conservati. Nessun cambiamento alle aggregazioni, palette, griglia, riempimento o geometria del Canvas.

## Risultati realmente eseguiti
Ambiente Linux, Chromium 144.0.7559.96 via Playwright. Prova del contenuto effettivo dell’HTML autonomo mediante set_content; la navigazione file:// su Windows non è stata testata. La matrice ha verificato 5 viewport CSS (1486×1024, 390×844, 844×390, 834×1194, 1194×834), 8 intervalli e 2 temi, Live in pausa.

| Controllo | Esito |
|---|---:|
| Parità pixel Canvas, dimensioni, statistiche, no overflow | 80/80 |
| Tooltip completo, valori coerenti e interamente nel viewport | 80/80 |
| Hover senza nuovo disegno del Canvas | 80/80 |
| Chiusura tooltip all’uscita del mouse | 80/80 |
| Verifica errori JS nella matrice | 5/5 |
| Test Live (6 controlli × 3 configurazioni) | 18/18 |
| Stati RAW (OK, timeout, DNS, mancante) | 4/4 |
| Scala, Area, Focus, tastiera, Escape | 5/5 |
| Totale controlli | 352/352 |

Live: 1h desktop Dark, 30d smartphone landscape Light, 7d smartphone portrait Dark. In ognuno: esattamente due nuovi campioni e due ridisegni osservati; asse avanzato di 60 s simulati; nessun ridisegno o modifica dei pixel tra campioni; riquadro visibile durante tutte le 83 osservazioni (28 + 27 + 28), nessuna sostituzione del Canvas o del tooltip. Pausa, ripresa, intervallo personalizzato fisso e assenza di errori JS verificati. Le prove sono brevi e non equivalgono a un burn-in o a una certificazione di assenza assoluta di scatti. Non testati in questa revisione: dispositivi fisici, Safari/Firefox, touch fisico, sessioni lunghe, integrazione nei motori nativi, CPU/RAM di processo. Node --check: PASS.

Log dettagliato: qa/risultati_definitivi.json. Screenshot reali del prototipo: qa/Tooltip_* e qa/Live_*. Riproduzione: installare i requisiti QA in prototipo/requirements.txt e avviare `python prototipo/qa_definitivo.py /percorso/archivio_live_hover_originale.rar` con Chromium disponibile (CHROMIUM_PATH opzionale). I requisiti QA non servono per aprire il prototipo. I test automatizzati scrivono nella cartella qa/. La galleria include i riferimenti precedenti, che non sono stati rigenerati.

## Integrità degli originali (SHA-256)
- RAR Live Hover allegato: 7dae70ccf7a9d7f697634da806c3ea67d10dab6bc49a2ae44f55f1af8b5ccb2b
- Source ZIP 20/11: 12fcebcce360792db80234eac956a9f280b0f505876973d2bb0e219e9c3efb9d
- EXE_ONLY ZIP 20/11: 6aaa170dfec786a2ebb1e610f355c2084c8a89bf67bc38b1ccff49f89793952b

## Verdetto
Prototipo corretto, verificato nelle configurazioni indicate, da approvare personalmente. Nessuna nuova compilazione di NOC Atlas effettuata.
