# NOC Atlas v1.0.0 Stable — Smartphone GUI Refinement — Rapporto QA

**Data:** 20 novembre 2026  
**Versione applicativa:** `1.0.0-stable` invariata  
**Build:** Windows x64 portable EXE_ONLY, Go 1.27.3, sottosistema GUI senza console  
**Baseline:** Premium GUI DockFix del 20/11/2026  
**Stato:** **TEST CANDIDATE**; collaudi Windows/Android reali ancora da completare.

## Modifiche effettuate (senza riscrivere il programma)

- Smartphone in verticale da 350 a 540 CSS px: sei metriche Live Monitor su **due colonne**, mantenendo testi/valori e controlli originali.
- Smartphone in orizzontale con altezza fino a 500 CSS px: il pannello controlli ancora presente ma fuori schermo non riserva una riga prima del grafico; limite di larghezza per evitare overflow su smartphone stretti.
- Smartphone orizzontali con larghezza da 550 a 1060 CSS px e altezza fino a 500 px: sei metriche su **tre colonne**.
- Pannello Destinazioni/Eventi su smartphone orizzontali bassi: pulsante chiudi portato nella stessa riga superiore dei tab; tutti i tab/filtri, i comandi + e menu e il footer rimangono; corretta la precedenza del pulsante Chiudi.
- Risorse CSS/JS e service worker con nuova revisione cache `responsive-premium-phone-final-20261120-r3`.
- Portable EXE_ONLY: documenti storici riallocati in `docs/` con indice puntuale degli spostamenti; **tutti** gli script CMD, licenze, VERSION, cartella docs, strumenti e entrypoint di integrità preservati. Nessun dato operativo della precedente installazione è stato toccato.

## Misure della posizione del grafico, prove Chromium con dati simulati

La misura è la coordinata Y del grafico nella pagina, **non** l'altezza del grafico. Valori più bassi indicano meno spazio vuoto prima del canvas.

| Viewport simulato | DockFix | Candidata | Spazio recuperato |
|---|---:|---:|---:|
| phone portrait 360 | 1197 px | 915 px | 282 px |
| phone portrait 430 | 1136 px | 854 px | 282 px |
| phone landscape 568 | 798 px | 717 px | 81 px |
| phone landscape 930 | 987 px | 577 px | 410 px |
| phone landscape 905 | 862 px | 577 px | 285 px |

Le modifiche sono circoscritte allo smartphone: nei test **5 viewport tablet e 2 desktop** hanno prodotto screenshot integralmente identici prima/dopo; il pannello tablet aperto è anch'esso identico per 5 viewport (Chromium, contenuti simulati). È una prova di regressione visiva, non una garanzia per tutti i dispositivi/browser.

## Verifiche completate

| Controllo | Esito |
|---|---|
| `go test ./...` | PASS, 4 package Go |
| `go test -race ./...` | PASS, 4 package Go |
| `go vet ./...` | PASS Linux e Windows target |
| Test JavaScript preesistenti + test nuovo smartphone | PASS, 12 test |
| Verifiche sintattiche `node --check` | PASS |
| Browser Chromium, interazione e geometrie su 15 viewport | PASS |
| Lista 533/2000 destinazioni simulata, filtri/tab e scroll virtualizzato | PASS nei casi testati |
| Pannello Chiudi accessibile e non coperto dai tab | PASS |
| Confronti screenshot baseline tablet/desktop + dock tablet | PASS, 7 + 5 confronti |
| Compilazione PE32+ Windows x64 GUI | PASS |
| Programma in esecuzione isolata: `/`, asset e `/api/health` via HTTPS | PASS; `1.0.0-stable` |
| Confronto sorgenti Go / `go.mod` / `go.sum` | PASS, 65 file identici |
| Script CMD di distribuzione | PASS, 9 file identici |
| Documenti storici riallocati senza alterazioni | PASS, 10 file byte-per-byte identici |

## Controlli non ancora certificati

- Esecuzione nativa dell'EXE su Windows reale, singola istanza, accesso LAN/Tailscale, firewall e configurazione esistente.
- Touch, browser Chrome/Edge/Firefox/Samsung Internet/Brave, tastiera e rotazione su Galaxy S25 Ultra e altri smartphone fisici.
- Confronto reale con DOOGEE Tab E3, soprattutto se Android usa «Sito desktop» o densità CSS non standard.
- Coesistenza ICMP IPv4/IPv6 e WinMTR IPv4/IPv6 con monitor reali, persistenza 24h/7d/30d e screenshot/export in uso prolungato.
- Prestazioni su 500–2000+ destinazioni reali: sono stati simulati elenchi, non effettuato burn-in di rete.

## Installazione prudente e rollback

1. Non sovrascrivere la DockFix funzionante; salvare backup di dati e configurazione.
2. Estrarre la nuova EXE_ONLY in cartella separata; non avviare due istanze contemporaneamente.
3. Collaudare smartphone verticale/orizzontale; poi verificare tablet, desktop, WinMTR, grafici ed export.
4. In caso di anomalie ritornare alla DockFix e conservare le registrazioni prima di qualsiasi modifica successiva.

**Nota:** nessuna funzionalità del motore è stata volutamente rimossa. L'assenza completa di regressioni non può essere certificata dai soli test automatici.

SHA-256 NOCAtlas.exe: `0237b0ce94b7e2b425fff1159dece14dbfd8bbb2e3c1604fdd64cb9087c8b512`
