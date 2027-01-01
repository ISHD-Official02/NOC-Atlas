# NOC Atlas v1.0.0 Stable Portable — Fase 3

## Metodo e perimetro

Analisi delle registrazioni originali e degli screenshot forniti, in sola lettura. ffprobe ha rilevato le durate; ffmpeg ha estratto 80 fotogrammi distribuiti sull'intera durata dei tre filmati (non visione fotogramma per fotogramma). Gli 8 fogli di contatto del RAR comprendono tutti i 96 PNG; 3 esempi sono stati inoltre aperti singolarmente a risoluzione più alta. Decodifica e verifica PNG eseguite su tutti i file con Pillow; estrazione RAR tramite libarchive. Il materiale non costituisce un nuovo test interattivo su Android o Windows.

| Video | Durata | Fotogrammi | Passo |
|---|---:|---:|---:|
| smartphone.mp4 | 594,47 s | 40 | 15 s |
| tablet.mp4 | 553,04 s | 28 | 20 s |
| pc.mp4 | 119,94 s | 12 | 10 s |

## Evidenze e requisiti di accettazione

Tempi relativi al filmato, approssimati al fotogramma campionato.

| ID | Evidenza | Requisito |
|---|---|---|
| S01 | Smartphone 02:45–03:15 e 08:30: righe destinazioni eccedono viewport, inquadrando la parte sinistra si perde Rimuovi e metriche; spostandosi a destra si perdono nomi. | Tutte le informazioni e tre azioni accessibili senza scorrere lateralmente il documento. Test con host lunghi/IPv6, 533 target, checkbox e azioni. |
| S02 | Smartphone 06:00: nome CSV tagliato e grandi vuoti tra righe di esito; 06:15 landscape lista relegata a destra con vuoto a sinistra. | Griglia compatta auto-height, testo lungo a capo, nessuna colonna vuota non necessaria. |
| S03 | Smartphone 00:45, 01:45, 03:15: pulsante ritorno in alto invade dock. | Posizione sopra dock e safe-area, nessuna intercettazione dei pulsanti sottostanti. |
| S04 | Smartphone 07:00 Focus e tooltip visibile su gran parte del grafico; 01:15 area vuota sotto grafico. | Tooltip interamente leggibile nel viewport, senza oscurare inutilmente il grafico; mantenere interazione Live/Hover e Focus. |
| S05 | Smartphone 07:15–08:30: fotogrammi in Chrome mostrano schermate differenti e indicatori di interazione; il blocco totale in verticale segnalato non è riprodotto in modo univoco dal campionamento. | Riprodurre scroll e tap, apertura/chiusura drawer, cambio orientamento e modalità Focus su Chrome. Verificare CSS overflow, touch-action, overlay e scroll lock; non affermare una causa prima di un test. |
| S06 | Smartphone 08:45–09:45: dock landscape molto prominente e colori chiari di pulsanti non selezionati su tema scuro. | Dock coerente e compatto; lasciare area verticale utile. Le bande nere del video landscape sono letterboxing della registrazione e non sono spazio GUI. |
| T01 | Tablet 04:40–06:00 e screenshot forniti: sei schede statistiche compresse, valori RTT e unità molto vicini ai limiti. Tooltip presente. | Layout adattivo senza tagli e unità a capo se necessario, conservando look attuale. |
| T02 | Tablet 00:40–02:40 e 07:00–08:20: grafici, Focus, eventi e tooltip operativi in fotogrammi; 03:20–03:40 e 08:40 tabelle WinMTR ampie. | Preservare impaginazione tablet e desktop; scorrimento orizzontale confinato alle tabelle che lo richiedono. |
| P01 | Notebook 00:20–00:50 grafici e monitor laterale; 01:00–01:20 gestione destinazioni e tabelle. | Usare come riferimento non-regressione desktop; nessun restyling globale. |

## Archivio Screenshot_Automatici.rar

117 voci, di cui 96 file PNG e 21 directory. 48 file per 7d e 48 per 30d; 48 contenuti binari distinti, ognuno presente due volte (SHA-256 identico). Le cartelle 1, 2, 3 contengono copie di quelle delle tre sessioni in 4. Questo non prova un bug di duplicazione del programma: potrebbe essere l'organizzazione manuale dell'archivio. Tutti i PNG sono 1920 px di larghezza, altezze da 1288 a 1428 px; nessun errore di decodifica. Non sono presenti altri intervalli in questo RAR. Non si può certificare l'accuratezza dei valori rispetto al RAW dai soli PNG.

- Anchorage: screenshot 1/30d, media 238,9 ms, min 225,4, max 256,2, loss mostrato 0,0%, jitter 4,3. Colorazione gialla continua. Il footer mostra 2 DNS e 0 timeout.
- Melbourne: screenshot 1/30d, media 306,2 ms, min 292,3, max 325,0, loss mostrato 0,0%, jitter 4,7. Colorazione rossa pressoché continua; footer 1 timeout.
- Denver: screenshot 1/30d, media 226,7 ms, min 209,1, max 324,2, loss 0,2%, jitter 6,7. Fascia di picchi reali rispetto al fondo intorno a 225 ms; marker timeout presenti. Caso di regressione obbligatorio per non nascondere le anomalie con la baseline.
- Nei tre esempi aperti singolarmente, lo storico parziale è dichiarato (circa 20h56m su 30d richiesti); downsampling 1257 → 455. La somiglianza tra 7d e 30d è compatibile con uno storico disponibile inferiore a entrambi. Non va inventato storico mancante.
- In questi screenshot la stringa scala e il valore Max risultano accostati senza separazione sufficiente; anche alcune schede numeriche raggiungono il bordo. Correggere spacing e contenimento anche nell'export, senza modificare dati o stile consolidato.

## Gate per i prossimi interventi

1. Riproduzione Chrome e scroll/touch, mantenendo WinMTR e dock accessibili.
2. Correzioni responsive mirate (no stravolgimenti desktop/tablet, testo completo, statistiche leggibili, tooltip, safe-area).
3. Baseline RTT per destinazione con storico sufficiente, robustezza a picchi e degrado persistente, soglie assolute esplicite preservate; distinguere stato operativo/alert e colorazione. Non usare solo la media del range selezionato. RAW, timeout, DNS, loss e min/max invariati.
4. Export multi-configurazione: tema, scala, riempimento, conteggio combinazioni, nomi univoci e ripristino preferenze; mantenere elaborazione seriale/stop, screenshot singolo e organizzazione cartelle. Verificare anche gli intervalli non presenti nel RAR.
5. Test di non regressione, toolchain corretta, Windows x64, dispositivi reali e burn-in prima di dichiarare stabilità confermata. RAM riportata dall'utente 367,8 MB dopo >20 h e WinMTR dichiarato OK; non alterare motori senza necessità.

## Integrità e limiti

Il manifesto SHA256SUMS.txt del sorgente estratto è stato ricontrollato con sha256sum -c e ha restituito exit 0. Nessuna modifica al codice sorgente, nessuna compilazione, nessun nuovo test runtime. La fase di analisi del materiale visivo è completata al livello di campionamento sopra indicato. Prossima fase: riproduzione tecnica del blocco Chrome e correzione selettiva.
