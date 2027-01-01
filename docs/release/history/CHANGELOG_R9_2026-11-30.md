# NOC Atlas v1.0.0 Stable Portable Windows x64 — r9

Data: 30/11/2026. Identificativo distribuzione: Signal Responsive RTT Batch r9. Versione applicativa invariata: 1.0.0-stable. Candidata da validare sul campo, non release certificata.

## Correzioni e funzionalità dal 28/11/2026 (r8)

### Fase 4 — Scorrimento e interazioni
- Eliminati min-width forzati 760/1180 px su Android; documento come contenitore di scroll verticale, regole touch/overflow coerenti, classificazione del viewport corretta. Scorrimento orizzontale confinato alle tabelle dove necessario, incluso WinMTR.
- Aggiornamento coerente revisione cache HTML, JS e service worker. Blocco Chrome Android ancora da collaudare su hardware reale.

### Fase 5 — GUI responsive
- Pannello legacy fuori dal flusso quando non utilizzato; comandi e selettore periodo compatti, accesso su richiesta a Destinazioni/Eventi, nessuna duplicazione.
- Navigazione inferiore con riserva unica, safe area, hit target 44 CSS px e non intercettante quando nascosta; temi coerenti.
- Maggiore altezza utile grafico telefono, modalità Focus preservata, tooltip più contenuto senza rimuovere informazioni; layout desktop e dimensioni grafico tablet preservati nei test.

### Fase 6 — Destinazioni e statistiche
- Eliminati overflow, altezze e larghezze forzate; nomi CSV, hostname e IPv4/IPv6 a capo; pulsanti Live/Duplica/Rimuovi sempre contenuti nei viewport provati. In landscape telefono lista sotto comandi.
- Checkbox nativa coerente, area 44 px e click isolato dalla selezione scheda. Statistiche ICMP flessibili e unità leggibili, senza cambiare valori.
- Contatore renderizzate coerente con le righe create; zero esplicito conservato nei contatori CSV. Nessuna modifica al parsing/importazione.

### Fase 7 — Classificazione RTT del grafico
- Baseline per identità monitor, congelata dopo l'apprendimento su dati puliti. Warning = ceil(B + max(12 ms, 12% B, 4 MAD)); Critical = max(Warning+1, ceil(B + max(35 ms, 30% B, 8 MAD))). Fallback assoluto fino a dati adeguati; opzione fissa, ricalibrazione manuale, soglie personalizzate rispettate.
- Baseline locale al browser, massimo 4096 riferimenti persistenti; non sincronizzata tra dispositivi. Nessun cambiamento a alert/eventi server, statistiche RAW, timeout/DNS, loss, timestamps e downsampling. Lo stato del monitor può essere Warning anche se il grafico adattivo è normale. Se lo storico iniziale è già degradato, il riferimento può non essere rappresentativo: verificare o ricalibrare.

### Fase 8 — Screenshot automatici
- Prodotto cartesiano temi Hybrid/Dark/Light, scale Adattiva/Completa, Area ON/OFF (massimo 12 varianti) per destinazione e intervallo. Restano 1h, 3h, 6h, 12h, 24h, 7d, 30d e personalizzato. Conteggio dinamico, identificativi nel nome, default aspetto corrente.
- Coda sequenziale, riuso risposta storico/analytics/status per varianti, override temporanei senza salvare le preferenze, ripristino a fine/Stop, isolamento errori; screenshot manuale e percorso originale preservati.
- Salvataggio `data/exports/Screenshot_Automatici/<sessione>/<periodo>/`; Focus non è una dimensione batch. Il browser deve rimanere attivo. Nomi lunghi possono essere abbreviati, ID separato; selezioni multiple non persistenti.

### Fasi 9–12 — QA, compilazione, confezionamento
- Corretto solo il fixture di `TestSignalLiveAnalyticsServerClock` per evitare avvio scheduler durante il test. Nessun file Go di produzione modificato rispetto alla r8.
- Go 1.27.4, cross-compilazione Windows AMD64, CGO=0, GUI senza console, VERSIONINFO 1.0.0.0, debug soltanto in SOURCE. Due compilazioni GUI identiche. Eseguibile della Fase 10 conservato nelle Fasi 11–12.
- Aggiornati guida rapida, build info, changelog, guida screenshot, script packaging e build/test, documentazione QA e hash; organizzazione EXE_ONLY invariata. Storico r8 e documenti precedenti conservati.

## Preservato
ICMP e WinMTR IPv4/IPv6, ottimizzazioni RAM r8, storico e statistiche RAW, Atlas Signal Master, Live/Hover/Focus, screenshot manuali, HTTPS-only, LAN/Tailscale, singola istanza, launcher, version lock e modalità portable. Nessuna variante Windows Native Service.

## Limiti
Le prove su Linux/Chromium offline e dati sintetici non sostituiscono Windows e Android reali. Avvio PE, monitoraggio reale IPv4/IPv6, blocco Chrome in verticale, overlay browser, resa screenshot mobili e nuovo burn-in RAM sono da validare. Nessuna garanzia di assenza assoluta di regressioni. Nessuna nuova scansione indipendente di vulnerabilità effettuata. Toolchain fornita dall'utente, hash locale verificato, non confrontato con fonte ufficiale indipendente.

SHA-256 GUI: `f2b98d1e377204690df88a4162854cd105674bd0c6b2dab9a3228b547bc1bdc9`

SHA-256 DEBUG: `bb6a1c6ec540e7d57d75797faf48930b3c413cb34e744666890e53ddc50b86e4`

Report dettagliati: `docs/qa/Responsive_RTT_Batch_r9_2026-11-30/`.
